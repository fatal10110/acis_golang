package network

import (
	"bytes"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/flow"
	"github.com/fatal10110/acis_golang/shared/wire"
)

func readEnterWorldBurst(t *testing.T, c *testsupport.ScriptedClient, wantDie bool) [][]byte {
	t.Helper()
	frames, _ := flow.ReadEnterWorldBurst(t, c, flow.EnterWorldBurst{
		Compass: readExactCompass,
		Die:     wantDie,
	})
	if want := []byte{serverpackets.OpcodeSendMacroList, 2, 0, 0, 0, 0, 0, 0}; !bytes.Equal(frames[0], want) {
		t.Fatalf("EnterWorld SendMacroList = %x, want %x", frames[0], want)
	}
	if second := wire.NewReader(frames[1][1:]).ReadUint16(); second != serverpackets.OpcodeExStorageMaxCount {
		t.Fatalf("EnterWorld first extended opcode = %#x, want ExStorageMaxCount (%#x)", second, serverpackets.OpcodeExStorageMaxCount)
	}
	return frames
}

// readExactCompass reads the zone code of a login outside every zone.
func readExactCompass(tb testing.TB, c *testsupport.ScriptedClient, _ ...byte) []byte {
	tb.Helper()
	compass := c.Read()
	if want := []byte{0xfe, 0x32, 0, 0x0f, 0, 0, 0}; !bytes.Equal(compass, want) {
		tb.Fatalf("EnterWorld compass = %x, want %x", compass, want)
	}
	return compass
}
