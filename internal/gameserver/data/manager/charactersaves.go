package manager

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/scheduler"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/rs/zerolog"
)

const (
	// CharacterSaveRetryTick is how often CharacterSaves writes again the
	// saves it holds.
	CharacterSaveRetryTick = time.Minute
	// CharacterSaveRetryTimeout bounds one held save's write.
	CharacterSaveRetryTimeout = 2 * time.Second
)

// ErrCharacterSaveUnsettled reports a Settle that did not learn how its
// write ended: the wait ended first, or the closed persistence worker
// refused the write. The held save may still land after the call returns.
var ErrCharacterSaveUnsettled = errors.New("manager: held character save unsettled")

// characterSaver writes a character's row as it leaves the game.
// Satisfied by *Roster.
type characterSaver interface {
	SaveOffline(ctx context.Context, st player.SaveState) error
}

// CharacterSaves holds the character-row saves that failed as their session
// ended, and writes them again until they land: on its tick, before a
// selection of the character reads the row, and at shutdown. A failed save is
// kept rather than dropped, as a failed item write is (parity exception
// #4674).
//
// mu guards held and landed. Every write of a held save, and every Keep and Written,
// runs as a job on the character's persistence lane, so the jobs of one
// character never interleave and a held save is written after whatever its
// lane already held, never ahead of a newer save.
type CharacterSaves struct {
	saver characterSaver
	lanes *persist.Worker
	log   zerolog.Logger

	mu   sync.Mutex
	held map[int32]player.SaveState
	// landed counts, per character, the writes of its live state that landed.
	landed map[int32]uint64
}

// NewCharacterSaves returns an empty CharacterSaves writing through saver on
// lanes.
func NewCharacterSaves(saver characterSaver, lanes *persist.Worker, log zerolog.Logger) *CharacterSaves {
	return &CharacterSaves{saver: saver, lanes: lanes, log: log, held: make(map[int32]player.SaveState), landed: make(map[int32]uint64)}
}

// Keep holds st, whose save failed as its session ended, for a later write.
// It replaces what an earlier session left held: st is newer. Call it from
// a job on the character's lane.
func (s *CharacterSaves) Keep(st player.SaveState) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held[st.ID] = st
}

// Written counts a write of the character's live state that landed, and drops
// objectID's held save, which it is newer than. Call it from a job on the
// character's lane.
func (s *CharacterSaves) Written(objectID int32) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.held, objectID)
	s.landed[objectID]++
}

// Landed reports how many writes of objectID's live state have landed. A
// write of part of the row that is held compares it with the count from before
// it first ran, to learn that a newer save has stored that part since.
func (s *CharacterSaves) Landed(objectID int32) uint64 {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.landed[objectID]
}

// WriteFirst writes objectID's held save, if there is one, ahead of an edit
// of the character's stored row that is itself run again until it lands. A
// save that fails stays held, and the edit has to wait for it: written after
// the edit, the older copy would undo it. Call it from the edit's job on the
// character's lane.
func (s *CharacterSaves) WriteFirst(objectID int32) error {
	st, ok := s.Held(objectID)
	if !ok {
		return nil
	}
	if err := s.write(st); err != nil {
		return err
	}
	s.Written(objectID)
	return nil
}

// WriteAhead writes objectID's held save, if there is one, ahead of an edit
// of the character's stored row made while it is out of the game, and
// drops it whether or not it lands: written after the edit, the older copy
// would undo it (a ban, a jail, ...). Call it from the edit's job on the
// character's lane, before the edit.
func (s *CharacterSaves) WriteAhead(objectID int32) {
	if s == nil {
		return
	}
	st, ok := s.take(objectID)
	if !ok {
		return
	}
	if err := s.write(st); err != nil {
		s.log.Error().Err(err).Int32("object_id", objectID).Msg("write held character save ahead of a row edit; dropped")
	}
}

// Held reports objectID's held save.
func (s *CharacterSaves) Held(objectID int32) (player.SaveState, bool) {
	if s == nil {
		return player.SaveState{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.held[objectID]
	return st, ok
}

// Settle writes objectID's held save, if there is one, before a selection
// reads the character's row, and waits for the write. The save leaves the
// held set whether or not it lands: the selection loads the row as it
// stands, and its session's own saves own the row from then on, so writing
// the older copy later would roll that session back. A wait that ends with
// ctx first hands the save back if its write then fails, since no session
// took the row over. An error reports a failed write, or wraps
// ErrCharacterSaveUnsettled.
func (s *CharacterSaves) Settle(ctx context.Context, objectID int32) error {
	if _, ok := s.Held(objectID); !ok {
		return nil
	}
	var (
		mu       sync.Mutex
		gaveUp   bool
		finished bool
	)
	done := make(chan error, 1)
	queued := s.lanes.Enqueue(objectID, func() {
		st, ok := s.take(objectID)
		var err error
		if ok {
			err = s.write(st)
		}
		mu.Lock()
		finished = true
		if err != nil && gaveUp {
			s.Keep(st)
		}
		mu.Unlock()
		done <- err
	})
	if !queued {
		return ErrCharacterSaveUnsettled
	}
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		mu.Lock()
		defer mu.Unlock()
		if finished {
			return <-done
		}
		gaveUp = true
		return fmt.Errorf("%w: %w", ErrCharacterSaveUnsettled, ctx.Err())
	}
}

// Retry queues a write of every held save on its character's lane; a save
// that lands leaves the held set, one that fails stays for the next retry.
// It does not wait for the writes.
func (s *CharacterSaves) Retry() {
	if s == nil {
		return
	}
	s.mu.Lock()
	ids := make([]int32, 0, len(s.held))
	for id := range s.held {
		ids = append(ids, id)
	}
	s.mu.Unlock()
	for _, id := range ids {
		s.lanes.Enqueue(id, func() { s.retry(id) })
	}
}

// retry writes id's held save as it stands when the job runs: a Keep or
// Written queued ahead of it on the lane has already replaced or dropped it.
func (s *CharacterSaves) retry(id int32) {
	if err := s.WriteFirst(id); err != nil {
		s.log.Error().Err(err).Int32("object_id", id).Msg("retry held character save")
	}
}

// Start retries the held saves every CharacterSaveRetryTick.
func (s *CharacterSaves) Start(log zerolog.Logger) *scheduler.Ticker {
	return scheduler.StartContext(CharacterSaveRetryTick, func(context.Context) { s.Retry() }, log)
}

func (s *CharacterSaves) take(id int32) (player.SaveState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.held[id]
	delete(s.held, id)
	return st, ok
}

func (s *CharacterSaves) write(st player.SaveState) error {
	ctx, cancel := context.WithTimeout(context.Background(), CharacterSaveRetryTimeout)
	defer cancel()
	return s.saver.SaveOffline(ctx, st)
}
