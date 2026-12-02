package lifecycle

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/commons/wire"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/clientpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
)

// TestRequestNewCharacterRowsCarryRaceAndStats boots root professions with
// distinct base stats and reads every creation-screen row: the race of the
// profession's line, its id, and each base stat bracketed by 0x46 and 0x0a.
func TestRequestNewCharacterRowsCarryRaceAndStats(t *testing.T) {
	t.Parallel()
	stats := func(k int) [6]int32 {
		return [6]int32{int32(10 + k), int32(20 + k), int32(30 + k), int32(40 + k), int32(50 + k), int32(60 + k)}
	}
	roots := []int{10, 18, 25, 31, 38, 44, 49, 53}
	var tmpls []*player.Template
	for k, id := range roots {
		tmpl := gameservertest.ClassTemplate()
		tmpl.ID = id
		s := stats(k + 1)
		tmpl.STR, tmpl.DEX, tmpl.CON, tmpl.INT, tmpl.WIT, tmpl.MEN = int(s[0]), int(s[1]), int(s[2]), int(s[3]), int(s[4]), int(s[5])
		tmpls = append(tmpls, tmpl)
	}
	srv := gameservertest.Boot(t, gameservertest.WithAccount("rows"), gameservertest.WithCharacter("Rows", 5, 0), gameservertest.WithWantChars(1),
		gameservertest.WithClassTemplates(tmpls...))
	srv.Client.Send(clientwire.SingleOpcode(clientpackets.OpcodeRequestNewCharacter))
	frame := srv.Client.Read()
	assertFrameOpcode(t, frame, serverpackets.OpcodeNewCharacterSuccess, "RequestNewCharacter answer")

	human := gameservertest.ClassTemplate()
	humanStats := [6]int32{int32(human.STR), int32(human.DEX), int32(human.CON), int32(human.INT), int32(human.WIT), int32(human.MEN)}
	want := []struct {
		race, class int32
		stats       [6]int32
	}{
		{0, 0, humanStats},
		{0, 0, humanStats},
		{0, 10, stats(1)},
		{1, 18, stats(2)},
		{1, 25, stats(3)},
		{2, 31, stats(4)},
		{2, 38, stats(5)},
		{3, 44, stats(6)},
		{3, 49, stats(7)},
		{4, 53, stats(8)},
	}
	r := wire.NewReader(frame[1:])
	if count := r.ReadInt32(); count != int32(len(want)) {
		t.Fatalf("entries = %d, want %d", count, len(want))
	}
	for i, w := range want {
		race, class := r.ReadInt32(), r.ReadInt32()
		if race != w.race || class != w.class {
			t.Fatalf("row %d: race, class = %d, %d, want %d, %d", i, race, class, w.race, w.class)
		}
		for j, stat := range w.stats {
			if lo, got, hi := r.ReadInt32(), r.ReadInt32(), r.ReadInt32(); lo != 0x46 || got != stat || hi != 0x0a {
				t.Fatalf("row %d stat %d = [%#x %d %#x], want [0x46 %d 0xa]", i, j, lo, got, hi, stat)
			}
		}
	}
	if r.Remaining() != 0 {
		t.Fatalf("%d trailing bytes", r.Remaining())
	}
}
