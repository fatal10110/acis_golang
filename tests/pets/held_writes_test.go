package pets

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// refuse makes the database refuse every op ("INSERT", "UPDATE", "DELETE")
// on table until allow is called.
func (h *petWorld) refuse(t *testing.T, table string, ops ...string) (allow func()) {
	t.Helper()
	for _, op := range ops {
		if _, err := h.srv.DB.ExecContext(petCtx(), "CREATE TRIGGER held_"+table+"_"+op+" BEFORE "+op+" ON "+table+" FOR EACH ROW SIGNAL SQLSTATE '45000'"); err != nil {
			t.Fatalf("create %s trigger on %s: %v", op, table, err)
		}
	}
	allow = func() {
		for _, op := range ops {
			if _, err := h.srv.DB.ExecContext(petCtx(), "DROP TRIGGER IF EXISTS held_"+table+"_"+op); err != nil {
				t.Errorf("drop %s trigger on %s: %v", op, table, err)
			}
		}
	}
	t.Cleanup(allow)
	return allow
}

// returnPetUnsaved returns the pet while the database refuses its row, and
// waits until the save gave its attempts up.
func (h *petWorld) returnPetUnsaved(t *testing.T) {
	t.Helper()
	h.client.Send(encodeRequestActionUse(19, false))
	readUntilOpcode(t, h.client, serverpackets.OpcodePetDelete, "PetDelete")
	drainUntilQuiet(t, h.client)
	h.srv.FlushPersistence(t)
}

func (h *petWorld) requireHeld(t *testing.T, want int) {
	t.Helper()
	if got := h.srv.HeldWrites(); got != want {
		t.Fatalf("held writes = %d, want %d", got, want)
	}
}

func (h *petWorld) requireNoPetsRow(t *testing.T, when string) {
	t.Helper()
	if state, ok, err := h.srv.Pets.Get(petCtx(), h.collarID); err != nil || ok {
		t.Fatalf("pets row %s: %+v ok=%v err=%v, want none", when, state, ok, err)
	}
}

// TestFailedPetSaveIsHeldAndRestored pins #5734 for the row a returned pet
// leaves: a save the database refuses is kept, the next summon restores the
// pet from it rather than from the older row, a retry that fails again keeps
// it, and once the database is back the saves land in order.
func TestFailedPetSaveIsHeldAndRestored(t *testing.T) {
	t.Parallel()
	h := bootOwnerWithCollar(t)
	wolf, _ := h.spawnWolf(t)
	wolf.SetHP(80)
	h.returnPet(t)

	allow := h.refuse(t, "pets", "INSERT")
	wolf, _ = h.spawnWolf(t)
	wolf.SetHP(37)
	h.returnPetUnsaved(t)
	h.requireHeld(t, 1)
	if got := h.savedPetState(t).CurHP; got != 80 {
		t.Fatalf("stored HP while the save is refused = %v, want the older 80", got)
	}

	wolf, _ = h.spawnWolf(t)
	if got := wolf.HP(); got != 37 {
		t.Fatalf("HP restored while the save is held = %v, want 37", got)
	}
	wolf.SetHP(21)
	h.returnPetUnsaved(t)
	h.srv.RetryHeldWrites(t)
	h.requireHeld(t, 2)
	wolf, _ = h.spawnWolf(t)
	if got := wolf.HP(); got != 21 {
		t.Fatalf("HP restored with two saves held = %v, want the newer 21", got)
	}

	allow()
	h.srv.RetryHeldWrites(t)
	h.requireHeld(t, 0)
	if got := h.savedPetState(t).CurHP; got != 21 {
		t.Fatalf("stored HP after the retry = %v, want the newer 21", got)
	}
}

// TestAutosavedPetOutlivesAnOlderHeldSave: the autosave of a pet called out
// again while its last save is held lands after that save, so no later retry
// puts the older state back.
func TestAutosavedPetOutlivesAnOlderHeldSave(t *testing.T) {
	t.Parallel()
	h := bootOwnerWithCollar(t)
	wolf, _ := h.spawnWolf(t)
	allow := h.refuse(t, "pets", "INSERT")
	wolf.SetHP(37)
	h.returnPetUnsaved(t)
	h.requireHeld(t, 1)

	wolf, _ = h.spawnWolf(t)
	wolf.SetHP(21)
	allow()
	h.srv.TickAutosave(t)
	h.srv.RetryHeldWrites(t)
	h.requireHeld(t, 0)
	if got := h.savedPetState(t).CurHP; got != 21 {
		t.Fatalf("stored HP after the autosave and a retry = %v, want the autosave's 21", got)
	}
}

