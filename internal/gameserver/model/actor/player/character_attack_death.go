package player

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
)

// TakeDamage applies physical damage, broadcasts the resulting HP to nearby
// observers, and runs the once-only death path when HP reaches zero. A hit
// against a dead or invulnerable (spawn protection, GM invul, mid-teleport)
// character is a no-op before any change; a fake-dead character is not
// dead and takes the hit. Otherwise the sleep/immobile-stop, stand-up, and
// stun-break side effects always run for a live hit before the
// damage-permission check: another attacker without damage permission
// still wakes/interrupts the target — only the HP/CP change itself is
// dropped. A nearby servitor takes its damage-transfer share of another
// attacker's hit, and a Playable attacker other than the actor itself
// drains CP before HP; melee never sets ignoreCP. The hit's cast-break roll
// is the attacker's to run, through BreakCastOnDamage, once the hit has
// landed and its reflected and absorbed damage have applied.
func (c *Character) TakeDamage(dmg int, attacker attackable.Combatant) bool {
	if c.Dead() || c.Invul() {
		return false
	}
	if dmg > 0 {
		c.applyNonConsumptionDamageEffects(false)
	}
	if !c.damagePermitted(attacker) {
		return false
	}
	if c.hitByOther(attacker) && !c.duelHitAllowed(attacker) {
		return false
	}
	if c.landHit(float64(dmg), attacker, false, false) {
		return c.DieFromDamage(attacker)
	}
	return false
}

// NotifyAttacked reports a damaging physical hit, or an offensive skill,
// from attacker reaching this character: it enters its attack stance.
func (c *Character) NotifyAttacked(attacker attackable.Combatant) {
	c.emit(event.Attacked{Attacker: attacker})
}

// NotifyEvaded reports a physical hit from attacker that missed this
// character, which is told whose attack it avoided.
func (c *Character) NotifyEvaded(attacker attackable.Combatant) {
	c.emit(event.Evaded{Attacker: attacker})
}

// Dead reports whether the player has died.
func (c *Character) Dead() bool {
	return c.dead.Load()
}

// AlikeDead reports whether this player is dead or dead-equivalent,
// including a Fake Death toggle that is currently active.
func (c *Character) AlikeDead() bool {
	return c.Dead() || c.FakeDead()
}

// MarkDead clears HP and transitions this player into its dead state, as
// the selection of a character saved dead does. Clearing the HP of a
// character restored dead is no HP write: it raises no low-HP tutorial
// event.
func (c *Character) MarkDead() bool {
	return c.markDead(false)
}

// markDead is MarkDead; hpWrite makes the HP clear an HP write, as the
// death Die runs is.
func (c *Character) markDead(hpWrite bool) bool {
	c.vitalsMu.Lock()
	defer c.vitalsMu.Unlock()
	if c.dead.Load() {
		return false
	}
	if hpWrite {
		c.writeHPLocked(0)
	} else {
		c.curHP = 0
	}
	c.dead.Store(true)
	return true
}

// Revive stands this dead player back up and reports whether it did; a call
// on a living player is a no-op. A Phoenix Blessing restores full HP and MP
// and is used up; otherwise HP comes back to the configured respawn
// fraction of max HP. Observers see the new HP and the revive, the player
// loses a Charm of Courage and gets its status flags refreshed, and any
// pending resurrection offer lapses. A rider's mount is full again and
// starts eating anew.
func (c *Character) Revive() bool {
	c.reviveMu.Lock()
	revived, blessed := c.revive()
	c.reviveMu.Unlock()
	if revived {
		c.finishRevive(blessed)
	}
	return revived
}

// ReviveRestoringExp is a resurrection's revive: it restores restorePercent
// of the exp the last death took, then revives the player as Revive does.
// It does nothing to a player that is not dead — a player who already went
// back to town keeps the loss — and reports whether it revived.
func (c *Character) ReviveRestoringExp(restorePercent float64) bool {
	c.reviveMu.Lock()
	revived, blessed := c.reviveRestoringExp(restorePercent)
	c.reviveMu.Unlock()
	if revived {
		c.finishRevive(blessed)
	}
	return revived
}

// reviveRestoringExp is ReviveRestoringExp's locked step; the caller holds
// reviveMu and runs finishRevive after releasing it when it revived.
func (c *Character) reviveRestoringExp(restorePercent float64) (revived, blessed bool) {
	if !c.dead.Load() {
		return false, false
	}
	c.RestoreExp(restorePercent)
	return c.revive()
}

