package combat

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// assertStanceShown reads an NPC's stance switch as observers see it
// (Npc.setWalkOrRun): ChangeMoveType to running, then the NPC's NpcInfo.
func assertStanceShown(t *testing.T, c *scriptedClient, what string, objectID int32, running bool) {
	t.Helper()
	assertChangeMoveType(t, mustRead(t, c, what), objectID, running)
	assertStanceNpcInfo(t, mustRead(t, c, what+" NpcInfo"), objectID)
}

// assertStanceShownAfterSwing is assertStanceShown for an NPC switched to
// running right after its swing's Attack. The swing's hit runs on its own
// timer. A driven clock holds that timer, so the switch's frames are the
// next two. On the wall clock the hit can land before the switch, or between
// its two frames, so the hit's own frames are passed over there; the
// ChangeMoveType still precedes the NpcInfo.
func assertStanceShownAfterSwing(t *testing.T, srv *gameservertest.Server, what string, objectID int32) {
	t.Helper()
	if srv.DrivesClock() {
		assertStanceShown(t, srv.Client, what, objectID, true)
		return
	}
	frame := readUntilWithout(t, srv, objectID, serverpackets.OpcodeChangeMoveType, serverpackets.OpcodeNPCInfo, what)
	assertChangeMoveType(t, frame, objectID, true)
	readUntilWithout(t, srv, objectID, serverpackets.OpcodeNPCInfo, serverpackets.OpcodeChangeMoveType, what+" NpcInfo")
}

// assertStanceNpcInfo checks that frame is the NpcInfo of objectID a stance
// switch shows after its ChangeMoveType.
func assertStanceNpcInfo(t *testing.T, frame []byte, objectID int32) {
	t.Helper()
	assertFrameOpcode(t, frame, serverpackets.OpcodeNPCInfo, "stance NpcInfo")
	if got := wireReader(frame[1:]).ReadInt32(); got != objectID {
		t.Fatalf("stance NpcInfo object id = %d, want %d", got, objectID)
	}
}