// TestHeldPetNameStaysTaken: a rename the database refuses is kept, and
// while the table does not show the name yet, no other pet can take it.
func TestHeldPetNameStaysTaken(t *testing.T) {
	t.Parallel()
	h := bootOwnerWithCollar(t)
	h.spawnWolf(t)
	h2 := h.joinSecondOwner(t, "Rival")
	second, _ := h2.spawnWolf(t)
	drainUntilQuiet(t, h.client)
	drainUntilQuiet(t, h2.client)

	refusedRename := func(when string) {
		t.Helper()
		frames := sysMessages(renameTo(t, h2, "fenrir"))
		if len(frames) != 1 {
			t.Fatalf("second rename %s: %d system messages, want one refusal", when, len(frames))
		}
		assertStaticSystemMessage(t, frames[0], serverpackets.SystemMessageNamingAlreadyInUseByAnotherPet)
		if second.IsNamed() {
			t.Fatalf("second pet named %q %s", second.Name(), when)
		}
	}
	allow := h.refuse(t, "pets", "INSERT")
	frames := renameTo(t, h, "Fenrir")
	if len(frames) != 1 || frames[0][0] != serverpackets.OpcodePetInfo {
		t.Fatalf("rename frames = opcodes %x, want only a refreshed PetInfo", frameOpcodes(frames))
	}
	h.srv.FlushPersistence(t)
	h.requireHeld(t, 1)
	h.requireNoPetsRow(t, "while the rename is refused")
	refusedRename("while the first is held")

	allow()
	h.srv.RetryHeldWrites(t)
	h.requireHeld(t, 0)
	if got := h.savedPetState(t).Name; got != "Fenrir" {
		t.Fatalf("stored name after the retry = %q, want Fenrir", got)
	}
	refusedRename("after the first landed")
}

// TestHeldMountMealIsRestored: the meal a ridden strider had left is kept
// when the database refuses it, and a summon meanwhile restores the pet with
// it although its row, already saved, still shows the older one.
func TestHeldMountMealIsRestored(t *testing.T) {
	t.Parallel()
	h, _ := bootStriderOwner(t, striderRow5, 700)
	h.mountStrider(t, encodeUserCommand(cmdMount))
	before := h.savedPetState(t).Fed
	h.advanceTicks(t, 2)

	allow := h.refuse(t, "pets", "UPDATE")
	h.requireDismounted(t, "/dismount", h.mountCommand(t, cmdDismount))
	h.srv.FlushPersistence(t)
	h.requireHeld(t, 1)
	if got := h.savedPetState(t).Fed; got != before {
		t.Fatalf("stored meal while the write is refused = %d, want the older %d", got, before)
	}
	left := before - 2*striderRow5.rideMeal
	strider, _ := h.spawnWolf(t)
	if got := strider.Fed(); got > left || got <= left-striderRow5.rideMeal {
		t.Fatalf("meal restored while the write is held = %d, want the %d left at the dismount", got, left)
	}

	allow()
	h.srv.RetryHeldWrites(t)
	h.requireHeld(t, 0)
	if got := h.savedPetState(t).Fed; got != left {
		t.Fatalf("stored meal after the retry = %d, want %d", got, left)
	}
}

// TestHeldPetDeleteLandsAfterHeldSave decays a dead pet's corpse while the
// database refuses both its last save and the delete that follows: the row
// is gone once they land, not written back by the save.
func TestHeldPetDeleteLandsAfterHeldSave(t *testing.T) {
	t.Parallel()
	decay := newCorpseDecay(t)
	h := bootOwnerWithCollarOpts(t, []gameservertest.Option{gameservertest.WithDecay(decay.task)})
	decay.attach(h.srv.State)
	h.spawnWolf(t)
	h.returnPet(t)
	wolf, _ := h.spawnWolf(t)
	killPet(t, h, wolf)

	allow := h.refuse(t, "pets", "INSERT", "DELETE")
	decay.passAndTick(t, h.srv, 1201*time.Second)
	readUntilOpcode(t, h.client, serverpackets.OpcodePetDelete, "PetDelete for the decayed pet")
	h.srv.FlushPersistence(t)
	h.requireHeld(t, 2)
	h.savedPetState(t)

	allow()
	h.srv.RetryHeldWrites(t)
	h.requireHeld(t, 0)
	h.requireNoPetsRow(t, "after the held save and delete landed")
}

