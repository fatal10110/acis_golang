package cast

import (
	"errors"
	"slices"
	"testing"
	"time"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	modelactor "github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
)

// ---- from ai_test.go ----
func TestAIControllerDisabledReflectsCastingNow(t *testing.T) {
	actor := &testActor{mp: 100, hp: 100}
	ctrl := NewController(actor, nil, nil)
	ai := NewAIController(ctrl, nil, definitions(), EffectHandlers{})

	if ai.Disabled() {
		t.Fatal("Disabled() = true before any cast started")
	}

	def := modelskill.Definition{ID: 1, Level: 1, StaticHitTime: true, HitTime: 1000, StaticReuse: true}
	if _, err := ctrl.Start(time.Unix(1000, 0), testTarget{}, &def); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	if !ai.Disabled() {
		t.Fatal("Disabled() = false while mid-cast, want true")
	}
}

func TestAIControllerDisabledReflectsAllSkillsDisabled(t *testing.T) {
	actor := &testActor{mp: 100, hp: 100}
	ai := NewAIController(NewController(actor, nil, nil), nil, definitions(), EffectHandlers{})

	if ai.Disabled() {
		t.Fatal("Disabled() = true before the lock is set")
	}

	actor.allDisabled = true
	if !ai.Disabled() {
		t.Fatal("Disabled() = false with AllSkillsDisabled true, want true")
	}

	actor.allDisabled = false
	if ai.Disabled() {
		t.Fatal("Disabled() = true after the lock clears")
	}
}

func TestAIControllerRangeAndStopsMovementReadDefinition(t *testing.T) {
	ref := modelskill.Ref{ID: 5, Level: 1}
	ai := NewAIController(NewController(&testActor{}, nil, nil), nil,
		definitions(modelskill.Definition{ID: 5, Level: 1, CastRange: 600, HitTime: 1200}), EffectHandlers{})

	if got := ai.Range(ref); got != 600 {
		t.Fatalf("Range() = %d, want 600", got)
	}
	if !ai.StopsMovement(ref) {
		t.Fatal("StopsMovement() = false for a 1200ms hit time, want true")
	}

	shortRef := modelskill.Ref{ID: 6, Level: 1}
	ai.definitions = definitions(modelskill.Definition{ID: 6, Level: 1, HitTime: 40})
	if ai.StopsMovement(shortRef) {
		t.Fatal("StopsMovement() = true for a 40ms hit time, want false")
	}

	if got := ai.Range(modelskill.Ref{ID: 999}); got != 0 {
		t.Fatalf("Range() for an unknown ref = %d, want 0", got)
	}
}

func TestAIControllerCanAttemptReflectsCooldown(t *testing.T) {
	ref := modelskill.Ref{ID: 5, Level: 1}
	def := modelskill.Definition{ID: 5, Level: 1}
	actor := &testActor{mp: 100, hp: 100}
	ctrl := NewController(actor, nil, nil)
	ai := NewAIController(ctrl, nil, definitions(def), EffectHandlers{})
	target := &fakeCastCreature{id: 2}

	if !ai.CanAttempt(target, ref) {
		t.Fatal("CanAttempt() = false with no cooldown installed")
	}

	actor.disabledKeys = map[int32]bool{ReuseKey(&def): true}
	if ai.CanAttempt(target, ref) {
		t.Fatal("CanAttempt() = true while the reuse key is disabled")
	}
}

func TestAIControllerCanCastReflectsControllerGates(t *testing.T) {
	ref := modelskill.Ref{ID: 5, Level: 1}
	def := modelskill.Definition{ID: 5, Level: 1, MPConsume: 10}
	actor := &testActor{mp: 5, hp: 100}
	ctrl := NewController(actor, nil, nil)
	ai := NewAIController(ctrl, nil, definitions(def), EffectHandlers{})
	target := &fakeCastCreature{id: 2}

	if ai.CanCast(target, ref) {
		t.Fatal("CanCast() = true without enough MP")
	}

	actor.mp = 10
	if !ai.CanCast(target, ref) {
		t.Fatal("CanCast() = false with enough MP and no other blockers")
	}
}

