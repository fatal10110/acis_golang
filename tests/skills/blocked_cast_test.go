package skills

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// TestBlockedCastSendsDistTooFarThenMoveToLocation pins the player CAST
// blocked-arrival arm: DIST_TOO_FAR_CASTING_STOPPED (748) then the base
// same-cell MoveToLocation correction.
func TestBlockedCastSendsDistTooFarThenMoveToLocation(t *testing.T) {
	t.Parallel()
	geo := &gameservertest.GateGeo{}
	srv := bootBlockedGroundCast(t, geo)
	c, objID := srv.Client, srv.SoleObjectID(t)

	c.Send(encodeRequestExMagicSkillUseGround(200, 20, 30, 5, false, false))
	assertFrameOpcode(t, c.Read(), serverpackets.OpcodeMoveToLocation, "cast approach")

	advanced := srv.TickPlayerBlocked(t, objID, geo)
	assertStaticSystemMessage(t, c.Read(), serverpackets.SystemMessageDistTooFarCastingStopped)
	frame := c.Read()
	if frame[0] == serverpackets.OpcodeStopMove {
		t.Fatalf("blocked CAST opcode = StopMove (%#x), want MoveToLocation (%#x)", frame[0], serverpackets.OpcodeMoveToLocation)
	}
	assertFrameOpcode(t, frame, serverpackets.OpcodeMoveToLocation, "CAST blocked correction")
	objectID, dest, origin := gameservertest.ReadMoveToLocationCoords(t, frame)
	if objectID != objID {
		t.Fatalf("MoveToLocation object id = %d, want %d", objectID, objID)
	}
	if dest != advanced || origin != advanced {
		t.Fatalf("MoveToLocation dest/origin = %+v/%+v, want advanced cell %+v", dest, origin, advanced)
	}
	drainUntilQuiet(t, c)
}

// TestBlockedWalkAfterGroundCastBroadcastsMoveToLocation pins that a later
// client walk replaces the parked CAST slot: blocked arrival is MOVE_TO
// (same-cell MoveToLocation only), not DIST_TOO_FAR_CASTING_STOPPED.
func TestBlockedWalkAfterGroundCastBroadcastsMoveToLocation(t *testing.T) {
	t.Parallel()
	geo := &gameservertest.GateGeo{}
	srv := bootBlockedGroundCast(t, geo)
	c, objID := srv.Client, srv.SoleObjectID(t)

	c.Send(encodeRequestExMagicSkillUseGround(200, 20, 30, 5, false, false))
	assertFrameOpcode(t, c.Read(), serverpackets.OpcodeMoveToLocation, "cast approach")

	c.Send(encodeWalk(80, 20, 30))
	drainUntilQuiet(t, c)

	advanced := srv.TickPlayerBlocked(t, objID, geo)
	frame := c.Read()
	if frame[0] == serverpackets.OpcodeSystemMessage {
		t.Fatalf("MOVE_TO after CAST approach sent SystemMessage, want MoveToLocation")
	}
	if frame[0] == serverpackets.OpcodeStopMove {
		t.Fatalf("MOVE_TO after CAST approach sent StopMove, want MoveToLocation")
	}
	assertFrameOpcode(t, frame, serverpackets.OpcodeMoveToLocation, "MOVE_TO blocked correction")
	objectID, dest, origin := gameservertest.ReadMoveToLocationCoords(t, frame)
	if objectID != objID {
		t.Fatalf("MoveToLocation object id = %d, want %d", objectID, objID)
	}
	if dest != advanced || origin != advanced {
		t.Fatalf("MoveToLocation dest/origin = %+v/%+v, want advanced cell %+v", dest, origin, advanced)
	}
	drainUntilQuiet(t, c)
}

