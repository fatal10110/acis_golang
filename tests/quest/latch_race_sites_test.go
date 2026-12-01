package quest

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/script"
)

// raceEvent raises the quest's event hook on n on tries goroutines at once
// and returns the pages answered.
func raceEvent(t *testing.T, w *dialogWorld, quest, event string, n *script.NPC, tries int) []string {
	t.Helper()
	return raceHook(t, w.srv, w.player, quest, tries, func(sc *script.Script, p *script.Player) string {
		return sc.Hooks.OnEvent(sc, script.Event{Name: event, NPC: n, Player: p})
	})
}

// TestQ025RacingWakesCallOnePawn (#5095): 32 wakes of the bookshelf raised
// together call one Triol's pawn.
func TestQ025RacingWakesCallOnePawn(t *testing.T) {
	t.Parallel()
	w := q025World(t, q025PawnAt, map[string]string{"<cond>": "6", "state": "8", "bookshelf": "31533"}, map[string][]string{
		"3153x-07.htm": nil, "3153x-08.htm": nil, "3153x-09.htm": nil,
	}, "shelf", q025Shelf)
	raceEvent(t, w, q025Name, "3153x-07.htm", npcsOf(w.srv, q025Shelf)[0], 32)
	if got := len(npcsOf(w.srv, q025Pawn)); got != 1 {
		t.Fatalf("%d pawns in the world after 32 racing wakes, want 1", got)
	}
}

// TestQ501RacingAsksPlaceOneSetOfBoxes (#5095): 32 asks for the boxes
// raised together place one set of 16; every other ask is refused
// (30758-03a.htm).
func TestQ501RacingAsksPlaceOneSetOfBoxes(t *testing.T) {
	t.Parallel()
	w := q501Boot(t, false, 3, map[string]string{"3835": "true"}, nil)
	w.enterChief(t, false)
	athrea := script.NPCOf(w.spawnFolk(t, "athrea", q501Athrea, 40, 0, 0))
	w.shows(t, "first request", w.talk(t, "athrea"), "athrea", "30758-01.htm")
	// Enough distinct special places and kinds for a set per ask (4 + 16
	// draws each), so a second set would stand rather than spin.
	w.rolls.queue(slices.Repeat([]int{0, 1, 2, 3}, 5*32)...)
	pages := raceEvent(t, w.dialogWorld, q501Name, "30758-03.htm", athrea, 32)
	if placing, refused := pageCount(pages, "30758-03.htm"), pageCount(pages, "30758-03a.htm"); placing != 1 || refused != 31 {
		t.Fatalf("%d asks placed the boxes and %d were refused, want 1 and 31", placing, refused)
	}
	placed := 0
	for id := int32(q501FirstBox); id <= q501LastBox; id++ {
		placed += len(npcsOf(w.srv, id))
	}
	if placed != 16 {
		t.Fatalf("%d boxes placed by 32 racing asks, want 16", placed)
	}
}

// TestThirdClassTabletsRacingTalksCallOneFight (#5095): 32 talks raised
// together on the third tablet wake one corrupted knight, and on the sixth
// call one defender and one attacker; one talk is answered with the fight
// it started.
func TestThirdClassTabletsRacingTalksCallOneFight(t *testing.T) {
	t.Parallel()
	const tries = 32
	t.Run("third tablet", func(t *testing.T) {
		t.Parallel()
		w := bootSaga(t, 8, nil)
		tablet := script.NPCOf(w.spawnFolk(t, "tablet3", tablet3ID, -40, 0, 0))
		pages := raceEvent(t, w, q070Name, "7-1", tablet, tries)
		if got := pageCount(pages, "7-02.htm"); got != 1 {
			t.Fatalf("%d talks woke the knight, want 1", got)
		}
		if got := len(npcsOf(w.srv, corruptedID)); got != 1 {
			t.Fatalf("%d knights after %d racing talks, want 1", got, tries)
		}
	})
	t.Run("sixth tablet", func(t *testing.T) {
		t.Parallel()
		w := bootSaga(t, 17, nil)
		tablet := script.NPCOf(w.spawnFolk(t, "tablet6", tablet6ID, -40, 0, 0))
		pages := raceEvent(t, w, q070Name, "10-1", tablet, tries)
		if got := pageCount(pages, "10-02.htm"); got != 1 {
			t.Fatalf("%d talks called the fight, want 1", got)
		}
		if d, a := len(npcsOf(w.srv, defenderID)), len(npcsOf(w.srv, attackerID)); d != 1 || a != 1 {
			t.Fatalf("%d defenders and %d attackers after %d racing talks, want 1 and 1", d, a, tries)
		}
	})
}
