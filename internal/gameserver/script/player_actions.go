package script

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// ClassLevel returns the tier of the class the player plays: 0 for a
// starting class, 1 to 3 for the first to third class change.
func (p *Player) ClassLevel() int32 {
	tier, _ := player.ClassLevel(p.character().ClassID())
	return int32(tier)
}

// IsNewbie reports whether the player is a newbie: at most one class
// change made and level 25 or lower, and, with checkLowLevel, level 6 or
// higher.
func (p *Player) IsNewbie(checkLowLevel bool) bool {
	c := p.character()
	tier, _ := player.ClassLevel(c.ClassID())
	level := c.Level()
	if tier > 1 || level > 25 {
		return false
	}
	return !checkLowLevel || level >= 6
}

// CursedWeaponEquipped reports whether the player wields a cursed weapon.
func (p *Player) CursedWeaponEquipped() bool { return p.character().CursedWeaponEquipped() }

// HasAtLeastOneItem reports whether the player's inventory holds an
// instance of any of itemIDs.
func (p *Player) HasAtLeastOneItem(itemIDs ...int32) bool {
	for _, id := range itemIDs {
		if p.HasItem(id) {
			return true
		}
	}
	return false
}

// TeleportTo moves the player to at, up to offset away on each axis. From
// a hook running on the player's own queue (its talk, quest window or
// quest event, its item use, a timer whose home queue is the player's,
// After, and the tutorial events its own requests, entry, sit request,
// store opening and pickup raise) the teleport runs inside the call: its
// packets go out before what the rest of the hook sends, and the rest of
// the hook reads the new position. From any other queue (an NPC's hook,
// another player's, the death hook, the tutorial events a death, a
// level-up or an HP loss raise) it runs on the player's own queue: after the
// calling task on a single loop, possibly beside it on a pool, so the rest of
// the hook may still read the old position. The player is gone from its
// surroundings inside the call either way: every hostile around it has
// forgotten its hate and damage, no one around knows it any more or finds it
// in a scan, and what they broadcast no longer reaches it, so the asking
// NPC's AI cycle drops its desires on the player and takes up nothing
// against it.
//
// A move refused because the player's own teleport is still landing is
// made once it lands: what the script took or set for the move stays
// paid for.
func (p *Player) TeleportTo(at Place, offset int) {
	loc := at.loc()
	c := p.character()
	c.ForceTeleport(loc.X, loc.Y, loc.Z, offset, c.OnOwnQueue())
}

// sweep is TeleportTo for a move a script makes to every player it finds
// standing somewhere. One refused while the player's own teleport is still
// landing is dropped: that player is arriving there, not one the sweep
// meant to move.
func (p *Player) sweep(at Place, offset int) {
	loc := at.loc()
	c := p.character()
	if c.OnOwnQueue() {
		c.TeleportOnQueue(loc.X, loc.Y, loc.Z, offset)
		return
	}
	c.TeleportTo(loc.X, loc.Y, loc.Z, offset)
}

// After runs fn on the player's queue once d has passed, as a hook on that
// queue. Nothing runs for a player leaving the world: its queue drops what
// is still pending.
func (p *Player) After(d time.Duration, fn func()) {
	pl, ok := p.combatant().(timerPlayer)
	if !ok || pl.Detaching() {
		return
	}
	if h, ok := pl.(player.CharacterHolder); ok {
		c, inner := h.PlayerCharacter(), fn
		fn = func() { c.RunOnOwnQueue(inner) }
	}
	pl.Queue().After(max(d, 0), fn)
}

// CallSkill makes caster use ref on target: everyone watching caster sees
// the cast, and the skill's effects land on target with no cast time, cost,
// reuse or target check. From a hook on caster's own queue (as for
// TeleportTo of Player) the cast runs inside the call: its packets go out
// before what the rest of the hook sends, and the rest of the hook reads the
// state after it. From any other queue it runs on caster's own queue once
// the calling task is done, and the rest of the hook still reads the state
// from before the cast.
func (s *Script) CallSkill(caster, target *Player, ref skill.Ref) {
	caster.character().CallSkill(target.ObjectID(), ref)
}
