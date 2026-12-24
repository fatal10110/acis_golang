package cast

import (
	"sync"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/testsupport/playertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

func TestPlayerResourcesAndInventory(t *testing.T) {
	templates := item.NewTable([]*item.Template{
		{ID: 57, Kind: item.KindEtcItem, Stackable: true, EtcItem: &item.EtcItemDetail{}},
	})
	ch := &player.Character{ID: 1}
	ch.SetResourceValues(player.Resources{MaxHP: 12, CurrentHP: 12, MaxMP: 7, CurrentMP: 7})
	inv := itemcontainer.NewPlayerInventory(ch.ID, templates)
	inv.AddNew(57, 5, 100)
	playertest.Assemble(ch, func(a *player.Assembly) { a.Inventory = inv })

	ch.ConsumeMP(9)
	ch.ConsumeHP(20)

	resources := ch.ResourceValues()
	if resources.CurrentMP != 0 || resources.CurrentHP != 0 {
		t.Fatalf("resources = hp %.0f mp %.0f, want both clamped to 0", resources.CurrentHP, resources.CurrentMP)
	}
	if got := ch.ItemCount(57); got != 5 {
		t.Fatalf("ItemCount() = %d, want 5", got)
	}
	if !ch.ConsumeItem(57, 3) {
		t.Fatalf("ConsumeItem() = false, want true")
	}
	if got := ch.ItemCount(57); got != 2 {
		t.Fatalf("ItemCount() after consume = %d, want 2", got)
	}
}

// TestPlayerMPCostAppliesDanceSurcharge covers Java's
// CreatureStatus.getMpConsume: a dance/song skill's MP cost grows by
// def.NextDanceCost for each dance/song already active on the caster, and
// a non-dance skill never picks up the surcharge.
func TestPlayerMPCostAppliesDanceSurcharge(t *testing.T) {
	ch := &player.Character{ID: 1}
	live, err := creature.NewLive(location.Location{}, 100, permissiveGeo{}, ch)
	if err != nil {
		t.Fatal(err)
	}
	live.SetQueue(idleQueue())
	ch.Live = live
	ctrl := NewController(castingPlayer{Character: ch}, nil, nil)

	dance := modelskill.Definition{Dance: true, MPConsume: 10}.WithExtra(modelskill.Extra{NextDanceCost: 4})
	if got := ctrl.mpCost(&dance); got != 10 {
		t.Fatalf("mpCost() with no active dances = %d, want 10", got)
	}

	ch.EffectList().Add(&effect.Effect{Skill: effect.Skill{ID: 1, Dance: true, Toggle: true}, Type: effect.TypeBuff})
	ch.EffectList().Add(&effect.Effect{Skill: effect.Skill{ID: 2, Dance: true, Toggle: true}, Type: effect.TypeBuff})

	if got := ctrl.mpCost(&dance); got != 18 {
		t.Fatalf("mpCost() with 2 active dances = %d, want 18 (10 + 2*4)", got)
	}

	nonDance := modelskill.Definition{MPConsume: 10}.WithExtra(modelskill.Extra{NextDanceCost: 4})
	if got := ctrl.mpCost(&nonDance); got != 10 {
		t.Fatalf("mpCost() for non-dance skill = %d, want 10, unaffected by active dances", got)
	}
}

func TestPlayerMPCostAppliesSkillMPConsumeRates(t *testing.T) {
	ch := &player.Character{ID: 1}
	live, err := creature.NewLive(location.Location{}, 100, permissiveGeo{}, ch)
	if err != nil {
		t.Fatal(err)
	}
	live.SetQueue(idleQueue())
	ch.Live = live
	owner := effect.ModOwnerSkill(modelskill.Ref{ID: 1, Level: 1})
	ch.AddStatFuncs([]effect.Mod{
		{Stat: stat.MagicalMpConsumeRate, Op: effect.OpMul, Value: 0.9, Owner: owner},
		{Stat: stat.PhysicalMpConsumeRate, Op: effect.OpMul, Value: 3, Owner: owner},
		{Stat: stat.DanceMpConsumeRate, Op: effect.OpMul, Value: 2, Owner: owner},
	})
	ctrl := NewController(castingPlayer{Character: ch}, nil, nil)

	for _, tt := range []struct {
		name string
		def  modelskill.Definition
		init int
		cost int
	}{
		{name: "magic", def: modelskill.Definition{Magic: true, MPInitialConsume: 11, MPConsume: 21}, init: 9, cost: 18},
		{name: "physical", def: modelskill.Definition{MPInitialConsume: 11, MPConsume: 21}, init: 33, cost: 63},
		{name: "dance takes precedence", def: modelskill.Definition{Dance: true, Magic: true, MPInitialConsume: 11, MPConsume: 21}, init: 22, cost: 42},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := ctrl.mpInitialCost(&tt.def); got != tt.init {
				t.Fatalf("mpInitialCost() = %d, want %d", got, tt.init)
			}
			if got := ctrl.mpCost(&tt.def); got != tt.cost {
				t.Fatalf("mpCost() = %d, want %d", got, tt.cost)
			}
		})
	}
}

