package ai

import (
	"sync"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// raceInvoke runs fn on n goroutines at once, each as one invocation of
// the script name off the character's queue, the way hooks raised on
// several queues (attackers', killers') run together.
func raceInvoke(t *testing.T, srv *gameservertest.Server, objID int32, name string, n int, fn func(sc *script.Script, p *script.Player)) {
	t.Helper()
	invoke := srv.ScriptOffQueue(t, objID, name)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			if !invoke(fn) {
				t.Errorf("invocation %d panicked", i)
			}
		})
	}
	close(start)
	wg.Wait()
	srv.Settle(t)
}

// TestElcrokiRacingPartyDeathsKeepTheBudget (#5095): 32 party deaths
// raised together on Elcroki in combat, every draw 0 (two silhouettes a
// call), never place past its budget: each call places only once fewer
// than five were placed, so int slot 4 stops at six, and every silhouette
// counted is a live private.
func TestElcrokiRacingPartyDeathsKeepTheBudget(t *testing.T) {
	t.Parallel()
	w := bootIndividual6(t, raidBoot{}, elcrokiTemplate(nil), warriorTemplate(silhouetteOneID, nil))
	h := w.spawn(t, elcrokiID, 150, 0)
	dead := script.NPCOf(w.spawn(t, silhouetteOneID, 300, 0))
	w.onQueue(t, h, func() { h.SetInCombat(true) })
	elcroki := script.NPCOf(h)
	raceInvoke(t, w.srv, w.player.ObjectID(), "Elcroki", 32, func(sc *script.Script, _ *script.Player) {
		sc.Hooks.OnPartyDied(sc, script.PartyDied{Caller: dead, Called: elcroki})
	})
	placed := h.Scratch().Int(npc.IntAI4)
	if placed < 2 || placed > 6 {
		t.Fatalf("silhouettes placed (int slot 4) = %d, want 2 to 6", placed)
	}
	livePrivates(t, h, int(placed))
}
