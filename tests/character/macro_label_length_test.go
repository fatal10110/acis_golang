package character

import (
	"context"
	"reflect"
	"strings"
	"testing"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/macro"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestMacroNameAndAcronymFitTheirColumns: a macro whose name is longer than
// 40 characters or whose acronym is longer than 4 is refused as invalid
// before the list holds it (parity exception, #4671). A character counts as
// the database counts it, so one outside the basic plane counts once: a
// macro filling both columns with such characters is accepted and stored.
func TestMacroNameAndAcronymFitTheirColumns(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 1, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
	)
	c := srv.Client
	objID := srv.SoleObjectID(t)

	c.Send(encodeRequestGameStart(0))
	c.Read() // SSQInfo
	c.Read() // CharSelected
	c.Send(encodeEnterWorld())
	readEnterWorldBurst(t, c)
	drainQuiet(t, c)

	const astral = "\U0001F5E1" // two UTF-16 units, one column character
	name, acronym := strings.Repeat(astral, 40), strings.Repeat(astral, 4)
	c.Send(encodeRequestMakeMacro(0, name, "", acronym, 0))
	if list := readMacroList(t, c); len(list) != 1 || list[0].id != 1000 || list[0].name != name {
		t.Fatalf("SendMacroList = %+v, want macro 1000 with the 40-character name", list)
	}

	for _, tc := range []struct {
		label   string
		payload []byte
		want    int32
	}{
		{"name of 41", encodeRequestMakeMacro(0, strings.Repeat("n", 41), "", "A", 0), 810},
		{"acronym of 5", encodeRequestMakeMacro(0, "Short", "", "ABCDE", 0), 810},
		{"edit to a name of 41", encodeRequestMakeMacro(1000, strings.Repeat(astral, 41), "", "", 0), 810},
		// The reference's own refusals are answered first.
		{"name of 41, description of 33", encodeRequestMakeMacro(0, strings.Repeat("n", 41), strings.Repeat("d", 33), "", 0), 837},
	} {
		c.Send(tc.payload)
		if got := readSystemMessageID(t, c); got != tc.want {
			t.Fatalf("%s: system message %d, want %d", tc.label, got, tc.want)
		}
		if queued := c.ReadQueued(); len(queued) != 0 {
			t.Fatalf("%s: %d frames after the refusal, want none", tc.label, len(queued))
		}
	}

	// The refused macros were never registered: the next accepted one takes
	// the next id and the list holds the two.
	c.Send(encodeRequestMakeMacro(0, "Next", "", "ABCD", 0))
	list := readMacroList(t, c)
	if !reflect.DeepEqual(macroIDs(list), []int32{1000, 1001}) || list[0].name != name {
		t.Fatalf("SendMacroList = %+v, want macro 1000 unchanged and 1001", list)
	}

	srv.FlushPersistence(t)
	rows, err := gamesql.NewMacroStore(srv.DB).ListByOwner(context.Background(), objID)
	if err != nil {
		t.Fatalf("list macros: %v", err)
	}
	want := []macro.Row{
		{ID: 1000, Name: name, Acronym: acronym, CommandsValid: true},
		{ID: 1001, Name: "Next", Acronym: "ABCD", CommandsValid: true},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("stored macros = %+v, want %+v", rows, want)
	}
}
