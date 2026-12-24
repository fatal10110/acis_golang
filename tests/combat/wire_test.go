package combat

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/internal/testsupport/flow"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

func encodeLogout() []byte {
	return wire.NewPacketWriter(clientpackets.OpcodeLogout).Bytes()
}

// encodeAttackRequest mirrors the client's AttackRequest: the same
// target-and-origin shape an Action click carries.
func encodeAttackRequest(objectID int32, x, y, z int32, shift bool) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeAttackRequest)
	w.WriteInt32(objectID)
	w.WriteInt32(x)
	w.WriteInt32(y)
	w.WriteInt32(z)
	w.WriteUint8(wire.BoolByte(shift))
	return w.Bytes()
}

func encodeRequestTargetCancel(unselect int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestTargetCancel)
	w.WriteInt32(unselect)
	return w.Bytes()
}

func encodeRequestChangeWaitType(stand bool) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestChangeWaitType)
	w.WriteInt32(wire.BoolInt32(stand))
	return w.Bytes()
}

func encodeMoveBackwardToLocation(targetX, targetY, targetZ int32) []byte {
	return clientwire.MoveBackwardToLocation(
		location.Location{X: int(targetX), Y: int(targetY), Z: int(targetZ)},
		location.Location{X: 10, Y: 20, Z: 30}, 1)
}

func encodeRequestMagicSkillUse(skillID int32, ctrl, shift bool) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestMagicSkillUse)
	w.WriteInt32(skillID)
	w.WriteInt32(wire.BoolInt32(ctrl))
	w.WriteUint8(wire.BoolByte(shift))
	return w.Bytes()
}

func encodeRequestActionUse(actionID int32, ctrl bool) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestActionUse)
	w.WriteInt32(actionID)
	w.WriteInt32(wire.BoolInt32(ctrl))
	w.WriteUint8(0)
	return w.Bytes()
}

func encodeRequestRestartPoint(requestType int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestRestartPoint)
	w.WriteInt32(requestType)
	return w.Bytes()
}

// startInWorld selects slot 0 and enters the world, consuming the fixed
// EnterWorld reply burst plus every trailing frame so callers read their own
// flow's frames from a quiet stream.
func startInWorld(t *testing.T, c *testsupport.ScriptedClient) {
	t.Helper()
	flow.SelectCharacter(t, c)
	c.Send(clientwire.EnterWorld())
	readEnterWorldBurst(t, c)
	drainUntilQuiet(t, c)
}

// readEnterWorldBurst consumes the fixed EnterWorld reply burst in wire
// order, skipping other players' spawn broadcasts (CharInfo) the server can
// interleave whenever someone is already in the shared spawn region.
func readEnterWorldBurst(t *testing.T, c *testsupport.ScriptedClient) {
	t.Helper()
	readEnterWorldBurstOf(t, c, false)
}

// readProtectedEnterWorldBurst is readEnterWorldBurst with a spawn
// protection window configured: the protection's UserInfo follows the
// EtcStatusUpdate (after the clan block and the Seal of Strife skill) and
// leads the spawn's compass (EnterWorld.java:188-191).
func readProtectedEnterWorldBurst(t *testing.T, c *testsupport.ScriptedClient) {
	t.Helper()
	readEnterWorldBurstOf(t, c, true)
}

func readEnterWorldBurstOf(t *testing.T, c *testsupport.ScriptedClient, protected bool) {
	t.Helper()
	flow.ReadEnterWorldBurst(t, c, flow.EnterWorldBurst{
		Compass: gameservertest.ReadInitialCompass,
		// Other players' spawn broadcasts can interleave whenever someone is
		// already in the shared spawn region.
		Skip:           []byte{serverpackets.OpcodeCharInfo, serverpackets.OpcodeRelationChanged},
		SkipBetween:    true,
		SpawnProtected: protected,
	})
}

var drainUntilQuiet = flow.DrainFrames

// readUntil collects frames until one matches want, returning every frame
// read including the match.
func readUntil(t *testing.T, c *testsupport.ScriptedClient, want byte, what string) [][]byte {
	t.Helper()
	for i := 0; i < 100; i++ {
		frame := c.ReadWithTimeout(time.Second)
		if frame == nil {
			t.Fatalf("%s never arrived", what)
		}
		if frame[0] == want {
			return [][]byte{frame}
		}
	}
	t.Fatalf("%s not found within 100 frames", what)
	return nil
}

// logoutPersisted logs c out and waits until its character's save has
// landed: the server closes the connection after the detach has queued the
// save, and the flush drains it.
func logoutPersisted(t *testing.T, srv *gameservertest.Server, c *scriptedClient) {
	t.Helper()
	c.Send(encodeLogout())
	if !c.AwaitClose(5 * time.Second) {
		t.Fatal("server kept the connection open after Logout")
	}
	srv.FlushPersistence(t)
}

var assertFrameOpcode = flow.AssertFrameOpcode

func wireReader(payload []byte) *wire.Reader {
	return wire.NewReader(payload)
}

// assertSystemMessageSkillFrame asserts a SystemMessage carrying one
// skill-name parameter.
func assertSystemMessageSkillFrame(t *testing.T, frame []byte, messageID int, skillID, level int32) {
	t.Helper()
	assertFrameOpcode(t, frame, serverpackets.OpcodeSystemMessage, "SystemMessage")
	r := wireReader(frame[1:])
	if id := r.ReadInt32(); id != int32(messageID) {
		t.Fatalf("SystemMessage id = %d, want %d", id, messageID)
	}
	if params := r.ReadInt32(); params != 1 {
		t.Fatalf("SystemMessage params = %d, want 1", params)
	}
	if typ := r.ReadInt32(); typ != serverpackets.SystemMessageParamSkillName {
		t.Fatalf("SystemMessage param type = %d, want skill name", typ)
	}
	if id := r.ReadInt32(); id != skillID {
		t.Fatalf("SystemMessage skill id = %d, want %d", id, skillID)
	}
	if got := r.ReadInt32(); got != level {
		t.Fatalf("SystemMessage skill level = %d, want %d", got, level)
	}
	if err := r.Err(); err != nil {
		t.Fatalf("read SystemMessage: %v", err)
	}
}

// assertSystemMessageNumber asserts a SystemMessage whose only parameter is
// one number.
func assertSystemMessageNumber(t *testing.T, frame []byte, messageID int, values ...int32) {
	t.Helper()
	assertFrameOpcode(t, frame, serverpackets.OpcodeSystemMessage, "SystemMessage")
	r := wireReader(frame[1:])
	if id := r.ReadInt32(); id != int32(messageID) {
		t.Fatalf("SystemMessage id = %d, want %d", id, messageID)
	}
	if params := r.ReadInt32(); params != int32(len(values)) {
		t.Fatalf("SystemMessage params = %d, want %d", params, len(values))
	}
	for _, value := range values {
		if typ := r.ReadInt32(); typ != serverpackets.SystemMessageParamNumber {
			t.Fatalf("SystemMessage param type = %d, want number", typ)
		}
		if got := r.ReadInt32(); got != value {
			t.Fatalf("SystemMessage param value = %d, want %d", got, value)
		}
	}
	if err := r.Err(); err != nil {
		t.Fatalf("read SystemMessage: %v", err)
	}
}
