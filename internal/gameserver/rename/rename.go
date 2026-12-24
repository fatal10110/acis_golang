// Package rename gives a player in the world another name.
package rename

import (
	"context"
	"regexp"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// Bounds of the name lookup and of the write of the stored name.
const (
	lookupTimeout = 5 * time.Second
	writeTimeout  = 5 * time.Second
)

// pattern is the names a player may be given: 1 to 16 ASCII letters or digits.
var pattern = regexp.MustCompile(`^[A-Za-z0-9]{1,16}$`)

// Store reads and writes the characters' stored names.
type Store interface {
	SetName(ctx context.Context, objectID int32, name string) error
	// NameTaken reports whether a character, online or not, is named name,
	// matched case-insensitively.
	NameTaken(ctx context.Context, name string) (bool, error)
}

// Reservations holds names against character creation and other renames.
type Reservations interface {
	// ReserveName holds name until release is called, reporting false when it
	// is held already.
	ReserveName(name string) (release func(), ok bool)
}

// Target is the player renamed.
type Target interface {
	event.Sink
	Character() *player.Character
	// Do runs fn on the player's queue and returns once it has run; a player
	// whose queue is closed has it run on the calling goroutine.
	Do(fn func())
	// Leaving reports whether the player has begun leaving the world.
	Leaving() bool
	// Save queues a save of the player.
	Save()
}

// Service renames players. A nil Store keeps the names in memory only; a nil
// Names creates no characters to hold a name against; a nil NPCs or World
// leaves that check out.
type Service struct {
	Store Store
	Names Reservations
	NPCs  *npc.Table
	World *world.State
	Clans *clan.Service
	Log   zerolog.Logger
}

// Allowed reports whether a player may be named name at all: 1 to 16 ASCII
// letters or digits, and no NPC's name, matched case-insensitively.
func (s *Service) Allowed(name string) bool {
	if !pattern.MatchString(name) {
		return false
	}
	if s.NPCs == nil {
		return true
	}
	_, taken := s.NPCs.GetByName(name)
	return !taken
}

// Rename names t name, on a goroutine that owns no queue: the name index entry
// changes on t's queue, then the stored name here, then, on t's queue again,
// the clan roster row and what t and its observers are shown
// (event.CharacterInfoChanged); t is saved and done runs last. It reports false
// when the name is refused: one a character has, one another online player
// holds, or one that cannot be stored, which t takes back. The name is held
// from before the check until the rename is over, so no character creation
// takes it in between. A t leaving the world before it takes the name drops the
// rename unrun.
func (s *Service) Rename(ctx context.Context, t Target, name string, done func()) bool {
	release, ok := s.reserve(name)
	if !ok {
		return false
	}
	defer release()
	if s.taken(ctx, name) {
		return false
	}
	c := t.Character()
	var old string
	reindexed, ran := false, false
	t.Do(func() {
		if t.Leaving() {
			return
		}
		ran = true
		old = c.CharacterName()
		reindexed = s.reindex(c, name)
	})
	switch {
	case !ran:
		return true
	case !reindexed:
		return false
	}
	if !s.store(ctx, c.ObjectID(), name) {
		t.Do(func() {
			if !t.Leaving() && !s.reindex(c, old) {
				s.Log.Error().Int32("object_id", c.ObjectID()).Str("name", old).Msg("rename: take back name")
			}
		})
		return false
	}
	// Stored, the name is t's even when it left meanwhile.
	t.Do(func() {
		if cl, ok := s.Clans.ClanOf(c); ok {
			cl.RefreshName(c.ObjectID(), name)
		}
		if !t.Leaving() {
			t.Emit(event.CharacterInfoChanged{})
			t.Save()
		}
		done()
	})
	return true
}

func (s *Service) reserve(name string) (release func(), ok bool) {
	if s.Names == nil {
		return func() {}, true
	}
	return s.Names.ReserveName(name)
}

// taken reports whether a character is named name. A lookup that cannot answer
// is logged and counts as taken, so the rename is refused.
func (s *Service) taken(ctx context.Context, name string) bool {
	if s.Store == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	taken, err := s.Store.NameTaken(ctx, name)
	if err != nil {
		s.Log.Error().Err(err).Str("name", name).Msg("rename: check name")
		return true
	}
	return taken
}

// reindex names c together with its name index entry, refusing a name another
// online player holds.
func (s *Service) reindex(c *player.Character, name string) bool {
	rename := func() { c.SetName(name) }
	if s.World == nil {
		rename()
		return true
	}
	return s.World.RenamePlayer(c.ObjectID(), name, rename)
}

// store writes objectID's stored name now rather than behind its queued saves:
// character creation looks names up in the database, so the name is taken there
// before the rename is reported. No queued save writes the name, so none can
// undo it. A failed write is logged and reported.
func (s *Service) store(ctx context.Context, objectID int32, name string) bool {
	if s.Store == nil {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	if err := s.Store.SetName(ctx, objectID, name); err != nil {
		s.Log.Error().Err(err).Int32("object_id", objectID).Str("name", name).Msg("rename: store name")
		return false
	}
	return true
}