func TestAIControllerMeetsHPMPDisabledIgnoresReuse(t *testing.T) {
	ref := modelskill.Ref{ID: 5, Level: 1}
	def := modelskill.Definition{ID: 5, Level: 1, MPConsume: 10}
	actor := &testActor{mp: 10, hp: 100, disabledKeys: map[int32]bool{ReuseKey(&def): true}}
	ctrl := NewController(actor, nil, nil)
	ai := NewAIController(ctrl, nil, definitions(def), EffectHandlers{})
	target := &fakeCastCreature{id: 2}

	if !ai.MeetsHPMPDisabled(target, ref) {
		t.Fatal("MeetsHPMPDisabled() = false on reuse cooldown, want HP/MP/mute only")
	}
	if ai.CanCast(target, ref) {
		t.Fatal("CanCast() = true on reuse cooldown")
	}

	actor.mp = 5
	if ai.MeetsHPMPDisabled(target, ref) {
		t.Fatal("MeetsHPMPDisabled() = true without enough MP")
	}

	actor.mp = 10
	actor.magicMuted = true
	def.Magic = true
	ai.definitions = definitions(def)
	if ai.MeetsHPMPDisabled(target, ref) {
		t.Fatal("MeetsHPMPDisabled() = true while magic muted")
	}
}

// TestAIControllerCastStartsSchedulesAndAppliesEffectsOnHit exercises
// AIController.Cast end to end: it must start and schedule the cast on
// Controller, then — only once the scheduled Hit phase runs — resolve and
// apply the skill's effects through the exact same ApplyEffects/
// EffectHandlers plumbing the live player cast pipeline drives.
func TestAIControllerCastStartsSchedulesAndAppliesEffectsOnHit(t *testing.T) {
	clock := newCastClock()
	actor := scalingActor()
	ctrl := NewController(actor, nil, clock.q)

	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetOne
	def.SkillType = "DUMMYCAST"

	rec := &recordingSkillHandler{}
	caster := &fakeCastCreature{id: 1, kind: modelactor.KindNPC}
	target := &fakeCastCreature{id: 2, kind: modelactor.KindNPC}

	ai := NewAIController(ctrl, caster, definitions(def), newEffectHandlers(effectsKnown{}, "DUMMYCAST", rec))

	ai.Cast(target, ref)

	if !ctrl.CastingNow() {
		t.Fatal("CastingNow() = false right after Cast(), want mid-cast")
	}
	if len(rec.calls) != 0 {
		t.Fatal("skill handler ran before the Hit phase")
	}

	// scalingActor/scalingDef (schedule_test.go) is the same
	// oracle-verified fixture as TestStartScalesTimingAndInstallsReuse:
	// LaunchDelay 125ms, HitDelay 400ms.
	clock.advance(125 * time.Millisecond)
	clock.advance(400 * time.Millisecond)

	if len(rec.calls) != 1 {
		t.Fatalf("handler calls after Hit phase = %d, want 1", len(rec.calls))
	}
	if len(rec.calls[0].Targets) != 1 || rec.calls[0].Targets[0] != any(target) {
		t.Fatalf("handler call targets = %v, want [target]", rec.calls[0].Targets)
	}
}

