package admin

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// TestAdminCastlePageFollowsTheGates has the game master start Gludio's
// siege, give the castle to the attacking Raider's clan and end the siege,
// one of the castle's gates standing open beside it each time. Each command
// closes the gate, and the castle's page comes behind it: AdminSiege
// sends the page once the siege's step has returned.
func TestAdminCastlePageFollowsTheGates(t *testing.T) {
	t.Parallel()
	gate := reloadDoor(adminDoorID, 100, true)
	gate.Name = "gludio_castle_outter_001"
	w := bootSiegeAdmin(t, gameservertest.WithDoors(gate))
	d, ok := w.srv.WorldObjects.Door(adminDoorID)
	if !ok {
		t.Fatal("gate missing")
	}
	w.target(t, w.raiderID)
	w.siege(t, "attack gludio_castle")

	for _, cmd := range []string{"siege start gludio_castle", "castle set gludio_castle", "siege end gludio_castle"} {
		w.srv.WorldObjects.SetDoorOpen(adminDoorID, true)
		drain(t, w.gm)
		if !d.Opened() {
			t.Fatalf("the gate is closed before //%s", cmd)
		}
		frames := exchange(t, w.gm, encodeBuildCmd(cmd))
		requireDoorShown(t, "//"+cmd, frames, d, true)
		ops := testsupport.FrameOpcodes(frames)
		page := slices.Index(ops, serverpackets.OpcodeNpcHtmlMessage)
		if page < 0 || slices.Contains(ops[page:], serverpackets.OpcodeDoorStatusUpdate) {
			t.Fatalf("//%s frames = %x, want the page behind the gate", cmd, ops)
		}
	}
}
