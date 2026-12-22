package gameservertest

import (
	"context"
	"sync/atomic"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// WithSelectionHold runs hold inside every character selection, after the
// selected character is restored and attached as a live player and before
// it is registered in the world: in the write that marks its row online. A
// suite uses it to act in that window, from the selecting connection's own
// goroutine. On the real pool a sent RequestGameStart or EnterWorld does not
// wait for the server to handle it while a hold runs (see awaitLoginStep), so
// a hold may wait for the test to act after its send.
func WithSelectionHold(hold func(objectID int32)) Option {
	return func(o *options) { o.selectionHold = hold }
}

// WithCharacterCreateHold runs hold inside every character creation, once
// the name has passed its checks and before the new row is inserted, from
// the creating connection's own goroutine. A non-nil error from hold fails
// the insert. A suite uses it to act while a creation holds its name, or to
// drive a creation whose insert fails.
func WithCharacterCreateHold(hold func(name string) error) Option {
	return func(o *options) { o.characterCreateHold = hold }
}

// WithCharacterLoadHold runs hold ahead of every read of a character row by
// the roster, from the reading goroutine. A suite uses it to act while a
// reader holds what it took before the read.
func WithCharacterLoadHold(hold func(objectID int32)) Option {
	return func(o *options) { o.characterLoadHold = hold }
}

// holdingCharacterStore is the roster's characters store, which runs hold,
// if any, ahead of marking a row online (WithSelectionHold), createHold
// ahead of inserting a row (WithCharacterCreateHold), and loadHold ahead of
// reading one (WithCharacterLoadHold).
type holdingCharacterStore struct {
	*gamesql.CharacterStore
	hold       func(objectID int32)
	holding    *atomic.Int32 // counts the hold calls running now
	createHold func(name string) error
	loadHold   func(objectID int32)
}

func (s holdingCharacterStore) Get(ctx context.Context, objectID int32) (*player.Character, error) {
	if s.loadHold != nil {
		s.loadHold(objectID)
	}
	return s.CharacterStore.Get(ctx, objectID)
}

func (s holdingCharacterStore) CreateWithStarters(ctx context.Context, c *player.Character, items []item.Instance, shortcuts []shortcut.Shortcut) error {
	if s.createHold != nil {
		if err := s.createHold(c.CharacterName()); err != nil {
			return err
		}
	}
	return s.CharacterStore.CreateWithStarters(ctx, c, items, shortcuts)
}

func (s holdingCharacterStore) SetOnline(ctx context.Context, objectID int32, lastAccess int64) error {
	if s.hold != nil {
		s.runHold(objectID)
	}
	return s.CharacterStore.SetOnline(ctx, objectID, lastAccess)
}

// runHold runs the selection hold, counted while it runs.
func (s holdingCharacterStore) runHold(objectID int32) {
	s.holding.Add(1)
	defer s.holding.Add(-1)
	s.hold(objectID)
}