// TestAIControllerCastBroadcastsSkillUseAtStartAndLaunchedOnLaunch verifies
// the observer packet sequence CreatureCast.java wires: MagicSkillUse
// broadcasts the instant the cast starts, with the computed
// hitTime/reuseDelay (CreatureCast.java:148, inside doCast, before the
// launch timer at :165 is even scheduled), and MagicSkillLaunched
// broadcasts at the Launch phase — hitTime-400ms — not at Hit
// (CreatureCast.java:165,234). PlayerCast.doCast chains into this same
// CreatureCast path via super.doCast, so the live-player packet order in
// network/magic_skill.go (MagicSkillUse at cast start, MagicSkillLaunched
// in the Launch hook) is the same sequence this asserts for AI casters.
func TestAIControllerCastBroadcastsSkillUseAtStartAndLaunchedOnLaunch(t *testing.T) {
	clock := newCastClock()
	actor := scalingActor()
	ctrl := NewController(actor, nil, clock.q)

	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetOne
	def.SkillType = "DUMMYCAST"

	rec := &recordingSkillHandler{}
	target := &fakeCastCreature{id: 2, x: 10, y: 20, z: 30, kind: modelactor.KindNPC}
	caster, events := newAICaster(t, 1, target)

	ai := NewAIController(ctrl, caster, definitions(def), newEffectHandlers(effectsKnown{}, "DUMMYCAST", rec))

	ai.Cast(target, ref)

	uses := event.Of[event.MagicSkillUse](events)
	if len(uses) != 1 {
		t.Fatalf("MagicSkillUse events at cast start = %d, want 1", len(uses))
	}
	// HitTime is the fixture's oracle-verified 525ms scaled hit time; the
	// reuse delay is the plan's own and not under test here.
	got := uses[0]
	got.ReuseDelay = 0
	want := event.MagicSkillUse{
		CasterID: 1, TargetID: 2, TargetAt: location.Location{X: 10, Y: 20, Z: 30},
		SkillID: int32(def.ID), Level: int32(def.Level), HitTime: 525,
	}
	if got != want {
		t.Fatalf("MagicSkillUse = %+v, want %+v", got, want)
	}
	if got := event.Count[event.SkillLaunched](events); got != 0 {
		t.Fatalf("SkillLaunched events before the Launch phase = %d, want 0", got)
	}

	clock.advance(125 * time.Millisecond) // Launch

	if got := event.Count[event.MagicSkillUse](events); got != 1 {
		t.Fatalf("MagicSkillUse events after Launch = %d, want still 1 (no re-broadcast)", got)
	}
	launched := event.Of[event.SkillLaunched](events)
	if len(launched) != 1 {
		t.Fatalf("SkillLaunched events after Launch = %d, want 1", len(launched))
	}
	if launched[0].SkillID != int32(def.ID) || launched[0].Level != int32(def.Level) {
		t.Fatalf("SkillLaunched skill = (%d,%d), want (%d,%d)", launched[0].SkillID, launched[0].Level, def.ID, def.Level)
	}
	if ids := launched[0].TargetIDs; len(ids) != 1 || ids[0] != 2 {
		t.Fatalf("SkillLaunched TargetIDs = %v, want [2]", ids)
	}

	clock.advance(400 * time.Millisecond) // Hit

	if got := event.Count[event.SkillLaunched](events); got != 1 {
		t.Fatalf("SkillLaunched events after Hit = %d, want still 1 (no re-broadcast)", got)
	}
}

// TestAIControllerCastBroadcastsSkillLaunchedWithFullTargetList verifies
// MagicSkillLaunched carries every affected target from the launch-resolved
// target list, not just the AI's preselected target — matching
// CreatureCast.java:232-234's `_targets = _skill.getTargetList(_actor,
// _target)` recompute and `broadcastPacket(new MagicSkillLaunched(_actor,
// _skill, _targets))` broadcast of the full array.
func TestAIControllerCastBroadcastsSkillLaunchedWithFullTargetList(t *testing.T) {
	clock := newCastClock()
	actor := scalingActor()
	ctrl := NewController(actor, nil, clock.q)

	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetArea
	def.Offensive = true
	def.Radius = 900
	def.SkillType = "DUMMYCAST"

	rec := &recordingSkillHandler{}
	selected := &fakeCastCreature{id: 2, x: 10, kind: modelactor.KindPlayer}
	bystander := &fakeCastCreature{id: 3, x: 20, kind: modelactor.KindPlayer}
	caster, events := newAICaster(t, 1, selected, bystander)

	ai := NewAIController(ctrl, caster, definitions(def), newEffectHandlers(effectsKnown{caster, selected, bystander}, "DUMMYCAST", rec))

	ai.Cast(selected, ref)
	clock.advance(125 * time.Millisecond) // Launch

	launched := event.Of[event.SkillLaunched](events)
	if len(launched) != 1 {
		t.Fatalf("SkillLaunched events after Launch = %d, want 1", len(launched))
	}
	ids := launched[0].TargetIDs
	if len(ids) != 2 {
		t.Fatalf("SkillLaunched TargetIDs = %v, want 2 ids (selected + bystander)", ids)
	}
	seen := map[int32]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	if !seen[2] || !seen[3] {
		t.Fatalf("SkillLaunched TargetIDs = %v, want to contain 2 and 3", ids)
	}
}