// TestHeldPetDeleteRestoresNoPet: a corpse decays with its owner away while
// the database refuses to delete both its row and the collar. The owner who
// comes back with that collar calls out a new pet, not the one whose delete
// is still held.
func TestHeldPetDeleteRestoresNoPet(t *testing.T) {
	t.Parallel()
	decay := newCorpseDecay(t)
	h := bootOwnerWithCollarOpts(t, []gameservertest.Option{
		gameservertest.WithDecay(decay.task), gameservertest.WithReuseDelays(0, 0),
	})
	decay.attach(h.srv.State)
	wolf, _ := h.spawnWolf(t)
	fresh := wolf.Exp()
	wolf.AddExpAndSp(100, 0)
	killPet(t, h, wolf)
	h.client.Send(clientwire.SingleOpcode(clientpackets.OpcodeRequestRestart))
	readUntilOpcode(t, h.client, serverpackets.OpcodeCharSelectInfo, "CharSelectInfo")
	h.savedPetState(t)

	h.refuse(t, "pets", "DELETE")
	h.refuse(t, "items", "DELETE")
	decay.passAndTick(t, h.srv, 1201*time.Second)
	h.srv.FlushPersistence(t)
	h.requireHeld(t, 1)

	h.relogIn(t)
	wolf, _ = h.spawnWolf(t)
	if got := wolf.Exp(); wolf.Dead() || got != fresh {
		t.Fatalf("pet called out while the delete is held: dead=%v exp=%d, want a new one with exp %d", wolf.Dead(), got, fresh)
	}
}

// TestDestroyedCollarOutlivesAHeldSave destroys a collar whose pet's save is
// held. The collar's own delete takes the pets row with it at once; the save
// landing later must not leave the row behind.
func TestDestroyedCollarOutlivesAHeldSave(t *testing.T) {
	t.Parallel()
	h := bootOwnerWithCollar(t)
	h.spawnWolf(t)
	allow := h.refuse(t, "pets", "INSERT")
	h.returnPetUnsaved(t)
	h.requireHeld(t, 1)

	h.client.Send(encodeRequestDestroyItem(h.collarID, 1))
	drainFrames(t, h.client)
	if got := h.ownerItemCount(t, wolfCollarID); got != 0 {
		t.Fatalf("owner collar count = %d, want the collar destroyed", got)
	}
	allow()
	h.srv.RetryHeldWrites(t)
	h.requireHeld(t, 0)
	h.requireNoPetsRow(t, "after the destroyed collar's held save landed")
}

// TestLogoutPetSaveLandsAtShutdown logs the owner out with the pet beside
// it while the database refuses the row, and shuts the server down once the
// database is back, with no retry in between: the shutdown lands the save.
func TestLogoutPetSaveLandsAtShutdown(t *testing.T) {
	t.Parallel()
	h := bootOwnerWithCollarOpts(t, []gameservertest.Option{gameservertest.WithReuseDelays(0, 0)})
	wolf, _ := h.spawnWolf(t)
	wolf.SetHP(37)
	allow := h.refuse(t, "pets", "INSERT")
	h.client.Send(clientwire.SingleOpcode(clientpackets.OpcodeRequestRestart))
	readUntilOpcode(t, h.client, serverpackets.OpcodeCharSelectInfo, "CharSelectInfo")
	h.srv.FlushPersistence(t)
	h.requireHeld(t, 1)
	h.requireNoPetsRow(t, "while the logout save is refused")

	allow()
	h.srv.Shutdown(t)
	state, ok, err := h.srv.Pets.Get(petCtx(), h.collarID)
	if err != nil || !ok || state.CurHP != 37 {
		t.Fatalf("pets row after the shutdown = %+v ok=%v err=%v, want HP 37", state, ok, err)
	}
}
