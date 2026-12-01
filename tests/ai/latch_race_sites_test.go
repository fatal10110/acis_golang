package ai

import (
	"fmt"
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

// TestAttackedSpawnLatchesHoldUnderRacingHits (#5095): 128 hits raised
// together on a Saint Ninja main form call one other self, and on a
// summoning party leader under half its HP call one silhouette, its
// summon count at one, as one hit does.
func TestAttackedSpawnLatchesHoldUnderRacingHits(t *testing.T) {
	t.Parallel()
	const hits = 128
	t.Run("Saint Ninja", func(t *testing.T) {
		t.Parallel()
		tmpl := ind2dNinjaTemplate(ind2dNinjaID, true)
		tmpl.CanMove = false
		self := ind2dNinjaTemplate(ind2dNinjaFormID, false)
		self.Clans = nil
		w := bootIndividual2d(t, raidBoot{}, tmpl, self)
		ninja := script.NPCOf(w.spawn(t, ind2dNinjaID, 400, 0))
		raceInvoke(t, w.srv, w.player.ObjectID(), "SaintNinja", hits, func(sc *script.Script, p *script.Player) {
			sc.Hooks.OnAttacked(sc, script.Attacked{NPC: ninja, Attacker: p, Damage: 1})
		})
		if got := len(w.liveNPCs(ind2dNinjaFormID)); got != 1 {
			t.Fatalf("other selves after %d racing hits = %d, want 1", hits, got)
		}
	})
	t.Run("summoning leader", func(t *testing.T) {
		t.Parallel()
		leader := leaderTemplate(ind3bSummonID, npc.AIParams{"silhouette": fmt.Sprint(ind3bSilhouetteID)}, 2)
		w := bootIndividual3b(t, raidBoot{}, leader, warriorTemplate(partyPrivateID, nil), warriorTemplate(ind3bSilhouetteID, nil))
		h := w.spawn(t, ind3bSummonID, 300, 0)
		w.setHPShare(t, h, 0.4)
		n := script.NPCOf(h)
		raceInvoke(t, w.srv, w.player.ObjectID(), "PartyLeaderPhysicalSpecialSummon", hits, func(sc *script.Script, p *script.Player) {
			sc.Hooks.OnAttacked(sc, script.Attacked{NPC: n, Attacker: p, Damage: 1})
		})
		if got, count := len(w.liveNPCs(ind3bSilhouetteID)), n.Int(script.SlotIntAI0); got != 1 || count != 1 {
			t.Fatalf("silhouettes after %d racing hits = %d, summon count %d; want 1 and 1", hits, got, count)
		}
	})
}