// mutableKnown is effectsKnown with a swappable roster, so a test can prove
// a value resolved once at Launch survives unchanged through Hit even if
// the underlying known-creature set has since moved on.
type mutableKnown struct {
	creatures []skilltarget.Actor
}

func (k *mutableKnown) ForEachKnownCreatureInRadius(anchor skilltarget.Actor, _ int, fn func(skilltarget.Actor)) {
	for _, c := range k.creatures {
		if c.ObjectID() == anchor.ObjectID() {
			continue
		}
		fn(c)
	}
}

// TestAIControllerCastReusesLaunchResolvedTargetsAtHit verifies Hit applies
// effects to the exact target set Launch already resolved and broadcast,
// not a fresh resolution 400ms later — matching CreatureCast.java's
// `_targets` field, assigned once in onMagicLaunch (:232) and read again
// unchanged by onMagicHitTimer's callSkill (:291, NpcCast.java:52). A
// bystander that leaves the known set between Launch and Hit must still be
// affected, because the set was already frozen at Launch.
func TestAIControllerCastReusesLaunchResolvedTargetsAtHit(t *testing.T) {
	clock := newCastClock()
	actor := scalingActor()
	ctrl := NewController(actor, nil, clock.q)

	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetArea
	def.Offensive = true
	def.Radius = 900
	def.SkillType = "DUMMYCAST"

	rec := &recordingSkillHandler{skillTypes: []modelskill.SkillType{"DUMMYCAST"}}
	selected := &fakeCastCreature{id: 2, x: 10, kind: modelactor.KindPlayer}
	bystander := &fakeCastCreature{id: 3, x: 20, kind: modelactor.KindPlayer}
	caster, events := newAICaster(t, 1, selected, bystander)

	known := &mutableKnown{creatures: []skilltarget.Actor{caster, selected, bystander}}
	ai := NewAIController(ctrl, caster, definitions(def), EffectHandlers{Targets: skilltarget.NewRegistry(known), Skills: handlerskill.NewRegistry(rec)})

	ai.Cast(selected, ref)
	clock.advance(125 * time.Millisecond) // Launch — resolves & broadcasts [selected, bystander]

	if launched := event.Of[event.SkillLaunched](events); len(launched) != 1 || len(launched[0].TargetIDs) != 2 {
		t.Fatalf("SkillLaunched events = %+v, want 1 with 2 targets", launched)
	}

	// bystander leaves the known set entirely before Hit fires — a fresh
	// resolution at Hit would miss it.
	known.creatures = []skilltarget.Actor{caster, selected}

	clock.advance(400 * time.Millisecond) // Hit

	if len(rec.calls) != 1 {
		t.Fatalf("skill handler calls = %d, want 1", len(rec.calls))
	}
	if len(rec.calls[0].Targets) != 2 {
		t.Fatalf("effect targets = %v, want 2 (the launch-frozen set, bystander included despite leaving known)", rec.calls[0].Targets)
	}
}

