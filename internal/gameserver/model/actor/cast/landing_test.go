package cast

import (
	"slices"
	"testing"
	"time"

	modelactor "github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// launchingCaster records the target ids of each launch it broadcasts.
type launchingCaster struct {
	*fakeCastCreature
	launches [][]int32
}

func (c *launchingCaster) BroadcastSkillLaunched(_, _ int32, targetIDs []int32) {
	c.launches = append(c.launches, targetIDs)
}

// TestScheduleLandingByCasterKind pins what the kinds share and where they
// differ on purpose: a FUSION skill lands only for a player
// (CreatureCast.doFusionCast is an empty stub), and only another caster's
// CastFinished names its launch's first target. A target type with no
// handler stops no cast: CreatureCast.onMagicLaunch broadcasts whatever
// L2Skill.getTargetList returned, empty here, and the cast runs to its end.
func TestScheduleLandingByCasterKind(t *testing.T) {
	for _, tc := range []struct {
		name      string
		kind      modelactor.Kind
		target    modelskill.Target
		skillType modelskill.SkillType
		launched  []int32
		landed    bool
		first     bool
	}{
		{name: "player", kind: modelactor.KindPlayer, target: modelskill.TargetOne, skillType: "DUMMYCAST", launched: []int32{2}, landed: true},
		{name: "npc", kind: modelactor.KindNPC, target: modelskill.TargetOne, skillType: "DUMMYCAST", launched: []int32{2}, landed: true, first: true},
		{name: "player fusion", kind: modelactor.KindPlayer, target: modelskill.TargetOne, skillType: "FUSION", launched: []int32{2}, landed: true},
		{name: "npc fusion", kind: modelactor.KindNPC, target: modelskill.TargetOne, skillType: "FUSION", launched: []int32{2}, first: true},
		{name: "player without a target handler", kind: modelactor.KindPlayer, target: modelskill.TargetNone, skillType: "DUMMYCAST", launched: []int32{}},
		{name: "npc without a target handler", kind: modelactor.KindNPC, target: modelskill.TargetNone, skillType: "DUMMYCAST", launched: []int32{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := newCastClock()
			rec := &event.Recorder{}
			actor := scalingActor()
			actor.kind = tc.kind
			ctrl := NewController(actor, rec, clock.q)
			def := scalingDef
			def.Target, def.SkillType = tc.target, tc.skillType
			target := &fakeCastCreature{id: 2, kind: modelactor.KindNPC}
			caster := &launchingCaster{fakeCastCreature: &fakeCastCreature{id: 1, kind: tc.kind}}
			handler := &recordingSkillHandler{}

			plan, err := ctrl.Start(ctrl.Now(), target, &def)
			if err != nil {
				t.Fatal(err)
			}
			landed := 0
			ctrl.ScheduleLanding(plan, Landing{
				Caster: caster, Target: target, Skill: &def, Item: "seed",
				Effects: newEffectHandlers(effectsKnown{}, tc.skillType, handler),
				Refused: func(reason LaunchAbortReason) { t.Errorf("launch refused: %d", reason) },
				Landed:  func(EffectResult) { landed++ },
				Failed:  func(err error) { t.Errorf("hit failed: %v", err) },
			})
			clock.advance(10 * time.Second)

			if len(caster.launches) != 1 || !slices.Equal(caster.launches[0], tc.launched) {
				t.Fatalf("launches = %v, want one at %v", caster.launches, tc.launched)
			}
			want := 0
			if tc.landed {
				want = 1
			}
			if len(handler.calls) != want || landed != want {
				t.Fatalf("handler ran %d times, Landed %d, want %d", len(handler.calls), landed, want)
			}
			if tc.landed && handler.calls[0].Item != "seed" {
				t.Fatalf("handler item = %v, want the landing's", handler.calls[0].Item)
			}
			finished := event.Of[event.CastFinished](rec)
			if len(finished) != 1 || finished[0].Interrupted {
				t.Fatalf("CastFinished = %+v, want one natural end", finished)
			}
			var first attackable.Combatant
			if tc.first {
				first = target
			}
			if finished[0].LaunchTarget != first {
				t.Fatalf("CastFinished launch target = %v, want %v", finished[0].LaunchTarget, first)
			}
		})
	}
}
