package cast

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// PlayerActor adapts a live player character to the cast controller's player
// contract.
type PlayerActor struct {
	*player.Character
	// Attack is the player's swing state; nil never swings.
	Attack interface{ AttackingNow() bool }
}

// AttackingNow reports whether the player's swing is still in flight.
func (a PlayerActor) AttackingNow() bool { return a.Attack != nil && a.Attack.AttackingNow() }

// ConsumeMP pays one of c's own skill MP costs. Each payment that takes MP
// sends c its own status update at once, so a cast paying both an MP and an
// HP cost sends one update per cost, in payment order, and a later failure
// reason follows the update for what was already paid. A dead caster pays
// nothing.
func (a PlayerActor) ConsumeMP(amount float64) {
	if amount <= 0 || a.Dead() {
		return
	}
	if a.ReduceMP(amount) > 0 {
		a.BroadcastStatus()
	}
}

// ConsumeHP pays one of c's own skill HP costs, in whole points. The caster
// is its own attacker here, so the cost drains no CP and skips the
// wake/stand-up side effects an incoming hit triggers; it is a plain vitals
// reduction whose tail runs the death sequence when it empties the caster's
// HP. The killer is the caster itself, which is what suppresses the death
// penalty and any kill reward. A cost that kills its caster does not cut the
// hit short: the cast controller pays it before granting charges and running
// the hit hook, so the death sequence aborts the cast from underneath a hit
// that still completes.
func (a PlayerActor) ConsumeHP(amount float64) {
	if amount <= 0 || a.Dead() {
		return
	}
	dead := a.ReduceCurrentHP(int(amount))
	a.BroadcastStatus()
	if dead {
		// The killer is the caster as the world registers it.
		killer, ok := a.WorldHandle().(attackable.Combatant)
		if !ok {
			killer = a.Character
		}
		a.DieFromDamage(killer)
	}
}

// SkillMastery rolls whether def's cast skips its reuse. A fishing skill
// never rolls.
func (a PlayerActor) SkillMastery(def *modelskill.Definition) bool {
	if def.SkillType == modelskill.SkillTypeFishing {
		return false
	}
	rate := formulas.SkillMasteryRate(a.CalcStat(stat.SkillMastery, 0), player.ClassMage(a.ClassID()), a.INT(), a.STR())
	return a.RollFloat(100) < rate
}

// SkillItemCount is how many units of itemID c can pay a skill's item cost
// with.
func (a PlayerActor) SkillItemCount(itemID int) int { return a.ItemCount(itemID) }

// GroundTargetUnset reports whether c has no signet point recorded: a GROUND
// cast is refused while the point is still the origin.
func (a PlayerActor) GroundTargetUnset() bool {
	x, y, z := a.GroundTarget()
	return x == 0 && y == 0 && z == 0
}

// ExitSignetGround drops the first ground-signet effect c carries, ending the
// signet its cast placed. Only the caster-side signet effect is held here;
// the ones living on the signet's own world actor are unreachable from the
// caster and end with that actor instead.
func (a PlayerActor) ExitSignetGround() {
	list := a.EffectList()
	for _, e := range list.All() {
		if e != nil && e.Type == effect.TypeSignetGround {
			list.Remove(e)
			return
		}
	}
}

// ActingPlayerInOlympiad reports whether c is in Olympiad mode.
func (a PlayerActor) ActingPlayerInOlympiad() bool { return a.OlympiadMode() }
