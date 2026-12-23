package duel

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// duelWithRefusedState has the challenger, buffed, go through a whole duel
// while the database refuses its saved skill state: the save at the start and
// the clear at the end are held, behind a shortcut it refuses as well. An
// older row of the class is stored, so both have something to change.
func duelWithRefusedState(t *testing.T) (a *arena, allowState, allowShortcut func()) {
	t.Helper()
	a = conditionArena(t)
	a.cast(t, 0, buffBefore)
	a.srv.TickAutosave(t)
	if got := a.savedRows(t, 0, buffBefore); got != 1 {
		t.Fatalf("precondition failed: %d rows autosaved, want 1", got)
	}
	allowShortcut = a.srv.RefuseWrites(t, "character_shortcuts", "INSERT")
	reg := wire.NewPacketWriter(clientpackets.OpcodeRequestShortCutReg)
	reg.WriteInt32(int32(serverpackets.ShortcutAction))
	reg.WriteInt32(3)
	reg.WriteInt32(5)
	reg.WriteInt32(1)
	a.players[0].c.Send(reg.Bytes())
	a.quiet(t)
	allowState = a.srv.RefuseWrites(t, "character_skills_save", "INSERT", "DELETE")
	a.challenge(t, 0, 1)
	a.srv.RequireHeld(t, 2)
	a.players[1].c.Send(encodeDuelSurrender())
	a.srv.AdvanceUntil(t, "duel ends", func() bool {
		return a.standing(t, 0).DuelID() == 0 && a.standing(t, 1).DuelID() == 0
	})
	a.quiet(t)
	a.srv.RequireHeld(t, 3)
	return a, allowState, allowShortcut
}

// nextAutosave runs the autosave that follows an earlier one: the harness
// clock moves AutosaveInitialDelay a tick, the deadline AutosaveInterval.
func (a *arena) nextAutosave(t *testing.T) {
	t.Helper()
	for range task.AutosaveInterval / task.AutosaveInitialDelay {
		a.srv.TickAutosave(t)
	}
}

// TestHeldDuelStateLandsInOrder pins #5734 for the skill state a duel saves
// and clears: both writes are kept and land in order, so no saved row is left.
func TestHeldDuelStateLandsInOrder(t *testing.T) {
	t.Parallel()
	a, allowState, allowShortcut := duelWithRefusedState(t)
	allowState()
	allowShortcut()
	a.srv.RetryHeldWrites(t)
	a.srv.RequireHeld(t, 0)
	if n := a.savedRows(t, 0, 0); n != 0 {
		t.Fatalf("saved rows after the duel's writes landed = %d, want 0", n)
	}
}

// TestAutosaveOutlivesHeldDuelState: an autosave made after the duel is newer
// than the duel's held writes, so they never land over it. While they wait it
// stores no skill state, though the database would take it; once they can land
// it runs them first.
func TestAutosaveOutlivesHeldDuelState(t *testing.T) {
	t.Parallel()
	a, allowState, allowShortcut := duelWithRefusedState(t)
	a.cast(t, 0, buffDuring)
	allowState()
	a.nextAutosave(t)
	a.srv.RequireHeld(t, 3)
	if n := a.savedRows(t, 0, buffDuring); n != 0 {
		t.Fatalf("saved rows while the duel's writes wait = %d, want none written ahead of them", n)
	}
	allowShortcut()
	a.nextAutosave(t)
	a.srv.RetryHeldWrites(t)
	a.srv.RequireHeld(t, 0)
	if n := a.savedRows(t, 0, buffDuring); n != 1 {
		t.Fatalf("saved rows after the autosave = %d, want the running buff's", n)
	}
}

// TestHeldLogoutStateIsRestored: the skill state of a logout the database
// refuses is kept, a selection does not go on without it, and the next session
// has its effects back.
func TestHeldLogoutStateIsRestored(t *testing.T) {
	t.Parallel()
	a := conditionArena(t)
	a.cast(t, 0, buffBefore)
	allow := a.srv.RefuseWrites(t, "character_skills_save", "INSERT")
	ch := a.players[0]
	ch.c.Send(wire.NewPacketWriter(clientpackets.OpcodeLogout).Bytes())
	ch.c.Read() // LeaveWorld
	a.srv.AdvanceUntil(t, "challenger out of the world", func() bool {
		_, ok := a.srv.State.Player(ch.id)
		return !ok
	})
	a.srv.RequireHeld(t, 1)

	allow()
	a.players[0].c = a.srv.DialClient(t, "player1", 1)
	startInWorld(t, a.players[0].c)
	a.srv.RequireHeld(t, 0)
	if _, ok := a.effectsOf(t, 0)[buffBefore]; !ok {
		t.Fatal("the buff of the held logout state is missing after the relog")
	}
}