// revive is Revive's state transition; the caller holds reviveMu and runs
// finishRevive after releasing it when it revived. A player in the middle
// of a teleport is not revived. HP (and MP for a Phoenix Blessing) is set
// in the same step that clears the dead flag, so no hit lands on a living
// player at 0 HP. Any pending resurrection offer lapses. blessed reports
// whether a Phoenix Blessing made the revive.
func (c *Character) revive() (revived, blessed bool) {
	if live := c.liveLocked(); live != nil && live.Teleporting() {
		return false, false
	}
	res := c.ResourceValues()
	blessed = c.EffectList().IsAffected(effect.FlagPhoenixBlessing)
	c.vitalsMu.Lock()
	if !c.dead.CompareAndSwap(true, false) {
		c.vitalsMu.Unlock()
		return false, false
	}
	if blessed {
		c.writeHPLocked(res.MaxHP)
		c.curMP = res.MaxMP
	} else {
		c.writeHPLocked(min(res.MaxHP*c.rules().RespawnRestoreHP, res.MaxHP))
	}
	c.vitalsMu.Unlock()
	c.reviveRequested, c.revivePower = false, 0
	return true, blessed
}

// finishRevive runs a revive's follow-ups once reviveMu is released: the
// status report (and with it the low-HP tutorial event the restored HP
// may raise), the revive itself, the lapse of a used Phoenix Blessing and
// of a Charm of Courage, and the rider's mount feeding anew.
func (c *Character) finishRevive(blessed bool) {
	if blessed {
		c.stopPhoenixBlessing()
	}
	c.BroadcastStatus()
	c.emit(event.Revived{})
	c.EffectList().StopByType(effect.TypeCharmOfCourage)
	c.emit(event.EtcStatusChanged{})
	c.StartMountFeed()
}

// Die runs this player's death sequence: the once-only dead-state
// transition and zero-HP status, then the stop of its movement, attack and
// cast and the reset of its target (abortAllOnDeath), then the death packet
// broadcast to this
// player's own session and every observer, so the corpse-fall animation
// plays live and reaches clients before any death side effect's updates.
// The player's quests then hear of the death (DeathEvents), and a rider's
// mount stops eating. The killer's PK/PvP credit follows (a
// killer holding a cursed weapon feeds the weapon instead), then this
// player's own costs: charges, a further get-up out of fake death for a
// player that was playing dead (the stripped Fake Death sent its own get-up
// before the death packet), the items the death may drop, the clan-war kill
// report, the experience/karma
// loss (all three replaced by the drop or end of the cursed weapon a
// victim held when killed), the stop of every
// fusion channel on this player, and the death-penalty level, whose karma
// gate reads the karma left after that loss. A player whose Phoenix Blessing
// survived the death is then offered its own resurrection, and the effect
// icons are refreshed last.
//
// Stripping a Phoenix or Noblesse Blessing's companions (the other blessing
// and a Charm of Luck) refreshes the player's appearance for observers once
// per blessing stopped, on top of each removed effect's own refresh. Without
// a blessing, every effect that does not last through death is stripped
// without a stat refresh per effect, and the player and its observers get
// its full view once the strip ends.
func (c *Character) Die(killer attackable.Combatant) bool {
	if !c.markDead(true) {
		return false
	}
	c.stateMu.RLock()
	fakeDead := c.fakeDeath
	c.stateMu.RUnlock()
	c.BroadcastStatus()
	c.abortAllOnDeath()
	blessingStops, stripped := c.EffectList().StopOnDeath()
	for range blessingStops {
		c.BroadcastAbnormalEffect()
	}
	if stripped {
		c.emit(event.EffectsStripped{})
	}
	c.BroadcastStatus()
	// Every cubic ends with its owner's life, with no character-info update
	// of its own.
	c.RemoveCubics()
	c.BroadcastDie()
	c.notifyDeath(c.combatant(), killer)
	c.stopMountFeed()
	if !c.creditCursedWeaponKill(killer) {
		c.creditKill(killer, false)
	}
	c.ClearCharges()
	if fakeDead {
		c.GetUpFromFakeDeath()
	}
	if !c.loseCursedWeapon(killer) {
		c.reportDeathDrop(killer)
		c.reportClanKill(killer)
		c.applyDeathExpKarmaLoss(killer)
	}
	c.emit(event.FusionCastersStopRequested{})
	c.RaiseDeathPenaltyLevel(killer, c.rollValue(100)+1)
	c.emit(event.DeathSettled{})
	if c.EffectList().IsAffected(effect.FlagPhoenixBlessing) {
		c.ReviveRequest(c.selfReviver(), 0, false)
	}
	// The retained effects' icons are resent once the death has settled,
	// unless no effect was ever held.
	if c.EffectList().HasHeld() {
		c.UpdateEffectIcons()
	}
	return true
}

// abortAllOnDeath stops c's movement, attack and cast and clears its
// target. c is already dead, so the attack and cast stops each answer
// ActionFailed twice, their idles refused, and the target reset answers
// once more. Without a session nothing answers and only the cast needs
// stopping.
func (c *Character) abortAllOnDeath() {
	if c.sink == nil {
		c.StopCast()
	}
	c.AbortAll(true)
}

// Kill runs c's death sequence at once, whatever its HP, crediting killer;
// see Die.
func (c *Character) Kill(killer attackable.Combatant) bool { return c.Die(killer) }