// TestAIControllerCastBroadcastsEmptyTargetListWhenLaunchResolutionFails
// verifies that when launch-time target resolution fails (no registered
// target handler here), MagicSkillLaunched broadcasts the empty list
// rather than synthesizing the single preselected target — matching
// CreatureCast.java:232-234's unconditional broadcast of whatever
// getTargetList returned, empty included, with no fallback.
func TestAIControllerCastBroadcastsEmptyTargetListWhenLaunchResolutionFails(t *testing.T) {
	clock := newCastClock()
	actor := scalingActor()
	ctrl := NewController(actor, nil, clock.q)

	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetOne
	def.SkillType = "DUMMYCAST"

	target := &fakeCastCreature{id: 2, kind: modelactor.KindNPC}
	caster, events := newAICaster(t, 1, target)

	// No Targets registry: resolution always fails.
	ai := NewAIController(ctrl, caster, definitions(def), EffectHandlers{})

	ai.Cast(target, ref)
	clock.advance(125 * time.Millisecond) // Launch

	launched := event.Of[event.SkillLaunched](events)
	if len(launched) != 1 {
		t.Fatalf("SkillLaunched events = %d, want 1", len(launched))
	}
	if ids := launched[0].TargetIDs; len(ids) != 0 {
		t.Fatalf("SkillLaunched TargetIDs = %v, want empty (no synthesized fallback target)", ids)
	}
}

// TestAIControllerCastReportsAbortOnLaunchRevalidationFailure verifies an AI
// cast rejected at Launch reports CastAborted, the event the NPC's owner maps
// to MagicSkillCanceled — matching CreatureCast.stop()'s `if
// (isCastingNow()) _actor.broadcastPacket(new MagicSkillCanceled(...))`
// (CreatureCast.java:416-419), the common exit every abort path (Launch
// revalidation failure here; also insufficient MP/HP at Hit and a
// damage-break interrupt) routes through.
func TestAIControllerCastReportsAbortOnLaunchRevalidationFailure(t *testing.T) {
	clock := newCastClock()
	rec := &event.Recorder{}
	ctrl := NewController(scalingActor(), rec, clock.q)

	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetOne
	def.SkillType = "DUMMYCAST"
	def.EffectRange = 100

	target := &fakeCastCreature{id: 2, x: 200, kind: modelactor.KindNPC}
	caster, events := newAICaster(t, 1, target)
	ai := NewAIController(ctrl, caster, definitions(def), EffectHandlers{})

	ai.Cast(target, ref)
	clock.advance(125 * time.Millisecond) // Launch — RevalidateLaunch rejects (too far), aborts

	if got := event.Count[event.CastAborted](rec); got != 1 {
		t.Fatalf("CastAborted events = %d, want 1", got)
	}
	if got := event.Count[event.SkillLaunched](events); got != 0 {
		t.Fatalf("SkillLaunched events on an aborted launch = %d, want 0", got)
	}
}

// TestAIControllerCastReportsLaunchAbort verifies a launch gate that stops
// the cast is reported by name, ahead of the stop's CastAborted, and that a
// launch that only lost its target reports no failure.
func TestAIControllerCastReportsLaunchAbort(t *testing.T) {
	for _, tc := range []struct {
		name string
		lost bool
	}{{"too far", false}, {"target lost", true}} {
		t.Run(tc.name, func(t *testing.T) {
			clock := newCastClock()
			rec := &event.Recorder{}
			ctrl := NewController(scalingActor(), rec, clock.q)

			ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
			def := scalingDef
			def.Target = modelskill.TargetOne
			def.SkillType = "DUMMYCAST"
			def.EffectRange = 100

			target := &fakeCastCreature{id: 2, x: 200, kind: modelactor.KindNPC}
			seer, _ := newAICaster(t, 1, target)
			var caster AICaster = seer
			if tc.lost {
				caster = unknowingCaster{seer}
			}
			table := definitions(def)
			NewAIController(ctrl, caster, table, EffectHandlers{}).Cast(target, ref)
			clock.advance(125 * time.Millisecond)

			skill, _ := table.Definition(ref)
			got := outcomes(rec)
			started, finished := event.CastStarted{Skill: skill}, event.CastFinished{Interrupted: true, Skill: skill, Target: target}
			if tc.lost {
				if want := []event.Event{started, event.CastAborted{}, finished}; !slices.Equal(got, want) {
					t.Fatalf("events = %#v, want %#v", got, want)
				}
				return
			}
			if len(got) != 4 || got[0] != started || got[2] != (event.CastAborted{}) || got[3] != finished {
				t.Fatalf("events = %#v, want CastStarted, CastFailed, CastAborted, CastFinished", got)
			}
			failed, ok := got[1].(event.CastFailed)
			var launch *LaunchError
			if !ok || failed.Skill != skill || !errors.As(failed.Reason, &launch) || launch.Reason != LaunchAbortTooFar {
				t.Fatalf("second event = %#v, want CastFailed for LaunchAbortTooFar", got[1])
			}
		})
	}
}

