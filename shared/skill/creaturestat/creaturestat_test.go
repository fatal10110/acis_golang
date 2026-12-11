package creaturestat_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// fakeActor is a player whose attributes and henna bonuses all differ, so
// that two builtin steps reading different ones give different results.
type fakeActor struct{}

func (*fakeActor) STR() int                       { return 40 }
func (*fakeActor) CON() int                       { return 43 }
func (*fakeActor) DEX() int                       { return 30 }
func (*fakeActor) INT() int                       { return 21 }
func (*fakeActor) WIT() int                       { return 11 }
func (*fakeActor) MEN() int                       { return 25 }
func (*fakeActor) Level() int                     { return 40 }
func (*fakeActor) LevelMod() float64              { return 1.29 }
func (*fakeActor) IsSummon() bool                 { return false }
func (*fakeActor) IsMageClass() bool              { return false }
func (*fakeActor) HennaBonus(s stat.Stat) float64 { return float64(s) + 1 }
func (*fakeActor) HasEquipped(int) bool           { return false }
func (*fakeActor) HasWeaponEquipped() bool        { return true }

var _ stat.PlayerActor = (*fakeActor)(nil)

func TestBuiltin(t *testing.T) {
	everyKind := map[stat.Stat]funcs.Func{
		stat.MaxHP:            funcs.MaxHpMul,
		stat.MaxMP:            funcs.MaxMpMul,
		stat.RegenerateHPRate: funcs.RegenHpMul,
		stat.RegenerateMPRate: funcs.RegenMpMul,
		stat.PowerAttack:      funcs.PAtkMod,
		stat.PowerDefence:     funcs.PDefMod,
		stat.MagicAttack:      funcs.MAtkMod,
		stat.MagicDefence:     funcs.MDefMod,
		stat.PowerAttackSpeed: funcs.PAtkSpeed,
		stat.MagicAttackSpeed: funcs.MAtkSpeed,
		stat.AccuracyCombat:   funcs.AtkAccuracy,
		stat.EvasionRate:      funcs.AtkEvasion,
		stat.CriticalRate:     funcs.AtkCritical,
		stat.MCriticalRate:    funcs.MAtkCritical,
		stat.RunSpeed:         funcs.MoveSpeed,
	}
	playerOnly := map[stat.Stat]funcs.Func{
		stat.MaxCP:            funcs.MaxCpMul,
		stat.RegenerateCPRate: funcs.RegenCpMul,
		stat.StatSTR:          funcs.HennaSTR,
		stat.StatCON:          funcs.HennaCON,
		stat.StatDEX:          funcs.HennaDEX,
		stat.StatINT:          funcs.HennaINT,
		stat.StatWIT:          funcs.HennaWIT,
		stat.StatMEN:          funcs.HennaMEN,
	}
	kinds := []struct {
		name string
		kind creaturestat.Kind
	}{
		{"player", creaturestat.Player},
		{"npc", creaturestat.NPC},
		{"summon", creaturestat.Summon},
	}
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			for i := range stat.Count {
				s := stat.Stat(i)
				want := everyKind[s]
				if want == nil && k.kind == creaturestat.Player {
					want = playerOnly[s]
				}
				got := creaturestat.Builtin(k.kind, s)
				if (got == nil) != (want == nil) {
					t.Errorf("Builtin(%v) present = %t, want %t", s, got != nil, want != nil)
					continue
				}
				if want == nil {
					continue
				}
				// The code pointer tells apart steps that compute alike (max
				// HP and max CP); the result tells apart the henna steps,
				// which share their code.
				if reflect.ValueOf(got).Pointer() != reflect.ValueOf(want).Pointer() {
					t.Errorf("Builtin(%v) is another step", s)
				}
				if g, w := got(&fakeActor{}, 100, 200), want(&fakeActor{}, 100, 200); g != w {
					t.Errorf("Builtin(%v) = %v, want %v", s, g, w)
				}
			}
		})
	}
}

// fixedChain resolves every chain to value.
type fixedChain struct{ value *float64 }

func (c fixedChain) Calc(stat.Stat, stat.Actor, float64, conditions.Actor, conditions.Skill) float64 {
	return *c.value
}

func TestCalcFloor(t *testing.T) {
	for _, tc := range []struct {
		stat        stat.Stat
		value, want float64
	}{
		{stat.MaxHP, 0, 1},
		{stat.MaxHP, -5, 1},
		{stat.MaxHP, 0.5, 0.5},
		{stat.MaxHP, 120, 120},
		{stat.RunSpeed, 0, 0},
		{stat.RunSpeed, -5, -5},
	} {
		got := creaturestat.Calc(fixedChain{value: &tc.value}, tc.stat, &fakeActor{}, 10, nil, nil)
		if got != tc.want {
			t.Errorf("Calc(%v) of a chain giving %v = %v, want %v", tc.stat, tc.value, got, tc.want)
		}
	}
	nan := math.NaN()
	if got := creaturestat.Calc(fixedChain{value: &nan}, stat.MaxHP, &fakeActor{}, 10, nil, nil); !math.IsNaN(got) {
		t.Errorf("Calc of a chain giving NaN = %v, want NaN", got)
	}
}

// builtinChain resolves a player's chain with no modifier attached.
type builtinChain struct{ calls *int }

func (c builtinChain) Calc(s stat.Stat, actor stat.Actor, base float64, _ conditions.Actor, _ conditions.Skill) float64 {
	*c.calls++
	return creaturestat.Builtin(creaturestat.Player, s)(actor, base, base)
}

func TestCalcDoesNotAllocate(t *testing.T) {
	actor, calls := &fakeActor{}, new(int)
	if n := testing.AllocsPerRun(100, func() {
		creaturestat.Calc(builtinChain{calls: calls}, stat.MaxHP, actor, 2000, nil, nil)
	}); n != 0 {
		t.Errorf("Calc allocates %v times, want 0", n)
	}
	if *calls == 0 {
		t.Error("Calc did not run the resolver")
	}
}
