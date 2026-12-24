package scenario

import (
	"encoding/binary"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
)

func TestWalksKeptUntilSpent(t *testing.T) {
	moving := func(opcode byte, obj int32) []byte {
		return binary.LittleEndian.AppendUint32([]byte{opcode}, uint32(obj))
	}
	const knight, court, idle = 7, 8, 9

	w := walks{}
	w.note("hit", [][]byte{moving(serverpackets.OpcodeMoveToPawn, knight)})
	w.note("hit", [][]byte{moving(serverpackets.OpcodeMoveToLocation, court)})
	// A creature that was only stopped never started a walk.
	w.note("tick", [][]byte{moving(serverpackets.OpcodeStopMove, idle)})
	if w.spend(idle) {
		t.Error("a walk that never started is taken as started")
	}
	if !w.spend(knight) {
		t.Error("the walk an earlier step started is lost")
	}
	if w.spend(knight) {
		t.Error("a walk step takes a walk an earlier one spent")
	}
	w.note("walk", [][]byte{moving(serverpackets.OpcodeMoveToLocation, knight)})
	if w.spend(knight) {
		t.Error("what a walk step sent is taken as a new walk")
	}
	if !w.spend(court) {
		t.Error("another NPC's walk step dropped the walk")
	}

	w.note("tick", [][]byte{moving(serverpackets.OpcodeMoveToLocation, knight)})
	w.note("advance", nil)
	if w.spend(knight) {
		t.Error("a walk from before an advance step is taken as this one")
	}
}