// unknowingCaster no longer knows anyone, its target included.
type unknowingCaster struct{ AICaster }

func (unknowingCaster) Knows(attackable.Combatant) bool { return false }

// outcomes returns rec's events without CastStopAck, which every stop
// answers with.
func outcomes(rec *event.Recorder) []event.Event {
	return slices.DeleteFunc(rec.Events(), func(e event.Event) bool {
		_, ack := e.(event.CastStopAck)
		return ack
	})
}

// TestAIControllerReportsRefusedPlayableCast verifies each refusal of a
// playable's cast request is reported by the error naming its gate.
func TestAIControllerReportsRefusedPlayableCast(t *testing.T) {
	ref := modelskill.Ref{ID: 5, Level: 1}
	def := modelskill.Definition{ID: 5, Level: 1, MPConsume: 10, Target: modelskill.TargetCorpseMob}
	rec := &event.Recorder{}
	actor := &testActor{mp: 5, hp: 100, disabledKeys: map[int32]bool{ReuseKey(&def): true}}
	caster := &fakeCastCreature{id: 1, kind: modelactor.KindSummon}
	target := &fakeCastCreature{id: 2, kind: modelactor.KindNPC}
	ai := NewAIController(NewController(actor, rec, nil), caster, definitions(def), EffectHandlers{})

	if ai.AttemptCast(target, ref) {
		t.Fatal("AttemptCast() = true on reuse cooldown")
	}
	actor.disabledKeys = nil
	if ai.CanCastPlayable(target, ref, false) {
		t.Fatal("CanCastPlayable() = true without enough MP")
	}
	actor.mp = 10
	if ai.CanCastPlayable(target, ref, false) {
		t.Fatal("CanCastPlayable() = true for a corpse skill on a live target")
	}

	got := event.Of[event.CastFailed](rec)
	if len(got) != 3 || len(rec.Events()) != 3 {
		t.Fatalf("events = %#v, want three CastFailed", rec.Events())
	}
	if !errors.Is(got[0].Reason, ErrSkillDisabled) || !errors.Is(got[1].Reason, ErrNotEnoughMP) {
		t.Fatalf("reasons = %v, %v; want ErrSkillDisabled, ErrNotEnoughMP", got[0].Reason, got[1].Reason)
	}
	var condition *TargetError
	if !errors.As(got[2].Reason, &condition) || condition.Rejection == skilltarget.CastRejectNone {
		t.Fatalf("third reason = %#v, want a *TargetError naming the rejection", got[2].Reason)
	}
	for i, failed := range got {
		if failed.Skill == nil || failed.Skill.ID != def.ID {
			t.Fatalf("CastFailed %d skill = %+v, want %d", i, failed.Skill, def.ID)
		}
	}
}

// TestNewAIControllerRefusesNoController pins that an AI cast controller is
// never built without the cast controller every one of its casts runs on.
func TestNewAIControllerRefusesNoController(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewAIController(nil, ...) returned, want a panic")
		}
	}()
	NewAIController(nil, &fakeCastCreature{id: 1}, definitions(), EffectHandlers{})
}

