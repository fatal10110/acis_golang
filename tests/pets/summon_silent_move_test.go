package pets

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

const danceOfShadowsSkill = 366

// danceOfShadows is skill 366 as shipped, but for its dual-sword and MP
// needs, which say nothing about who notices the dancers.
func danceOfShadows() modelskill.Definition {
	return modelskill.Definition{
		ID: danceOfShadowsSkill, Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetParty,
		SkillType: "BUFF", Radius: 1000, HitTime: 2500, StaticHitTime: true, StaticReuse: true,
		Effects: []modelskill.EffectTemplate{{
			Name: "SilentMove", Time: 120, StackType: "dance_of_shadow", StackOrder: 1,
			Funcs: []modelskill.FuncTemplate{{Op: modelskill.FuncMul, Stat: "runSpd", Value: 0.5}},
		}},
	}
}

// TestDanceOfShadowsHidesTheSummon has the owner dance Dance of Shadows
// with its wolf beside it, which covers both (Playable.isSilentMoving). An
// aggressive monster then notices neither: its sight scan tells nothing and
// the wolf is no automatic target. A monster that sees through silent
// movement notices both. Once the effect ends on the wolf alone, the first
// monster notices the wolf and still not the owner.
func TestDanceOfShadowsHidesTheSummon(t *testing.T) {
	t.Parallel()
	calls := &seeCalls{names: map[int32]string{}}
	h := bootOwnerWithCollarKnowing(t, danceOfShadowsSkill, []gameservertest.Option{
		gameservertest.WithSkills(petSkillTable(t, danceOfShadows())),
		gameservertest.WithAITask(),
		gameservertest.WithNPCScripts(map[int32]script.NPCKind{seeWatcherID: script.KindHostile},
			[]script.Listing{{Path: "ai.SeeWatcher"}},
			script.Catalog{"ai.SeeWatcher": func() script.Script {
				return script.Script{Behavior: true, NPCs: []int32{seeWatcherID}, Hooks: script.Hooks{OnSeeCreature: calls.see}}
			}}),
	})
	wolf, _ := h.spawnWolf(t)
	drainUntilQuiet(t, h.client)

	h.client.Send(encodeRequestMagicSkillUse(danceOfShadowsSkill))
	h.srv.Advance(t, 100*time.Millisecond)
	h.srv.AdvanceUntil(t, "the dance covering the wolf", func() bool {
		return wolf.EffectList().IsAffected(effect.FlagSilentMove)
	})
	drainUntilQuiet(t, h.client)

	x, y, z := h.srv.PlayerPosition(t, h.ownerID)
	watcher := func(name string, dx int, seesThrough bool) *npc.Hostile {
		t.Helper()
		tmpl := gameservertest.MovingHostileTemplate("Monster")
		tmpl.ID, tmpl.TemplateID = int(seeWatcherID), int(seeWatcherID)
		tmpl.AggroRange, tmpl.CanSeeThrough = 500, seesThrough
		at := location.Location{X: x + dx, Y: y, Z: z}
		m := h.srv.SpawnMovingHostileNPCTemplate(t, tmpl, at, at)
		calls.names[m.ObjectID()] = name
		h.srv.AI.Add(m)
		return m
	}
	blind, sharp := watcher("blind", 100, false), watcher("sharp", -100, true)
	owner := onlinePlayer(t, h.srv, h.ownerID)
	tick := func() {
		t.Helper()
		if err := h.srv.AI.Tick(); err != nil {
			t.Fatalf("AI.Tick() error: %v", err)
		}
		h.srv.Settle(t)
	}

	tick()
	calls.want(t, "under the dance", "sharp owner", "sharp summon")
	if blind.AutoAttackTargetValid(wolf, 500, false) {
		t.Fatal("the wolf under the dance is an automatic target, want it unnoticed")
	}
	if !sharp.AutoAttackTargetValid(wolf, 500, false) {
		t.Fatal("the wolf under the dance is no automatic target of a monster that sees through it")
	}

	runOn(t, wolf.Queue(), func() { wolf.EffectList().StopByType(effect.TypeSilentMove) })
	tick()
	calls.want(t, "with the dance over on the wolf", "blind summon")
	if !blind.AutoAttackTargetValid(wolf, 500, false) {
		t.Fatal("the wolf without the dance is no automatic target")
	}
	if blind.AutoAttackTargetValid(owner, 500, false) {
		t.Fatal("the owner under the dance is an automatic target, want it unnoticed")
	}
}

// bootOwnerWithCollarKnowing is bootOwnerWithCollarOpts for an owner who
// knows skill at level 1.
func bootOwnerWithCollarKnowing(t *testing.T, skill int, extra []gameservertest.Option) *petWorld {
	t.Helper()
	srv := bootPets(t, extra...)
	ownerID := srv.SoleObjectID(t)
	collarID := srv.GiveItem(t, ownerID, wolfCollarID, 1)
	if err := srv.KnownSkills.SetKnownSkill(context.Background(), ownerID, 0, skill, 1); err != nil {
		t.Fatalf("seed known skill %d: %v", skill, err)
	}
	startInWorld(t, srv.Client)
	return &petWorld{srv: srv, client: srv.Client, ownerID: ownerID, collarID: collarID, seeded: map[int32][]int32{}}
}
