package creature

import (
	"testing"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// The expected values round each product before adding to it; a build that
// fuses multiply-add (arm64, GOAMD64=v3) gives a neighbouring float.
func TestSkillLevelModifierRoundsTheProductFirst(t *testing.T) {
	def := modelskill.Definition{LevelDepend: 1}
	for _, c := range []struct {
		delta int
		want  float64
	}{{-19, 0.81}, {-18, 0.8200000000000001}, {-7, 0.9299999999999999}, {28, 1.1400000000000001}} {
		// delta = casterLevel + LevelDepend - targetLevel
		if got := SkillLevelModifier(40, 40+c.delta-1, def); got != c.want {
			t.Errorf("SkillLevelModifier(delta %d) = %v, want %v", c.delta, got, c.want)
		}
	}
}

// HP landing exactly on the upper edge of the reported segment moves the bar.
// The edge is the segment's rounded lower edge plus one segment width.
func TestHPBarSegmentEdgeRoundsTheProductFirst(t *testing.T) {
	for _, c := range []struct {
		maxHP, inside, edge float64
	}{
		{400, 32.38636363636364, 32.95454545454545},
		{401, 6.265624999999999, 6.835227272727272},
		{402, 16.55965909090909, 17.130681818181817},
	} {
		var bar HPBar
		bar.Calibrate(c.maxHP)
		bar.Report(func() float64 { return c.inside }, c.maxHP)
		if _, send := bar.Report(func() float64 { return c.edge }, c.maxHP); !send {
			t.Errorf("max %v: HP %v on the segment edge not reported", c.maxHP, c.edge)
		}
	}
}