// TestAIControllerReportsSkillMessages verifies the messages of a landed
// skill are reported instead of being discarded, whether the skill is cast
// or called by a script: each on its own, then SkillLanded.
func TestAIControllerReportsSkillMessages(t *testing.T) {
	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetOne
	def.SkillType = "DUMMYCAST"

	for _, tc := range []struct {
		name string
		land func(ai *AIController, target *fakeCastCreature, clock *castClock)
	}{
		{"cast", func(ai *AIController, target *fakeCastCreature, clock *castClock) {
			ai.Cast(target, ref)
			clock.advance(125 * time.Millisecond) // Launch
			clock.advance(400 * time.Millisecond) // Hit
		}},
		{"called", func(ai *AIController, target *fakeCastCreature, _ *castClock) { ai.CallSkill(target, ref) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := newCastClock()
			rec := &event.Recorder{}
			handler := &recordingSkillHandler{result: handlerskill.Result{Messages: []handlerskill.Message{handlerskill.AttackFailedMessage{}, handlerskill.InvalidTargetMessage{}}}}
			target := &fakeCastCreature{id: 2, kind: modelactor.KindNPC}
			caster, _ := newAICaster(t, 1, target)
			ai := NewAIController(NewController(scalingActor(), rec, clock.q), caster, definitions(def), newEffectHandlers(effectsKnown{}, "DUMMYCAST", handler))

			tc.land(ai, target, clock)

			got := slices.DeleteFunc(rec.Events(), func(e event.Event) bool {
				switch e.(type) {
				case event.SkillMessage, event.SkillLanded:
					return false
				}
				return true
			})
			want := []event.Event{
				event.SkillMessage{Message: handlerskill.AttackFailedMessage{}},
				event.SkillMessage{Message: handlerskill.InvalidTargetMessage{}},
				event.SkillLanded{},
			}
			if !slices.Equal(got, want) {
				t.Fatalf("events = %#v, want %#v", got, want)
			}
		})
	}
}

// logSink appends the skill events it receives to a log shared with the
// target the skill lands on.
type logSink struct{ log *[]any }

func (s logSink) Emit(e event.Event) {
	switch e := e.(type) {
	case event.SkillMessage:
		*s.log = append(*s.log, e.Message)
	case event.SkillLanded:
		*s.log = append(*s.log, e)
	}
}

// TestAIControllerCastStreamsHandlerMessages pins how NPC and summon casts
// deliver skill-handler messages: each is reported the moment the handler
// records it, ahead of the hit's later work on the target. A summon MDAM
// that kills its target must report the owner's damage message before the
// target's death frames, as Mdam.java sends the damage message before
// reduceCurrentHp.
func TestAIControllerCastStreamsHandlerMessages(t *testing.T) {
	clock := newCastClock()
	var log []any
	ctrl := NewController(scalingActor(), logSink{&log}, clock.q)

	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetOne
	def.SkillType = "MDAM"
	def.Offensive = true

	caster := &streamingSummonCaster{fakeCastCreature: fakeCastCreature{id: 1, kind: modelactor.KindSummon}, ownerID: 77}
	target := &mdamMarkerTarget{fakeCastCreature: fakeCastCreature{id: 2, kind: modelactor.KindNPC}, log: &log}
	ai := NewAIController(ctrl, caster, definitions(def), EffectHandlers{
		Targets: skilltarget.NewRegistry(effectsKnown{}),
		Skills:  handlerskill.NewDefaultRegistryWithSignet(nil, true, nil, handlerskill.SignetDeps{}),
	})

	ai.Cast(target, ref)
	clock.advance(125 * time.Millisecond) // Launch
	clock.advance(400 * time.Millisecond) // Hit

	if len(log) != 3 || log[1] != mdamReduceHPMarker || log[2] != (event.SkillLanded{}) {
		t.Fatalf("delivery order = %+v, want [damage message, target ReduceHP, SkillLanded]", log)
	}
	damage, ok := log[0].(handlerskill.Damage)
	if !ok || damage.RecipientID != 77 || damage.Source != handlerskill.DamageByServitor || damage.Amount <= 0 {
		t.Fatalf("streamed message = %#v, want the servitor Damage for owner 77", log[0])
	}
}

