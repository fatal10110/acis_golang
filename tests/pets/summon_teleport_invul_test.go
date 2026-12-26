package pets

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// The skills a monster casts on the pet around its teleport.
const (
	jumpStrikeSkill = 9330
	jumpDebuffSkill = 9331
)

// setPetTeleporting marks pet as in a teleport, or back from it, on its own
// queue: the state its jump holds from leaving its old position until it has
// landed.
func setPetTeleporting(t *testing.T, pet *summon.Actor, v bool) {
	t.Helper()
	changed := false
	runOn(t, pet.Queue(), func() { changed = pet.SetTeleporting(v) })
	if !changed {
		t.Fatalf("SetTeleporting(%v) reported no change", v)
	}
}

// TestTeleportingPetTakesNoHit hits a pet from another player's queue while
// it teleports (Creature.isInvul: _isInvul || isTeleporting()): neither a
// direct hit nor a damage-over-time tick takes HP, and it cannot be healed.
// Once it has landed both take HP again.
func TestTeleportingPetTakesNoHit(t *testing.T) {
	t.Parallel()
	h := bootOwnerWithCollar(t)
	pet, _ := h.spawnWolf(t)
	other := h.joinSecondPlayer(t, "Hitter")
	hit := func() {
		runOn(t, other.queue, func() { pet.ReduceHP(37, other.actor, modelskill.Definition{}) })
	}
	tick := func() {
		runOn(t, other.queue, func() { pet.ReduceHPByDOT(5, other.actor.(effect.Actor), true) })
	}
	full := pet.HP()

	setPetTeleporting(t, pet, true)
	hit()
	tick()
	if got := pet.HP(); got != full {
		t.Fatalf("teleporting pet HP = %v, want %v kept", got, full)
	}
	if pet.CanBeHealed() {
		t.Fatal("teleporting pet can be healed, want not")
	}

	setPetTeleporting(t, pet, false)
	hit()
	if got := full - pet.HP(); got != 37 {
		t.Fatalf("landed pet lost %v HP to the hit, want 37", got)
	}
	tick()
	if got := full - pet.HP(); got != 42 {
		t.Fatalf("landed pet lost %v HP to the hit and the tick, want 42", got)
	}
	if !pet.CanBeHealed() {
		t.Fatal("landed pet cannot be healed")
	}
}

// TestTeleportingPetIsSparedSkills has a monster's strike and debuff reach
// the pet from the monster's queue while the pet teleports: the strike does
// no damage and the debuff does not land. The same casts on the landed pet
// do both.
func TestTeleportingPetIsSparedSkills(t *testing.T) {
	t.Parallel()
	h := bootOwnerWithCollar(t)
	pet, _ := h.spawnWolf(t)
	caster, aiCtl := h.srv.SpawnCastingHostileNPC(t, &npc.Template{
		ID: 100, TemplateID: 100, Type: "Monster", Level: 1, HPMax: 1_000_000, PAtk: 10,
		AtkSpd: 300, RunSpeed: 120, WalkSpeed: 60, CollisionRadius: 8, CollisionHeight: 20,
	}, modelskill.NewTable([]modelskill.Definition{
		{
			ID: jumpStrikeSkill, Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetOne,
			Offensive: true, CastRange: 900, HitTime: 500, StaticHitTime: true, StaticReuse: true,
			SkillType: "PDAM", Power: 100,
		},
		modelskill.Definition{
			ID: jumpDebuffSkill, Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetOne,
			Offensive: true, Debuff: true, IgnoreResists: true, CastRange: 900,
			HitTime: 500, StaticHitTime: true, StaticReuse: true, SkillType: "DEBUFF",
			Effects: []modelskill.EffectTemplate{{Name: "Debuff", Time: 30, Icon: true, StackType: "jump_debuff", StackOrder: 1}},
		}.WithExtra(modelskill.Extra{EffectType: "DEBUFF", EffectPower: 100}),
	}))
	drainUntilQuiet(t, h.client)

	// cast has the monster cast skill on the pet; during runs once the cast
	// is under way.
	cast := func(skill modelskill.ID, during func()) {
		t.Helper()
		runOn(t, caster.Queue(), func() { aiCtl.Cast(pet, modelskill.Ref{ID: skill, Level: 1}) })
		h.srv.Advance(t, 100*time.Millisecond)
		if !caster.CastingNow() {
			t.Fatalf("monster is not casting %d", skill)
		}
		during()
		h.srv.AdvanceUntil(t, "the monster's cast to end", func() bool { return !caster.CastingNow() })
	}
	full := pet.HP()
	for _, skill := range []modelskill.ID{jumpStrikeSkill, jumpDebuffSkill} {
		cast(skill, func() { setPetTeleporting(t, pet, true) })
		setPetTeleporting(t, pet, false)
	}
	if got := pet.HP(); got != full {
		t.Fatalf("teleporting pet HP = %v after the strike, want %v kept", got, full)
	}
	if petHasEffect(pet, effect.TypeDebuff) {
		t.Fatal("the debuff landed on the teleporting pet")
	}

	for _, skill := range []modelskill.ID{jumpStrikeSkill, jumpDebuffSkill} {
		cast(skill, func() {})
	}
	if got := pet.HP(); got >= full {
		t.Fatalf("landed pet HP = %v after the strike, want under %v", got, full)
	}
	if !petHasEffect(pet, effect.TypeDebuff) {
		t.Fatal("the debuff did not land on the landed pet")
	}
}
