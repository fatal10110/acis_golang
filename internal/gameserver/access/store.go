package access

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// Store stores a character's access level.
type Store interface {
	SetAccessLevel(ctx context.Context, objectID int32, level int, title string) error
	SetAccessLevelKeepingTitle(ctx context.Context, objectID int32, level int) error
}

// Rows queues edits of characters' stored rows.
type Rows interface {
	// Edit queues write, an edit of objectID's row named what in the log,
	// behind the saves and edits of it already queued. A write that fails is
	// run again until it lands.
	Edit(objectID int32, what string, write func(context.Context) error)
	// Behind runs job once the work queued for objectID's rows so far was
	// given its turn.
	Behind(objectID int32, job func())
}

// Range of the stored access level column (MEDIUMINT).
const (
	minStored = -1 << 23
	maxStored = 1<<23 - 1
)

// Storable reports whether level fits the stored access level column.
func Storable(level int) bool {
	return level >= minStored && level <= maxStored
}

// StoreLeaving stores the level and title Set would have given p, which has
// begun leaving the world and so missed the change: the stored level must not
// depend on p still playing. It runs once p's logout saves are queued, so it
// lands after them.
func (s *Service) StoreLeaving(p Player, level int) {
	access := s.resolve(p, level)
	title := p.Title()
	if level > 0 {
		title = player.CutTitle(access.Name)
	}
	if s.Store == nil {
		return
	}
	store, objectID := s.Store, p.ObjectID()
	s.Rows.Edit(objectID, "store access level", func(ctx context.Context) error {
		return store.SetAccessLevel(ctx, objectID, access.Level, title)
	})
}

// StoreOffline stores level as the access level of objectID, a character out
// of the world; its title stays. The write is held until it lands; failed, when
// given, runs once, when the write is held: refused itself, or left waiting for
// an older save or write of the character that is (#5129).
func (s *Service) StoreOffline(objectID int32, level int, failed func()) {
	if s.Store == nil {
		return
	}
	store := s.Store
	// Only the jobs queued for objectID touch it.
	landed := false
	s.Rows.Edit(objectID, "store access level", func(ctx context.Context) error {
		if err := store.SetAccessLevelKeepingTitle(ctx, objectID, level); err != nil {
			return err
		}
		landed = true
		return nil
	})
	if failed == nil {
		return
	}
	// Queued behind the write's own job, so it runs once that gave up.
	s.Rows.Behind(objectID, func() {
		if !landed {
			failed()
		}
	})
}
