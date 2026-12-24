package flow

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// EnterWorldBurst says what one suite accepts around the EnterWorld reply
// burst. The burst's own frames and their order are the same for every suite.
type EnterWorldBurst struct {
	// Compass reads the zone code that follows EtcStatusUpdate. It is passed
	// Skip. It is required.
	Compass func(tb testing.TB, c *testsupport.ScriptedClient, skip ...byte) []byte
	// WeightRefresh, when set, takes the first frame after UserInfo and returns
	// the first one past the carried-weight refresh, which must be ItemList.
	WeightRefresh func(tb testing.TB, c *testsupport.ScriptedClient, frame []byte) []byte
	// Skip lists the spawn opcodes tolerated ahead of the first frame, or ahead
	// of every frame when SkipBetween is set.
	Skip        []byte
	SkipBetween bool
	// SpawnProtected expects the spawn protection's UserInfo between
	// EtcStatusUpdate and the zone code.
	SpawnProtected bool
	// Die expects the Die of a character that logs in dead, ahead of
	// SkillCoolTime.
	Die bool
}

// ReadEnterWorldBurst consumes the EnterWorld reply burst, checking each
// frame's opcode in wire order. It returns the burst frames and, apart from
// them, the zone code.
func ReadEnterWorldBurst(tb testing.TB, c *testsupport.ScriptedClient, b EnterWorldBurst) (frames [][]byte, compass []byte) {
	tb.Helper()
	want := []byte{
		serverpackets.OpcodeSendMacroList,
		serverpackets.OpcodeExtended,
		serverpackets.OpcodeHennaInfo,
		serverpackets.OpcodeEtcStatusUpdate,
		serverpackets.OpcodeSystemMessage,
		serverpackets.OpcodeSystemMessage,
		serverpackets.OpcodeQuestList,
		serverpackets.OpcodeSkillList,
		serverpackets.OpcodeFriendList,
		serverpackets.OpcodeUserInfo,
		serverpackets.OpcodeItemList,
		serverpackets.OpcodeShortCutInit,
	}
	if b.Die {
		want = append(want, serverpackets.OpcodeDie)
	}
	want = append(want, serverpackets.OpcodeSkillCoolTime, serverpackets.OpcodeActionFailed)

	frames = make([][]byte, 0, len(want))
	for i, opcode := range want {
		frame := c.Read()
		for (i == 0 || b.SkipBetween) && len(frame) > 0 && slices.Contains(b.Skip, frame[0]) {
			frame = c.Read()
		}
		if opcode == serverpackets.OpcodeItemList && b.WeightRefresh != nil {
			frame = b.WeightRefresh(tb, c, frame)
		}
		if len(frame) == 0 {
			tb.Fatalf("EnterWorld frame %d (want %#x) never arrived", i, opcode)
		}
		if frame[0] != opcode {
			tb.Fatalf("EnterWorld frame %d opcode = %#x, want %#x", i, frame[0], opcode)
		}
		frames = append(frames, frame)
		if opcode == serverpackets.OpcodeEtcStatusUpdate {
			if b.SpawnProtected {
				AssertFrameOpcode(tb, c.Read(), serverpackets.OpcodeUserInfo, "spawn protection UserInfo after EtcStatusUpdate")
			}
			compass = b.Compass(tb, c, b.Skip...)
		}
	}
	return frames, compass
}
