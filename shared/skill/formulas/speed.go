package formulas

// TimeBetweenAttacks returns the delay, in milliseconds, before an
// attacker's next physical attack, given pAtkSpd, its already-computed
// P.Atk.Spd stat. The delay never drops below 100ms regardless of how
// high attack speed climbs. pAtkSpd must be positive.
func TimeBetweenAttacks(pAtkSpd int) int {
	d := 500000 / pAtkSpd
	if d < 100 {
		return 100
	}
	return d
}

// AttackSpeedBase is the attack or casting speed at which a timing runs
// unscaled; a faster actor shortens it in proportion.
const AttackSpeedBase = 333

// AtkSpd returns the delay, in milliseconds, for a skill cast of
// skillTime (its configured base cast time), given the attacker's
// already-computed attack-speed stat: mAtkSpd when magic is true (the
// skill is a magic skill), pAtkSpd otherwise. The selected attack-speed
// stat must be positive.
func AtkSpd(magic bool, mAtkSpd, pAtkSpd int, skillTime float64) int {
	if magic {
		return int(skillTime * AttackSpeedBase / float64(mAtkSpd))
	}
	return int(skillTime * AttackSpeedBase / float64(pAtkSpd))
}

// SwingTiming returns how a melee attack lasting attackMillis, its
// TimeBetweenAttacks, is stepped. A single swing (pole included) lands after
// one step and finishes one step later; a dual swing lands its hits after
// one and two steps and finishes after the third. Each step is whole
// milliseconds, rounded down, so finish can fall short of attackMillis. A
// bow shot is not a swing: it lands and finishes at the attack time.
func SwingTiming(attackMillis int, dual bool) (step, finish int) {
	if dual {
		step = attackMillis / 2 / 2
		return step, 3 * step
	}
	step = attackMillis / 2
	return step, 2 * step
}

// bowReuseSpeedBase is the attack speed at which a bow's reuse delay runs
// unscaled; a faster attacker shortens it in proportion.
const bowReuseSpeedBase = 345

// BowReuse returns how long, in whole milliseconds, a bow stays unable to
// fire after a shot lands, given reuseDelay, its template reuse delay in
// milliseconds, and pAtkSpd, the already-computed P.Atk.Spd stat, which
// must be positive. A bow without a reuse delay returns 0.
func BowReuse(reuseDelay, pAtkSpd int) int {
	if reuseDelay <= 0 {
		return 0
	}
	return reuseDelay * bowReuseSpeedBase / pAtkSpd
}
