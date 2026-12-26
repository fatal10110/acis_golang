package playersave

import (
	"context"
	"slices"

	"github.com/fatal10110/acis_golang/internal/gameserver/classchange"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/shared/model/henna"
)

// SubclassStore writes the character_subclasses rows a class change adds and
// replaces. Replace clears every row the slot keeps and writes the new
// subclass's, whole or not at all.
type SubclassStore interface {
	Insert(ctx context.Context, charID int32, sub player.SubClass) error
	Replace(ctx context.Context, charID int32, sub player.SubClass) error
}

// ShortcutReader reads the shortcuts of one class of a character.
type ShortcutReader interface {
	ListByOwner(ctx context.Context, ownerID int32, classIndex int) ([]shortcut.Shortcut, error)
}

// HennaReader reads the hennas of one class of a character.
type HennaReader interface {
	ListByOwner(ctx context.Context, ownerID int32, classIndex int) ([]henna.Row, error)
}

// RecipeBookReader reads a character's recipe book.
type RecipeBookReader interface {
	ListByOwner(ctx context.Context, ownerID int32) ([]int, error)
}

// ClassChangeKind is what a class change does before it switches class.
type ClassChangeKind int

const (
	// ClassChangeSwitch switches to a class already held.
	ClassChangeSwitch ClassChangeKind = iota
	// ClassChangeAdd adds a subclass in a new slot, then switches to it.
	ClassChangeAdd
	// ClassChangeReplace replaces the subclass of a slot, then switches to
	// it.
	ClassChangeReplace
)

// ClassChange is a class change to be stored. Its Player still plays the class
// it leaves, but already holds Sub in slot Index.
type ClassChange struct {
	Player
	Kind ClassChangeKind
	// Index is the class switched to: 0 for the base class, or a slot.
	Index int
	// Sub is the subclass an add or a replace puts in slot Index.
	Sub player.SubClass
	// Template is that of the class switched to.
	Template *player.Template
}

// ClassChangeResult is how the persistence of a class change ended: whether an
// add or a replace wrote its subclass, and the rows of the class switched to.
type ClassChangeResult struct {
	// Aborted is set when the job ended without returning, having panicked:
	// what it wrote is unknown, so the change is undone as one that never
	// ran.
	Aborted bool
	// Refused is set with Aborted when the job wrote nothing, over an older
	// write of the character that has not landed.
	Refused bool
	// Written is set when the subclass was written, and for a switch, which
	// has none to write.
	Written bool
	// Class holds the rows of class Index, or of the base class when a
	// replace was not written. An add that was not written reads none.
	Class classchange.Rows
}

// ChangeClass copies the class ch leaves, with its effects and reuse timers,
// and queues ch's writes, the save of that copy and the reads of the class
// switched to, in one job on the player's lane. It runs on the player's queue.
// The job's one result arrives on done; none does when queued is false, the
// persistence being closed.
func (s *Service) ChangeClass(ch ClassChange) (done <-chan ClassChangeResult, queued bool) {
	left := classLeft{row: ch.Row(), skills: s.Skills.SaveState(ch.Character)}
	result := make(chan ClassChangeResult, 1)
	queued = s.Lanes.Enqueue(left.row.ID, func() {
		// The lane recovers a panicking job, so the answer is sent from a
		// defer: a job that never returns its rows still ends the change,
		// as aborted, and the connection waiting on done goes on.
		res := ClassChangeResult{Aborted: true}
		defer func() { result <- res }()
		// The change clears and reads rows by class index, so every older
		// write of the character has to land first: a shortcut or skill of a
		// replaced subclass written later would turn up in the class that
		// took its slot, and one of the class switched to would be missing
		// from what is read. While one keeps failing nothing changes.
		s.Lanes.WriteHeld(left.row.ID)
		if s.Lanes.Holds(left.row.ID) {
			s.Log.Error().Err(persist.ErrWritesHeld).Int32("object_id", left.row.ID).Msg("class change refused")
			res.Refused = true
			return
		}
		res = s.writeClassChange(ch, left)
	})
	return result, queued
}

