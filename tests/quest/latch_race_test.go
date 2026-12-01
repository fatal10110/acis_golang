package quest

import (
	"sync"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// raceHook runs hook on n goroutines at once, each as one invocation of the
// script name off the character's queue, the way hooks raised on several
// players' queues run together, and returns the pages the hooks answered.
func raceHook(t *testing.T, srv *gameservertest.Server, objID int32, name string, n int, hook func(sc *script.Script, p *script.Player) string) []string {
	t.Helper()
	invoke := srv.ScriptOffQueue(t, objID, name)
	pages := make([]string, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			if !invoke(func(sc *script.Script, p *script.Player) { pages[i] = hook(sc, p) }) {
				t.Errorf("hook %d panicked", i)
			}
		})
	}
	close(start)
	wg.Wait()
	srv.Settle(t)
	return pages
}

// pageCount returns how many of pages are page.
func pageCount(pages []string, page string) int {
	n := 0
	for _, p := range pages {
		if p == page {
			n++
		}
	}
	return n
}

// TestPrimevalSummonerRacingPayersPayOnce (#5095): 32 summon requests
// raised together, each able to pay, take one fee and start one summon;
// every other request finds Vervato busy (vervato005.htm) and pays nothing.
func TestPrimevalSummonerRacingPayersPayOnce(t *testing.T) {
	t.Parallel()
	const tries = 32
	v := bootVervatoWorld(t, tries*vervatoFee)
	v.joinParty(t)
	v.srv.MarkPlayerDead(t, v.fallen)
	vervato := script.NPCOf(v.vervato)
	pages := raceHook(t, v.srv, v.player, "PrimevalSummoner", tries, func(sc *script.Script, p *script.Player) string {
		return sc.Hooks.OnTalk(sc, script.Talk{NPC: vervato, Player: p})
	})
	if paid, busy := pageCount(pages, ""), pageCount(pages, "vervato005.htm"); paid != 1 || busy != tries-1 {
		t.Fatalf("%d requests paid and %d found Vervato busy, want 1 and %d", paid, busy, tries-1)
	}
	if got := v.srv.PlayerItemCount(t, v.player, item.AdenaID); got != (tries-1)*vervatoFee {
		t.Fatalf("adena left = %d, want %d after one fee", got, (tries-1)*vervatoFee)
	}
}

// TestQ022RacingWakesCallOneSoul (#5095): 32 wakes of the well raised
// together call one soul of the well, which the quest's cell keeps.
func TestQ022RacingWakesCallOneSoul(t *testing.T) {
	t.Parallel()
	const tries = 32
	w := q022World(t, q022SoulAt, 10, map[string][]string{"31527-02.htm": nil}, q022GreenJewel)
	well := script.NPCOf(w.spawnFolk(t, "well", q022Well, 40, 0, 0))
	raceHook(t, w.srv, w.player, q022Name, tries, func(sc *script.Script, p *script.Player) string {
		return sc.Hooks.OnEvent(sc, script.Event{Name: "31527-02.htm", NPC: well, Player: p})
	})
	if got := len(npcsOf(w.srv, q022Soul)); got != 1 {
		t.Fatalf("%d souls of the well in the world, want 1", got)
	}
}
