package ai

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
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

// TestRoyalRushKeyBoxRacingTalksGiveOneKey (#5095): 32 first talks raised
// together on one key box give the talker one Sepulcher Key.
func TestRoyalRushKeyBoxRacingTalksGiveOneKey(t *testing.T) {
	t.Parallel()
	w := bootRoyalRushRooms(t, ind8Folk(rrKeyBoxID, nil))
	w.toMinute(t, 10, 0)
	obj, _ := w.place(t, rrKeyBoxID, 100, 0)
	box := script.NPCOf(obj)
	raceInvoke(t, w.srv, w.player.ObjectID(), "RoyalRushKeyBox", 32, func(sc *script.Script, p *script.Player) {
		sc.Hooks.OnFirstTalk(sc, script.FirstTalk{NPC: box, Player: p})
	})
	if got := w.srv.PlayerItemCount(t, w.player.ObjectID(), rrSepulcherKey); got != 1 {
		t.Fatalf("keys after 32 racing talks = %d, want 1", got)
	}
}

// TestStatueOfShilenRacingLeadersAdmitOneParty (#5095): 128 entries raised
// together by a party leader holding one Gazkh admit the party once, its
// Gazkh taken and the nest's makers told once; every other entry finds the
// statue busy (statue_of_shilen006.htm) or, run after the winner paid and
// teleported the party, the Gazkh gone (statue_of_shilen003.htm) or a member
// out of range (party_range.htm).
func TestStatueOfShilenRacingLeadersAdmitOneParty(t *testing.T) {
	const tries = 128
	nest := sailrenNest(t)
	zones := zone.NewIndex()
	zones.Add(nest)
	w := bootSailren(t, sailrenAtStatue, 1, gameservertest.WithZones(zones))
	w.joinMate(t, location.Location{X: w.at.X - 900, Y: w.at.Y, Z: w.at.Z})
	w.makerEvent(t, "rune16_npc2017_01m1", "11041")
	w.log.take()
	statue := script.NPCOf(soleBaiumNPC(t, w.baiumWorld, sailrenStatueID))
	pages := raceEvents(t, w.srv, w.player.ObjectID(), "StatueOfShilen", statue, "enter", tries)
	in, busy, paid := count(pages, ""), count(pages, "statue_of_shilen006.htm"), count(pages, "statue_of_shilen003.htm")
	moved := count(pages, "party_range.htm")
	if in != 1 || busy+paid+moved != tries-1 {
		t.Fatalf("%d entries admitted, %d found the statue busy, %d the Gazkh gone and %d the party moved, want 1 and %d in all (pages %v)", in, busy, paid, moved, tries-1, pages)
	}
	told := 0
	for _, line := range w.log.take() {
		if line == "maker rune20_mb2017_01m1 11053" {
			told++
		}
	}
	if told != 1 {
		t.Fatalf("Sailren's maker told 11053 %d times, want once", told)
	}
	if got := w.srv.PlayerItemCount(t, w.player.ObjectID(), sailrenGazkh); got != 0 {
		t.Fatalf("Gazkh left = %d, want 0", got)
	}
}

// TestFreyaDeaconRacingLeadersPayOnce (#5095): 32 entries raised together
// by a party leader take the party's Silver Hemocytes and give the entry
// reward once; every other entry finds the deacon busy (_01) or, run after
// the winner paid, a member short of Hemocytes (the _03 page shown, no page
// answered).
func TestFreyaDeaconRacingLeadersPayOnce(t *testing.T) {
	const tries = 32
	w := bootSirra(t, 10)
	mate := w.join(t, "mate", "Mate", 10)
	deacon := script.NPCOf(soleBaiumNPC(t, w.baiumWorld, sirraDeaconID))
	pages := raceEvents(t, w.srv, w.player.ObjectID(), "FreyaDeacon", deacon, "enter", tries)
	in, busy, paid := count(pages, "freya_deacon_q0656_05.htm"), count(pages, "freya_deacon_q0656_01.htm"), count(pages, "")
	if in != 1 || busy+paid != tries-1 {
		t.Fatalf("%d entries admitted, %d found the deacon busy and %d a member short, want 1 and %d in all (pages %v)", in, busy, paid, tries-1, pages)
	}
	if got := w.srv.PlayerItemCount(t, w.player.ObjectID(), sirraReward); got != 3 {
		t.Fatalf("the leader holds %d of item 8379, want 3", got)
	}
	for _, id := range []int32{w.player.ObjectID(), mate.id} {
		if got := w.srv.PlayerItemCount(t, id, sirraHemocyte); got != 0 {
			t.Fatalf("player %d holds %d Silver Hemocytes, want 0", id, got)
		}
	}
}

// TestBenomRacingSightingsMarkOnce (#5095): 32 sightings of one player
// raised together on Benom moved by a siege, every draw 0, mark the player
// once: its mark count is one. The draw each sighting takes before it marks
// holds every sighting until all have drawn, so all of them look at the
// marks at once.
func TestBenomRacingSightingsMarkOnce(t *testing.T) {
	t.Parallel()
	const tries = 32
	var armed atomic.Bool
	var drawn atomic.Int32
	all := make(chan struct{})
	w := bootBenom(t, gameservertest.WithScriptRand(func(int) int {
		if armed.Load() && drawn.Add(1) == tries {
			close(all)
		}
		if armed.Load() {
			<-all
		}
		return 0
	}))
	h := w.spawn(t, benomID, 400, 0)
	n := script.NPCOf(h)
	w.onQueue(t, h, func() { n.SetInt(script.SlotIntAI0, 1) })
	armed.Store(true)
	raceInvoke(t, w.srv, w.player.ObjectID(), "Benom", tries, func(sc *script.Script, p *script.Player) {
		sc.Hooks.OnSeeCreature(sc, script.SeeCreature{NPC: n, Creature: p})
	})
	armed.Store(false)
	if got := ind1Slot(h, npc.IntQuest0); got != 1 {
		t.Fatalf("Benom's mark count after %d racing sightings = %d, want 1", tries, got)
	}
}
