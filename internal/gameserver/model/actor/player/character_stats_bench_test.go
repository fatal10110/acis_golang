package player

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// BenchmarkCalcStat exercises the hot combat-resolution read path (see
// issue #1473, subsumed by #1527's stat-pipeline redesign): a warm
// CalcStat call must not take an exclusive lock, hash a map, or allocate.
func BenchmarkCalcStat(b *testing.B) {
	tmpl := combatTemplate()
	c := liveCharacter(1, tmpl, combatItems())

	// Warm the Calculator slot before measuring so the benchmark isolates
	// the steady-state read path from one-time slot creation.
	c.CalcStat(stat.PowerAttack, tmpl.PAtk)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.CalcStat(stat.PowerAttack, tmpl.PAtk)
	}
}

// A warm CalcStat allocates nothing: the finalize path boxes only adapters
// that hold one pointer.
func TestCalcStatDoesNotAllocate(t *testing.T) {
	tmpl := combatTemplate()
	c := liveCharacter(1, tmpl, combatItems())
	c.CalcStat(stat.PowerAttack, tmpl.PAtk)

	if n := testing.AllocsPerRun(100, func() { c.CalcStat(stat.PowerAttack, tmpl.PAtk) }); n != 0 {
		t.Errorf("CalcStat allocates %v times, want 0", n)
	}
}