type streamingSummonCaster struct {
	fakeCastCreature
	ownerID int32
}

func (c *streamingSummonCaster) OwnerID() int32 { return c.ownerID }

func (*streamingSummonCaster) IsPet() bool { return false }

const mdamReduceHPMarker = "target ReduceHP"

// mdamMarkerTarget takes a fixed positive magic hit and logs the moment its
// HP is reduced.
type mdamMarkerTarget struct {
	fakeCastCreature
	log *[]any
}

func (*mdamMarkerTarget) MagicDamageInput(creature.FormulaActor, modelskill.Definition, bool) (formulas.MagicDamageInput, bool) {
	return formulas.MagicDamageInput{MAtk: 100, MDef: 10, SkillPower: 10, PvPMul: 1, ElementalMul: 1, Shield: formulas.ShieldFailed}, true
}

func (m *mdamMarkerTarget) ReduceHP(float64, attackable.Combatant, modelskill.Definition) {
	*m.log = append(*m.log, mdamReduceHPMarker)
}

// TestAIControllerCastSkipsEffectsForFusionSkill matches
// CreatureCast.doFusionCast (CreatureCast.java:81-84), an empty stub for
// every non-player caster ("Non-Player Creatures cannot use FUSION or
// SIGNETS") — AIController drives exactly that non-player-initiated path, so
// a FUSION-skillType Hit must never reach the effect handlers, unlike a
// same-shaped non-FUSION skill.
func TestAIControllerCastSkipsEffectsForFusionSkill(t *testing.T) {
	clock := newCastClock()
	actor := scalingActor()
	actor.kind = modelactor.KindNPC
	ctrl := NewController(actor, nil, clock.q)

	ref := modelskill.Ref{ID: scalingDef.ID, Level: scalingDef.Level}
	def := scalingDef
	def.Target = modelskill.TargetOne
	def.SkillType = "FUSION"

	rec := &recordingSkillHandler{}
	target := &fakeCastCreature{id: 2, kind: modelactor.KindNPC}
	caster, events := newAICaster(t, 1, target)

	ai := NewAIController(ctrl, caster, definitions(def), newEffectHandlers(effectsKnown{}, "FUSION", rec))

	ai.Cast(target, ref)

	// buildPlan skips atkSpd scaling for FUSION (controller.go:533-534,
	// matching PlayerCast.doFusionCast's raw getHitTime() read), so unlike
	// the atkSpd-scaled 125/400 choreography in the non-FUSION Hit test,
	// scalingDef's raw 1500ms HitTime yields LaunchDelay 1100ms, HitDelay
	// 400ms (controller.go:564-566).
	clock.advance(1100 * time.Millisecond)
	clock.advance(400 * time.Millisecond)

	if got := event.Count[event.SkillLaunched](events); got != 1 {
		t.Fatalf("SkillLaunched events = %d, want 1 (Hit phase must actually run for this test to prove anything)", got)
	}
	if len(rec.calls) != 0 {
		t.Fatalf("skill handler calls after FUSION Hit phase = %d, want 0 (CreatureCast.doFusionCast is a no-op)", len(rec.calls))
	}
}

func TestAIControllerCastNoOpsForUnknownSkill(t *testing.T) {
	actor := &testActor{mp: 100, hp: 100}
	ctrl := NewController(actor, nil, nil)
	ai := NewAIController(ctrl, nil, definitions(), EffectHandlers{})
	target := &fakeCastCreature{id: 2}

	ai.Cast(target, modelskill.Ref{ID: 999})

	if ctrl.CastingNow() {
		t.Fatal("CastingNow() = true after casting an unresolvable skill ref")
	}
}
