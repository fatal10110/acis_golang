package ai

import (
	"maps"
	"sync"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// raceEvents raises the script name's event hook with event on n
// goroutines at once, each as one invocation off the character's queue,
// the way hooks raised on several players' queues run together, and
// returns the pages the hooks answered.
func raceEvents(t *testing.T, srv *gameservertest.Server, objID int32, name string, npc *script.NPC, event string, n int) []string {
	t.Helper()
	invoke := srv.ScriptOffQueue(t, objID, name)
	pages := make([]string, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			if !invoke(func(sc *script.Script, p *script.Player) {
				pages[i] = sc.Hooks.OnEvent(sc, script.Event{Name: event, NPC: npc, Player: p})
			}) {
				t.Errorf("entry %d panicked", i)
			}
		})
	}
	close(start)
	wg.Wait()
	srv.Settle(t)
	return pages
}

// count returns how many of pages are page.
func count(pages []string, page string) int {
	n := 0
	for _, p := range pages {
		if p == page {
			n++
		}
	}
	return n
}

// TestHeartOfWardingCountsRacingEntrantsOnce (#5095): 64 entries raised
// together each spend a Portal Stone and are all counted, and only the
// first starts the wait: the wait mark is set once, the count is exact.
func TestHeartOfWardingCountsRacingEntrantsOnce(t *testing.T) {
	const entrants = 64
	w := bootHeart(t, nil, entrants)
	pages := raceEvents(t, w.srv, w.player.ObjectID(), "HeartOfWarding", heartNPC(t, w), "enter", entrants)
	if got := count(pages, ""); got != entrants {
		t.Fatalf("%d silent entries, want %d", got, entrants)
	}
	if waiting, n := heartCounts(t, w); waiting != 1 || n != entrants {
		t.Fatalf("the Heart's wait mark and entrants = %d, %d, want 1, %d", waiting, n, entrants)
	}
	if got := stonesHeld(t, w); got != 0 {
		t.Fatalf("Portal Stones left = %d, want 0", got)
	}
}

// TestHeartOfVolcanoRacingEntrantsStopAtTheCap (#5095): with 150 entrants
// counted, 128 entries raised together admit exactly 50; the rest are told
// the Heart is full, and the count and its saved db value stop at 200.
func TestHeartOfVolcanoRacingEntrantsStopAtTheCap(t *testing.T) {
	const tries, room = 128, 50
	w := bootVolcano(t, map[string]*spawn.State{volcanoRow: volcanoHeartRow(200 - room)})
	heart := script.NPCOf(soleBaiumNPC(t, w, volcanoID))
	pages := raceEvents(t, w.srv, w.player.ObjectID(), "HeartOfVolcano", heart, "enter", tries)
	if in, full := count(pages, ""), count(pages, "heart_of_volcano004.htm"); in != room || full != tries-room {
		t.Fatalf("%d entries admitted and %d full, want %d and %d", in, full, room, tries-room)
	}
	if got := volcanoNow(t, w); got.count != 200 || got.value != 200 {
		t.Fatalf("the Heart = %+v, want count and value 200", got)
	}
	if got, want := volcanoSaved(t, w), map[string]int{volcanoRow: 200, valakasRow: 1}; !maps.Equal(got, want) {
		t.Fatalf("saved db values = %v, want %v", got, want)
	}
}
