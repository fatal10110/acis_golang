package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// askSummonTeleport has actor teleport to where j lands (move.Land), for a
// script on any queue. The teleport runs on actor's own queue; what must not
// wait for it is done inside the call, as leaveAhead does for a player:
// hostiles around actor forget their threat, so that what the asking hook
// adds next is kept, and only those around the landing know actor. An actor
// in a teleport already, or gone from the world, has left those
// surroundings; should its queue still make this one, the jump drops the
// threat itself.
func (l *GameClientLink) askSummonTeleport(actor *summon.Actor, j location.Jump) {
	q := actor.Queue()
	if q == nil || l.world == nil || !actor.Spawned() {
		return
	}
	target := l.landing(j, l.inWater)
	arrive := func() {}
	forgotten := !actor.Teleporting()
	if forgotten {
		arrive = l.world.DepartTo(actor, target.X, target.Y)
		npc.DropThreatAround(l.world, actor)
	}
	if !q.Post(func() {
		defer arrive()
		l.teleportSummon(actor, target, forgotten)
	}) {
		arrive()
	}
}

// teleportSummon is a script's ordinary teleport of actor to target, on its
// queue: the summon stops what it was doing and drops its target, its
// observers see the jump with its fade, it leaves the world grid and
// re-enters it at target, follows its owner again, and the NPCs around the
// landing that see it notice it. A summon in a teleport already, or gone
// from the world, is left as it is. forgotten is jumpSummon's.
func (l *GameClientLink) teleportSummon(actor *summon.Actor, target location.Location, forgotten bool) {
	if l.world == nil || !actor.Spawned() {
		return
	}
	owner, _ := l.currentSummonOwner(actor)
	if l.jumpSummon(owner, actor, target, forgotten) {
		npc.ForceSeeCreature(l.world, actor)
	}
}

// jumpSummon moves actor to destination in a teleport, its own or the one
// that follows its owner's, and reports whether it landed; owner, nil when
// gone, is shown its crest on landing. A summon in a teleport already is
// left to it. The summon is marked teleporting until it is back on the
// grid, before it enters the zones there and acts again. forgotten tells
// that the hostiles around it dropped their threat when the jump was asked:
// what they hold now came after it and stays.
func (l *GameClientLink) jumpSummon(owner *livePlayer, actor *summon.Actor, destination location.Location, forgotten bool) bool {
	if !actor.SetTeleporting(true) {
		return false
	}
	// The summon leaves the zones around its old position before the jump
	// and enters those at the destination once it has landed.
	actor.LeaveZones()
	// Leaving its zones takes a siege summon off its battlefield, so its
	// jump dismisses it wherever it lands, and its owner hears it vanished.
	vanishes := actor.OffBattlefield()
	actor.AbortForTeleport()
	// The summon's jump is a teleport of its own: hostiles around its old
	// position forget it too.
	if !forgotten {
		npc.DropThreatAround(l.world, actor)
	}
	l.broadcastSummonFrame(actor, serverpackets.FrameTeleportToLocation(actor.ObjectID(), destination, false))
	if vanishes {
		// Dismissed before it lands: nobody at its landing point, its owner
		// included, is ever shown it there. A corpse cannot be dismissed,
		// so it only leaves the grid; its owner is told it vanished all
		// the same. The dismissal its battlefield exit posted then finds it
		// gone.
		if actor.Dead() {
			l.world.Leave(actor)
		}
		actor.SetTeleporting(false)
		actor.Vanish()
		return false
	}
	actor.Move().SetPosition(destination)
	_ = l.world.Teleport(actor, destination.X, destination.Y, destination.Z)
	actor.SetTeleporting(false)
	actor.EnterZones()
	actor.OnTeleported()
	l.showSummonCrestToOwner(owner, actor)
	return true
}
