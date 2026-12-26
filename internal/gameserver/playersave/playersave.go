package playersave

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/roster"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

const (
	// LeaveTimeout bounds each write of a session's end, but the held ones
	// (persist.RetryWrite). It starts when the write's job runs.
	LeaveTimeout = 2 * time.Second
	// inGameTimeout bounds one in-game save, its characters row and skill
	// state together, from when its job runs.
	inGameTimeout = 5 * time.Second
	// classChangeTimeout bounds the writes and reads of one class change
	// together, from once the writes held for the player have landed.
	classChangeTimeout = 5 * time.Second
)

// Service saves live players. A collaborator left nil saves and reads nothing
// of its own; a nil Lanes writes inline.
type Service struct {
	Roster *roster.Roster
	Skills *skillstate.Persistence
	// Held keeps the characters rows a session's end could not write.
	Held *manager.CharacterSaves
	Pets PetStore
	// Items writes the items of a container for the last time.
	Items *task.ItemInstances
	// Subclasses writes the subclass a class change adds or replaces.
	Subclasses SubclassStore
	// Shortcuts, Hennas and RecipeBooks read what the class a change
	// switches to keeps.
	Shortcuts   ShortcutReader
	Hennas      HennaReader
	RecipeBooks RecipeBookReader
	Lanes       *persist.Worker
	Log         zerolog.Logger
}

// Player is a player in the world as a save copies it.
type Player struct {
	Character *player.Character
	// AccessLevel is the access level it plays under.
	AccessLevel int
	// ClientDetached marks a player that lingers in the world after its
	// connection dropped.
	ClientDetached bool
}

// Row copies p's characters row and subclasses, but not that it lingers.
func (p Player) Row() player.SaveState {
	st := p.Character.SaveState()
	st.AccessLevel = p.AccessLevel
	return st
}

// Autosave queues p's periodic save, and that of pet, its living or dead
// summon if it has one. It runs on p's queue, and never once p's Leave has
// begun: queued behind that one, it would mark the row online again (#1948).
func (s *Service) Autosave(p Player, pet *summon.Actor) {
	if s == nil || s.Roster == nil {
		return
	}
	save := s.inGame(p, "autosave player stats", "autosave player skill state")
	petRow := s.copyPet(pet, p.Character.Inventory())
	s.Lanes.Enqueue(p.Character.ID, save)
	if petRow.write != nil {
		s.QueuePetWrite(petRow.itemObjectID, "autosave pet", petRow.write)
	}
}

// Store queues the save of p an autosave makes, without its pet's, at a game
// master's order. It runs on p's queue.
func (s *Service) Store(p Player) {
	if s == nil || s.Roster == nil {
		return
	}
	if !s.Lanes.Enqueue(p.Character.ID, s.inGame(p, "admin: store player", "admin: store skill state")) {
		s.Log.Error().Int32("object_id", p.Character.ID).Msg("admin: store player: persistence closed")
	}
}

// inGame copies p and returns the job writing the copy. A write that fails is
// logged, as rowFailed or skillsFailed, and left to the next save.
func (s *Service) inGame(p Player, rowFailed, skillsFailed string) func() {
	row := p.Row()
	row.ClientDetached = p.ClientDetached
	skills := s.Skills.SaveState(p.Character)
	return func() {
		s.Lanes.WriteHeld(row.ID)
		ctx, cancel := context.WithTimeout(context.Background(), inGameTimeout)
		defer cancel()
		if err := s.Roster.Save(ctx, row); err != nil {
			s.Log.Error().Err(err).Int32("object_id", row.ID).Msg(rowFailed)
		}
		if err := s.saveSkills(ctx, row.ID, skills); err != nil {
			s.Log.Error().Err(err).Int32("object_id", row.ID).Msg(skillsFailed)
		}
	}
}

// saveSkills writes st, taken with a full save of ownerID, from that save's
// job on ownerID's lane, after the writes held for ownerID were run again.
// While one of them still fails nothing is written: it may be an older copy of
// the same rows, which would then land over this one. A later save stores the
// state, the logout's behind whatever is held.
func (s *Service) saveSkills(ctx context.Context, ownerID int32, st skillstate.SaveState) error {
	if s.Skills == nil {
		return nil
	}
	if s.Lanes.Holds(ownerID) {
		return persist.ErrWritesHeld
	}
	return s.Skills.Save(ctx, st)
}

// Departure is a player whose session ends.
type Departure struct {
	Player
	// LeaveAccess puts into the row what the end of the session gives back of
	// the player's access level; nil for nothing.
	LeaveAccess func(*player.SaveState)
	// At is where the row places the player; nil for where it stands.
	At *location.Location
}

// Leave queues the last saves of d's characters row and skill state. Each is
// kept until it lands: the row by Held, the skill state, which replaces the
// class's rows with a copy taken here, by the lane (persist.RetryWrite). It
// runs on d's queue, while d is still placed where its row is to hold it.
func (s *Service) Leave(d Departure) {
	if s.Roster == nil && s.Skills == nil {
		return
	}
	row := d.Row()
	if d.LeaveAccess != nil {
		d.LeaveAccess(&row)
	}
	if d.At != nil {
		row.Location = *d.At
	}
	skills := s.Skills.SaveState(d.Character)
	if s.Roster != nil {
		s.Lanes.Enqueue(row.ID, func() { s.leaveRow(row) })
	}
	if s.Skills != nil {
		log := s.Log.With().Int32("object_id", row.ID).Logger()
		persist.RetryWrite(s.Lanes, row.ID, log, "save player skill state", func(ctx context.Context) error {
			return s.Skills.Save(ctx, skills)
		})
	}
}

// leaveRow writes row, marked offline, from a job on its character's lane.
func (s *Service) leaveRow(row player.SaveState) {
	// The session's writes still held go first: the save keeps the title and
	// clan penalties of a row whose clan is not stored yet.
	s.Lanes.WriteHeld(row.ID)
	ctx, cancel := context.WithTimeout(context.Background(), LeaveTimeout)
	defer cancel()
	// A row that does not land is held and written again rather than dropped
	// (parity exception #4674): the next selection of the character writes it
	// before reading the row, and until then the retry tick does.
	if err := s.Roster.SaveOffline(ctx, row); err != nil {
		s.Held.Keep(row)
		s.Log.Error().Err(err).Int32("object_id", row.ID).Msg("save player; held for retry")
		return
	}
	s.Held.Written(row.ID)
}
