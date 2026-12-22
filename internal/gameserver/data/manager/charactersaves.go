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
// mu guards the maps. Every write of a held save, and every Keep, Written and
// PaidWritten, runs as a job on the character's persistence lane, so the jobs of one
// character never interleave and a held save is written after whatever its
// lane already held, never ahead of a newer save.
type CharacterSaves struct {
	saver characterSaver
	lanes *persist.Worker
	log   zerolog.Logger

	mu   sync.Mutex
	held map[int32]heldSave
	// made numbers, per character, the writes of its live state in the order
	// their turns on the lane came, and landed is the newest of them that
	// landed. saved is the newest that landed of those that carried the whole
	// row.
	made, landed, saved map[int32]uint64
	// writing is the number of the held save being written again.
	writing map[int32]uint64
}

// heldSave is a save that waits to be written again, and its number.
type heldSave struct {
	state  player.SaveState
	number uint64
}

// NewCharacterSaves returns an empty CharacterSaves writing through saver on
// lanes.
func NewCharacterSaves(saver characterSaver, lanes *persist.Worker, log zerolog.Logger) *CharacterSaves {
	return &CharacterSaves{
		saver: saver, lanes: lanes, log: log,
		held: make(map[int32]heldSave), writing: make(map[int32]uint64),
		made: make(map[int32]uint64), landed: make(map[int32]uint64), saved: make(map[int32]uint64),
	}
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
	s.made[st.ID]++
	s.held[st.ID] = heldSave{state: st, number: s.made[st.ID]}
}

// Written notes a save of objectID's whole row that landed, and drops its held
// save: it is that save, written again, or a newer one. Call it from a job on
// the character's lane.
func (s *CharacterSaves) Written(objectID int32) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saved[objectID] = s.noteLanded(objectID)
}

// PaidWritten is Written for a write that settled what the character has of
// level, exp and sp but not the rest of its row: a paid skill, a replaced
// subclass. Landed counts it, Saved does not.
func (s *CharacterSaves) PaidWritten(objectID int32) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.noteLanded(objectID)
}

// noteLanded drops objectID's held save and returns the number of the write
// that landed. mu is held.
func (s *CharacterSaves) noteLanded(objectID int32) uint64 {
	delete(s.held, objectID)
	number, again := s.writing[objectID]
	if !again {
		s.made[objectID]++
		number = s.made[objectID]
	}
	s.landed[objectID] = number
	return number
}

// Made reports the number of the newest write of objectID's live state whose
// turn on the lane has come, landed or held.
func (s *CharacterSaves) Made(objectID int32) uint64 {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.made[objectID]
}

// Landed reports the number of the newest write of objectID's live state that
// has landed, a paid one (PaidWritten) included. A held write of the sp
// compares it with Landed from before it first ran, to learn that a newer
// write has stored the sp since.
func (s *CharacterSaves) Landed(objectID int32) uint64 {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.landed[objectID]
}

// Saved reports the number of the newest save of objectID's whole row that
// has landed. A held write of what only those carry compares it with Made
// from before it first ran, to learn that a newer save has stored it since.
func (s *CharacterSaves) Saved(objectID int32) uint64 {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saved[objectID]
}

// WriteFirst writes objectID's held save, if there is one, ahead of an edit
// of the character's stored row that is itself run again until it lands. A
// save that fails stays held, and the edit has to wait for it: written after
// the edit, the older copy would undo it. Call it from the edit's job on the
// character's lane.
func (s *CharacterSaves) WriteFirst(objectID int32) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	h, ok := s.held[objectID]
	s.mu.Unlock()
	if !ok {
		return nil
	}
	return s.write(h)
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
	h, ok := s.take(objectID)
	if !ok {
		return
	}
	if err := s.write(h); err != nil {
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
	h, ok := s.held[objectID]
	return h.state, ok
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
		h, ok := s.take(objectID)
		var err error
		if ok {
			err = s.write(h)
		}
		mu.Lock()
		finished = true
		if err != nil && gaveUp {
			s.putBack(objectID, h)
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

func (s *CharacterSaves) take(id int32) (heldSave, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.held[id]
	delete(s.held, id)
	return h, ok
}

// putBack holds h again, under the number it had.
func (s *CharacterSaves) putBack(id int32, h heldSave) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held[id] = h
}

// write writes h again and, when it lands, notes it under the number it has:
// the saver may report the write itself (Written), as it does any other.
func (s *CharacterSaves) write(h heldSave) error {
	id := h.state.ID
	s.mu.Lock()
	s.writing[id] = h.number
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.writing, id)
		s.mu.Unlock()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), CharacterSaveRetryTimeout)
	defer cancel()
	if err := s.saver.SaveOffline(ctx, h.state); err != nil {
		return err
	}
	s.Written(id)
	return nil
}
