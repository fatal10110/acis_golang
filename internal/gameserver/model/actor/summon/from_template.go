package summon

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// PetConfigFromTemplate returns the config of the pet tmpl describes, called
// out from its saved row (saved false: a first call-out, at its initial level
// for an owner of ownerLevel, fed and at full vitals). The caller adds the
// object id, the owner, the collar and the collaborators.
//
// It reports false when the pet's level has no stat row in tmpl: a corrupted
// or out-of-range saved level, or a template with no row for its own
// declared level. Such a pet is not built rather than spawned with zero
// combat and feeding stats.
//
// A pet's combat stats come from its level's stat row, its attributes,
// attack speed, critical rate and regeneration from the template.
func PetConfigFromTemplate(tmpl *npc.Template, row pet.State, saved bool, ownerLevel int) (PetConfig, bool) {
	level := pet.InitialLevel(tmpl.ID, tmpl.Level, ownerLevel)
	if saved {
		level = row.Level
	}
	levelStats, ok := tmpl.Pet.Levels[level]
	if !ok {
		return PetConfig{}, false
	}
	fed, exp := levelStats.MaxMeal, levelStats.MaxExp
	if saved {
		fed, exp = row.Fed, row.Exp
	}
	name := tmpl.Name
	named := saved && row.Name != ""
	if named {
		name = row.Name
	}
	return PetConfig{
		NPCID:           tmpl.ID,
		CollisionRadius: tmpl.CollisionRadius,
		CollisionHeight: tmpl.CollisionHeight,
		RunSpeed:        tmpl.RunSpeed,
		WalkSpeed:       tmpl.WalkSpeed,
		Name:            name,
		Named:           named,
		BabyPet:         tmpl.Kind() == npc.KindBabyPet,
		Level:           level,
		Exp:             exp,
		SP:              row.SP,
		ExpType:         levelStats.ExpType,
		Growth:          tmpl.Pet,
		Fed:             fed,
		MaxMeal:         levelStats.MaxMeal,
		MealInNormal:    levelStats.MealInNormal,
		MealInBattle:    levelStats.MealInBattle,
		Food1:           int32(tmpl.Pet.Food1),
		Food2:           int32(tmpl.Pet.Food2),
		AutoFeedLimit:   tmpl.Pet.AutoFeedLimit,
		HungryLimit:     tmpl.Pet.HungryLimit,
		UnsummonLimit:   tmpl.Pet.UnsummonLimit,
		Stats: CombatStats{
			STR: tmpl.STR, CON: tmpl.CON, DEX: tmpl.DEX,
			INT: tmpl.INT, WIT: tmpl.WIT, MEN: tmpl.MEN,
			PAtk: levelStats.PAtk, PDef: levelStats.PDef,
			MAtk: levelStats.MAtk, MDef: levelStats.MDef,
			MaxHP: levelStats.MaxHP, MaxMP: levelStats.MaxMP,
			SSCount: levelStats.SSCount, SPSCount: levelStats.SPSCount,
			AttackSpeed: tmpl.AtkSpd,
			CritRate:    tmpl.CritRate,
			HPRegen:     tmpl.HPRegen, MPRegen: tmpl.MPRegen,
		},
		Skills:   tmpl.Skills,
		Passives: tmpl.Passives,
	}, true
}

// RestoreSavedVitals applies a pet's saved row to the pet NewPet just built
// from it, in the order the vitals depend on: HP first (a first call-out
// takes its level's max HP), then the saved MP, then a pet saved as a corpse
// comes back as one. The MP lands before the corpse, since a dead pet's MP no
// longer changes; a corpse has to be revived by its owner and does not
// regenerate.
func (a *Actor) RestoreSavedVitals(row pet.State, saved bool) {
	if !saved {
		a.SetHP(a.stats.MaxHP)
		return
	}
	a.SetHP(row.CurHP)
	// NewPet seeds MP at max, so the saved value only moves it.
	if row.CurMP < a.MPValue() {
		a.ReduceMP(a.MPValue() - row.CurMP)
	} else {
		a.AddMP(row.CurMP - a.MPValue())
	}
	if row.CurHP < creature.DeathHP {
		a.RestoreDead()
	}
}

// ServitorConfigFromTemplate returns the config of the servitor tmpl
// describes, called by the summon skill def: its lifetime and upkeep come
// from the skill, everything else, combat stats included, from the template.
// The caller adds the object id, the owner and the collaborators.
func ServitorConfigFromTemplate(tmpl *npc.Template, def modelskill.Definition) ServitorConfig {
	extra := def.Extra()
	return ServitorConfig{
		NPCID:           tmpl.ID,
		CollisionRadius: tmpl.CollisionRadius,
		CollisionHeight: tmpl.CollisionHeight,
		RunSpeed:        tmpl.RunSpeed,
		WalkSpeed:       tmpl.WalkSpeed,
		Name:            tmpl.Name,
		Level:           tmpl.Level,
		Undead:          tmpl.Race == npc.RaceUndead,
		SiegeSummon:     tmpl.Kind() == npc.KindSiegeSummon,
		ExpPenalty:      extra.ExpPenalty,
		CorpseTime:      time.Duration(tmpl.CorpseTime) * time.Second,
		Lifetime: LifetimeState{
			TimeRemaining:       extra.SummonTotalLifeTime,
			TotalLifeTime:       extra.SummonTotalLifeTime,
			NextItemConsumeTime: InitialNextConsumeTime(extra.SummonTotalLifeTime, extra.ItemConsumeSteps, extra.ItemConsumeIDOT),
			ItemConsumeSteps:    extra.ItemConsumeSteps,
		},
		TimeLostIdle:     extra.SummonTimeLostIdle,
		TimeLostActive:   extra.SummonTimeLostActive,
		ItemConsumeID:    int32(extra.ItemConsumeIDOT),
		ItemConsumeCount: extra.ItemConsumeCountOT,
		Stats: CombatStats{
			STR: tmpl.STR, CON: tmpl.CON, DEX: tmpl.DEX,
			INT: tmpl.INT, WIT: tmpl.WIT, MEN: tmpl.MEN,
			PAtk: tmpl.PAtk, PDef: tmpl.PDef, MAtk: tmpl.MAtk, MDef: tmpl.MDef,
			MaxHP: tmpl.HPMax, MaxMP: tmpl.MPMax,
			SSCount:     tmpl.SSCount,
			SPSCount:    tmpl.SPSCount,
			AttackSpeed: tmpl.AtkSpd,
			CritRate:    tmpl.CritRate,
			HPRegen:     tmpl.HPRegen,
			MPRegen:     tmpl.MPRegen,
		},
		Skills:   tmpl.Skills,
		Passives: tmpl.Passives,
	}
}

// Spawn installs rt on a and publishes a beside owner at at, facing
// heading. The runtime goes in first: the registry writes that publish a
// are the happens-before edge for every other queue that finds it there and
// reads its AI, cast controller or sink. A pet then lifts its collar to its
// level before it shows.
func Spawn(state *world.State, a *Actor, owner Owner, rt Runtime, at location.Location, heading int) {
	a.Attach(rt)
	a.SyncControlItemEnchant()
	SpawnAt(state, a, owner, at, heading)
}