// TestBlockedPickupAfterGroundCastBroadcastsMoveToLocation pins that a
// later out-of-range pickup walk replaces the parked CAST slot: blocked
// arrival is PICK_UP (same-cell MoveToLocation only), not
// DIST_TOO_FAR_CASTING_STOPPED.
func TestBlockedPickupAfterGroundCastBroadcastsMoveToLocation(t *testing.T) {
	t.Parallel()
	geo := &gameservertest.GateGeo{}
	srv := bootBlockedGroundCast(t, geo)
	c, objID := srv.Client, srv.SoleObjectID(t)

	c.Send(encodeRequestExMagicSkillUseGround(200, 20, 30, 5, false, false))
	assertFrameOpcode(t, c.Read(), serverpackets.OpcodeMoveToLocation, "cast approach")

	srv.SeedGroundItem(t, objID, item.AdenaID, 1, 200, 20, 30)
	drainUntilQuiet(t, c)
	snaps := srv.GroundItems.Snapshots(nil)
	if len(snaps) != 1 {
		t.Fatalf("tracked ground items = %d, want 1", len(snaps))
	}
	px, py, pz := srv.PlayerPosition(t, objID)
	c.Send(clientwire.Action(snaps[0].ObjectID, int32(px), int32(py), int32(pz), false))
	drainUntilQuiet(t, c)

	advanced := srv.TickPlayerBlocked(t, objID, geo)
	frame := c.Read()
	if frame[0] == serverpackets.OpcodeSystemMessage {
		t.Fatalf("PICK_UP after CAST approach sent SystemMessage, want MoveToLocation")
	}
	if frame[0] == serverpackets.OpcodeStopMove {
		t.Fatalf("PICK_UP after CAST approach sent StopMove, want MoveToLocation")
	}
	assertFrameOpcode(t, frame, serverpackets.OpcodeMoveToLocation, "PICK_UP blocked correction")
	objectID, dest, origin := gameservertest.ReadMoveToLocationCoords(t, frame)
	if objectID != objID {
		t.Fatalf("MoveToLocation object id = %d, want %d", objectID, objID)
	}
	if dest != advanced || origin != advanced {
		t.Fatalf("MoveToLocation dest/origin = %+v/%+v, want advanced cell %+v", dest, origin, advanced)
	}
	drainUntilQuiet(t, c)
}

// TestBlockedAttackAfterGroundCastBroadcastsMoveToLocation pins that an
// attack chase replaces the parked CAST slot: blocked arrival is ATTACK
// (same-cell MoveToLocation only), not DIST_TOO_FAR_CASTING_STOPPED.
func TestBlockedAttackAfterGroundCastBroadcastsMoveToLocation(t *testing.T) {
	t.Parallel()
	geo := &gameservertest.GateGeo{}
	srv := bootBlockedGroundCast(t, geo)
	c, objID := srv.Client, srv.SoleObjectID(t)

	c.Send(encodeRequestExMagicSkillUseGround(200, 20, 30, 5, false, false))
	assertFrameOpcode(t, c.Read(), serverpackets.OpcodeMoveToLocation, "cast approach")

	startDistantAttackChase(t, srv, objID)

	advanced := srv.TickPlayerBlocked(t, objID, geo)
	frame := c.Read()
	if frame[0] == serverpackets.OpcodeSystemMessage {
		t.Fatalf("ATTACK after CAST approach sent SystemMessage, want MoveToLocation")
	}
	if frame[0] == serverpackets.OpcodeStopMove {
		t.Fatalf("ATTACK after CAST approach sent StopMove, want MoveToLocation")
	}
	assertFrameOpcode(t, frame, serverpackets.OpcodeMoveToLocation, "ATTACK blocked correction")
	objectID, dest, origin := gameservertest.ReadMoveToLocationCoords(t, frame)
	if objectID != objID {
		t.Fatalf("MoveToLocation object id = %d, want %d", objectID, objID)
	}
	if dest != advanced || origin != advanced {
		t.Fatalf("MoveToLocation dest/origin = %+v/%+v, want advanced cell %+v", dest, origin, advanced)
	}
	drainUntilQuiet(t, c)
}

func startDistantAttackChase(t *testing.T, srv *gameservertest.Server, objID int32) {
	t.Helper()
	hostile := srv.SpawnHostileNPCAt(t, location.Location{X: 600, Y: 20, Z: 30})
	drainUntilQuiet(t, srv.Client)
	px, py, pz := srv.PlayerPosition(t, objID)
	srv.Client.Send(clientwire.Action(hostile.ObjectID(), int32(px), int32(py), int32(pz), false))
	drainUntilQuiet(t, srv.Client)
	srv.Client.Send(clientwire.Action(hostile.ObjectID(), int32(px), int32(py), int32(pz), false))
	drainUntilQuiet(t, srv.Client)
}

func bootBlockedGroundCast(t *testing.T, geo *gameservertest.GateGeo) *gameservertest.Server {
	t.Helper()
	srv := bootBlockedGroundCastOffline(t, geo)
	startInWorld(t, srv.Client)
	return srv
}

// bootBlockedGroundCastOffline is bootBlockedGroundCast before the
// character enters the world, so a caller can seed inventory rows first.
func bootBlockedGroundCastOffline(t *testing.T, geo *gameservertest.GateGeo) *gameservertest.Server {
	t.Helper()
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 5, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithGeo(geo),
		gameservertest.WithSkills(skillPersistence(t, []modelskill.Definition{{
			ID: 5, Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetGround,
			CastRange: 40, HitTime: 500, StaticHitTime: true, SkillType: "BUFF",
			Effects: []modelskill.EffectTemplate{{Name: "Buff", Time: 60, Icon: true}},
		}})),
	)
	seedKnownSkill(t, srv, srv.SoleObjectID(t), 5, 1)
	return srv
}
