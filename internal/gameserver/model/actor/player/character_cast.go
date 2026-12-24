package player

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
)

// CastController is the live cast-controller surface a network-owned cast
// controller exposes back onto the character it casts for. The domain layer
// depends on this narrow interface instead of the cast package itself: the
// skill handlers cast imports know the concrete player, so importing cast
// here would cycle.
type CastController interface {
	CastingNow() bool
	CurrentSkillIsMagic() bool
	InterruptCast()
	StopCast()
	// CanAbortCast reports whether the active cast is still inside its
	// interrupt window — the Esc cast-cancel path only fires at all when
	// this is true.
	CanAbortCast() bool
	// InterruptCastOnDamage applies the damage-based cast-break rule to the
	// live cast, using men/attackCancel/roll/immune resolved from the
	// character taking the damage — these always come from the interrupted
	// creature, never the attacker.
	InterruptCastOnDamage(damage float64, men int, attackCancel func(float64) float64, roll int, immune bool) bool
}

// SetCastController wires c's live cast controller, called once by the
// network layer when it creates one for c.
func (c *Character) SetCastController(cast CastController) {
	c.cast.Store(&cast)
}

// CastControl returns c's cast controller, nil before it has one.
func (c *Character) CastControl() CastController { return c.castController() }

func (c *Character) castController() CastController {
	if p := c.cast.Load(); p != nil {
		return *p
	}
	return nil
}

// CastingNow reports whether c has an active cast in flight.
func (c *Character) CastingNow() bool {
	cast := c.castController()
	return cast != nil && cast.CastingNow()
}

// CurrentSkillIsMagic reports whether c's active cast is a magic skill,
// satisfying Mute/PhysicalMute's shared magicCastTarget surface.
func (c *Character) CurrentSkillIsMagic() bool {
	cast := c.castController()
	return cast != nil && cast.CurrentSkillIsMagic()
}

// InterruptCast aborts c's in-progress cast if it is still inside its
// interrupt window, sending CASTING_INTERRUPTED — the abort-cast effect's
// path (an interrupt, not a plain stop).
func (c *Character) InterruptCast() {
	if cast := c.castController(); cast != nil {
		cast.InterruptCast()
	}
}

// StopCast aborts c's in-progress cast unconditionally: no interrupt-window
// gate, no CASTING_INTERRUPTED — the path Mute, PhysicalMute,
// SilenceMagicPhysical and RemoveTarget all use.
func (c *Character) StopCast() {
	if cast := c.castController(); cast != nil {
		cast.StopCast()
	}
}

// CanAbortCast reports whether c's active cast is still inside its
// interrupt window.
func (c *Character) CanAbortCast() bool {
	cast := c.castController()
	return cast != nil && cast.CanAbortCast()
}

// breakCastOnDamage applies the damage-based cast-interrupt check to c's
// own in-progress cast. MEN and ATTACK_CANCEL are always resolved from c,
// the creature taking the damage, never the attacker. The check has no
// damage guard: even a 0-damage hit rolls at rate clamped to [1,99], so
// this never short-circuits
// on damage <= 0.
func (c *Character) breakCastOnDamage(damage float64) {
	cast := c.castController()
	if cast == nil {
		return
	}
	cast.InterruptCastOnDamage(damage, c.MEN(), func(base float64) float64 {
		return creaturestat.PlayerAttackCancel(c.statChain(), c.statFacts(), base)
	}, c.rollValue(100), c.Invul())
}

// BreakCastOnDamage applies calcCastBreak's damage-based interrupt roll to
// c's own in-progress cast, for skill handlers (e.g. CPDAMPERCENT) that deal
// damage outside the HP-reduction path and so never funnel it through
// ReduceHP/breakCastOnDamage.
func (c *Character) BreakCastOnDamage(damage float64) {
	c.breakCastOnDamage(damage)
}

// ConsumeMP pays one of c's own skill MP costs. Each payment that takes MP
// sends c its own status update at once, so a cast paying both an MP and an
// HP cost sends one update per cost, in payment order, and a later failure
// reason follows the update for what was already paid. A dead caster pays
// nothing.
func (c *Character) ConsumeMP(amount float64) {
	if amount <= 0 || c.Dead() {
		return
	}
	if c.ReduceMP(amount) > 0 {
		c.BroadcastStatus()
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
func (c *Character) ConsumeHP(amount float64) {
	if amount <= 0 || c.Dead() {
		return
	}
	dead := c.ReduceCurrentHP(int(amount))
	c.BroadcastStatus()
	if dead {
		// The killer is the caster as the world registers it.
		killer, ok := c.WorldHandle().(attackable.Combatant)
		if !ok {
			killer = c
		}
		c.DieFromDamage(killer)
	}
}

// SkillMastery rolls whether def's cast skips its reuse. A fishing skill
// never rolls.
func (c *Character) SkillMastery(def *modelskill.Definition) bool {
	if def.SkillType == modelskill.SkillTypeFishing {
		return false
	}
	power := creaturestat.PlayerSkillMastery(c.statChain(), c.statFacts())
	rate := formulas.SkillMasteryRate(power, ClassMage(c.ClassID()), c.INT(), c.STR())
	return c.RollFloat(100) < rate
}

// SkillItemCount is how many units of itemID c can pay a skill's item cost
// with.
func (c *Character) SkillItemCount(itemID int) int { return c.ItemCount(itemID) }

// GroundTargetUnset reports whether c has no signet point recorded: a GROUND
// cast is refused while the point is still the origin.
func (c *Character) GroundTargetUnset() bool {
	x, y, z := c.GroundTarget()
	return x == 0 && y == 0 && z == 0
}

// ExitSignetGround drops the first ground-signet effect c carries, ending the
// signet its cast placed. Only the caster-side signet effect is held here;
// the ones living on the signet's own world actor are unreachable from the
// caster and end with that actor instead.
func (c *Character) ExitSignetGround() {
	list := c.EffectList()
	for _, e := range list.All() {
		if e != nil && e.Type == effect.TypeSignetGround {
			list.Remove(e)
			return
		}
	}
}

// ActingPlayerInOlympiad reports whether c is in Olympiad mode.
func (c *Character) ActingPlayerInOlympiad() bool { return c.OlympiadMode() }