// TestPlayerAllSkillsDisabledReflectsCrowdControl covers Java's
// Creature.isAllSkillsDisabled(): a live crowd-control state (here, Stun)
// blocks casting through the same PlayableActor.AllSkillsDisabled seam Controller.CanCast
// and Controller.Stop both probe. The duel-defeat lock (DisableAllSkills)
// blocks it too, and EnableAllSkills lifts only that lock, never crowd
// control.
func TestPlayerAllSkillsDisabledReflectsCrowdControl(t *testing.T) {
	ch := &player.Character{ID: 1}
	live, err := creature.NewLive(location.Location{}, 100, permissiveGeo{}, ch)
	if err != nil {
		t.Fatal(err)
	}
	live.SetQueue(idleQueue())
	ch.Live = live

	if ch.AllSkillsDisabled() {
		t.Fatal("AllSkillsDisabled() = true before any lock is active")
	}

	ch.DisableAllSkills()
	if !ch.AllSkillsDisabled() {
		t.Fatal("AllSkillsDisabled() = false under the duel-defeat lock, want true")
	}
	ch.EnableAllSkills()
	if ch.AllSkillsDisabled() {
		t.Fatal("AllSkillsDisabled() = true after EnableAllSkills lifted the duel-defeat lock")
	}

	e := &effect.Effect{Skill: effect.Skill{ID: 1}, Type: effect.TypeBuff, Flag: effect.FlagStunned}
	ch.EffectList().Add(e)
	if !ch.AllSkillsDisabled() {
		t.Fatal("AllSkillsDisabled() = false while stunned, want true")
	}

	ch.EnableAllSkills()
	if !ch.AllSkillsDisabled() {
		t.Fatal("AllSkillsDisabled() = false after EnableAllSkills, want still true: it lifts only the duel-defeat lock, not crowd control")
	}

	ch.EffectList().Remove(e)
	if ch.AllSkillsDisabled() {
		t.Fatal("AllSkillsDisabled() = true after the stun effect was removed")
	}
}

func TestPlayerSkillReuseDelegatesToCharacter(t *testing.T) {
	ch := &player.Character{}
	ref := modelskill.Ref{ID: 10, Level: 2}
	key := int32(10*256 + 2)

	ch.AddSkillReuse(ref, key, time.Minute)

	if !ch.SkillDisabled(key) {
		t.Fatalf("SkillDisabled() = false, want true")
	}
}

func TestPlayerResourceAccessIsRaceFree(t *testing.T) {
	ch := &player.Character{
		ID: 1,
	}
	ch.SetResourceValues(player.Resources{MaxHP: 100000, CurrentHP: 100000, MaxMP: 100000, CurrentMP: 100000})
	playertest.Assemble(ch, nil)

	const iterations = 1000
	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			ch.TakeDamage(1, nil)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			ch.ConsumeHP(1)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			ch.ConsumeMP(1)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			_ = ch.HP()
			_ = ch.MPValue()
			_ = ch.CurrentHP()
			_ = ch.CurrentMP()
		}
	}()

	wg.Wait()

	if got := ch.CurrentHP(); got <= 0 {
		t.Fatalf("CurrentHP() = %d, want still alive", got)
	}
	if got := ch.CurrentMP(); got <= 0 {
		t.Fatalf("CurrentMP() = %d, want MP remaining", got)
	}
}