// classLeft is the class a change leaves, as ChangeClass copied it.
type classLeft struct {
	row    player.SaveState
	skills skillstate.SaveState
}

// writeClassChange runs ch's persistence from its job on the player's lane: an
// added subclass's row and starting skills, or a replaced slot's rows cleared
// and the new subclass's written; then the save of the class left; then the
// reads of the class switched to. A replace that fails reads the base class
// instead, which the change then falls back to.
func (s *Service) writeClassChange(ch ClassChange, left classLeft) ClassChangeResult {
	ctx, cancel := context.WithTimeout(context.Background(), classChangeTimeout)
	defer cancel()
	charID := left.row.ID
	res := ClassChangeResult{Written: true}
	if ch.Kind != ClassChangeSwitch && s.Subclasses != nil {
		res.Written = s.writeSubclass(ctx, charID, ch)
	}
	index := ch.Index
	if !res.Written {
		if ch.Kind == ClassChangeAdd {
			return res
		}
		// The failed replace left the slot's stored subclass whole (#5074):
		// the replacing one must not be written over its row.
		left.row.Subclasses = slices.DeleteFunc(left.row.Subclasses, func(sub player.SubClass) bool {
			return sub.Index == ch.Index
		})
		index = 0
	} else if ch.Kind == ClassChangeReplace {
		// The slot's SP is the new subclass's from here on.
		s.Held.PaidWritten(charID)
	}
	if s.Roster != nil {
		if err := s.Roster.Save(ctx, left.row); err != nil {
			s.Log.Error().Err(err).Int32("object_id", charID).Msg("class change: save player")
		}
	}
	if err := s.Skills.Save(ctx, left.skills); err != nil {
		s.Log.Error().Err(err).Int32("object_id", charID).Msg("class change: save skill state")
	}
	res.Class = s.readClass(ctx, charID, index)
	return res
}

// writeSubclass writes the subclass ch adds or replaces, then its starting
// skills, and reports whether the subclass was written. Skills that fail are
// logged alone.
func (s *Service) writeSubclass(ctx context.Context, charID int32, ch ClassChange) bool {
	write := s.Subclasses.Insert
	if ch.Kind == ClassChangeReplace {
		write = s.Subclasses.Replace
	}
	if err := write(ctx, charID, ch.Sub); err != nil {
		s.Log.Error().Err(err).Int32("object_id", charID).Int("class_index", ch.Index).Msg("class change: write subclass")
		return false
	}
	if err := s.Skills.StoreClassSkills(ctx, charID, int32(ch.Index), ch.Template.StartingSubclassSkills()); err != nil {
		s.Log.Error().Err(err).Int32("object_id", charID).Int("class_index", ch.Index).Msg("class change: store starting skills")
	}
	return true
}

// readClass reads what class index of charID keeps: its learned skills and
// saved skill state, its shortcuts and hennas, and, for the base class, the
// recipe book. A failed read leaves that part empty; it is logged.
func (s *Service) readClass(ctx context.Context, charID int32, index int) classchange.Rows {
	var (
		rows classchange.Rows
		err  error
	)
	if rows.Skills, err = s.Skills.LoadClassSkills(ctx, charID, int32(index)); err != nil {
		s.Log.Error().Err(err).Int32("object_id", charID).Msg("class change: load skills")
	}
	if s.Shortcuts != nil {
		if rows.Shortcuts, err = s.Shortcuts.ListByOwner(ctx, charID, index); err != nil {
			s.Log.Error().Err(err).Int32("object_id", charID).Msg("class change: list shortcuts")
		}
	}
	if s.Hennas != nil {
		if rows.Hennas, err = s.Hennas.ListByOwner(ctx, charID, index); err != nil {
			s.Log.Error().Err(err).Int32("object_id", charID).Msg("class change: list hennas")
		}
	}
	if index == 0 && s.RecipeBooks != nil {
		if rows.Recipes, err = s.RecipeBooks.ListByOwner(ctx, charID); err != nil {
			s.Log.Error().Err(err).Int32("object_id", charID).Msg("class change: list recipe book")
		}
	}
	return rows
}
