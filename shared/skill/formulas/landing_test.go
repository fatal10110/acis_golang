package formulas

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/skill/statbonus"
)

func TestSkillCritRate(t *testing.T) {
	for _, tc := range []struct {
		base, str int
		want      float64
	}{
		{0, 40, 0},
		{-1, 40, 0},
		{15, 40, 150 * statbonus.STRBonus[40]},
		// No cap: a rate past the roll's bound always crits.
		{200, 40, 2000 * statbonus.STRBonus[40]},
	} {
		if got := SkillCritRate(tc.base, tc.str); got != tc.want {
			t.Errorf("SkillCritRate(%d, %d) = %v, want %v", tc.base, tc.str, got, tc.want)
		}
	}
}

func TestEffectOwnRoll(t *testing.T) {
	if EffectRolls(false, 50, "") || EffectRolls(true, -1, "") || !EffectRolls(true, 0, "") {
		t.Error("only an effect with a set, non-negative power rolls")
	}
	if EffectRolls(true, 50, "CANCEL") || EffectRolls(true, 50, "cancel") || !EffectRolls(true, 50, " CANCEL") {
		t.Error("a CANCEL effect, and only that type, lands without rolling")
	}
	for _, tc := range []struct {
		typ   string
		want  float64
		fixed bool
	}{
		{"", 35, true},
		{"STUN", 0, false},
	} {
		got, fixed := EffectFixedChance(tc.typ, 35)
		if got != tc.want || fixed != tc.fixed {
			t.Errorf("EffectFixedChance(%q) = %v, %v, want %v, %v", tc.typ, got, fixed, tc.want, tc.fixed)
		}
	}
}

// The server resolves these on every cast and blow.
func TestLandingRulesDoNotAllocate(t *testing.T) {
	var sink float64
	allocs := testing.AllocsPerRun(100, func() {
		attr := SkillResistAttribute("STUN", true)
		sink = SkillStatModifier(attr, 30)
		element, _ := ElementResistanceStat(2)
		vuln, _ := SkillVulnerabilityStat("DEBUFF")
		sink += float64(element) + float64(vuln) + SkillVulnerabilityBase(sink)
		sink += MAtkModifier(500, 100, true) + SkillLevelModifier(40, 45, 0, 1)
		sink += BlowLandRate(BlowRateInput{BaseRate: 100, DexMul: 1, BlowMul: 1}) + SkillCritRate(10, 30)
		if EffectRolls(true, sink, "STUN") {
			chance, _ := EffectFixedChance("STUN", sink)
			sink += chance
		}
	})
	if allocs != 0 {
		t.Errorf("landing rules allocate %v times per resolution, want 0 (sink %v)", allocs, sink)
	}
}
