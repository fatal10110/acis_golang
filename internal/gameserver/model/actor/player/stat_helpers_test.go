package player

import (
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// calcStat is c's chain over base with no output step, for tests that
// compare a stat before its final truncates it.
func (c *Character) calcStat(s stat.Stat, base float64) float64 {
	return c.CalcStat(s, base)
}

func (w activeWeapon) stat(name string, fallback float64) float64 {
	return creaturestat.PlayerWeaponValue(w.tmpl, name, fallback)
}
