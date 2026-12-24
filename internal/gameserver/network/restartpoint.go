package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/restartpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// restartTeleportOffset is the random scatter radius applied to a restart
// destination, matching the fixed offset the client-visible restart flow
// uses.
const restartTeleportOffset = 20

// restartLivePlayer handles a dead player's restart-point selection: it
// resolves the destination the request type names, takes the player out of
// any Seven Signs dungeon, revives it (a clan hall restart first restoring
// the experience its hall's restore-exp function gives back), and teleports
// it there. A selection the player may not use is ignored,
// leaving the player dead on the death screen.
//
// A dead attacker of the siege in progress where it lies waits out the
// attacker respawn delay first; the restart then resolves as the player
// stands when the wait ends.
//
// A dead observer stops watching first and goes back to where it left to
// watch; the restart resolves from there once it has landed (#4953). A
// request made while that one waits is dropped, as it would revive the
// player where the jump back lands.
func (l *GameClientLink) restartLivePlayer(live *livePlayer, req clientpackets.RequestRestartPoint) {
	if live == nil {
		return
	}
	// A request while playing dead, a corpse still getting up out of fake
	// death included, only gets up out of it.
	if live.FakeDead() {
		live.GetUpFromFakeDeath()
		return
	}
	if !live.Dead() || live.observerRestart {
		return
	}
	if live.ObserverMode() {
		saved, _ := live.SavedLocation()
		l.endObservationInPlace(live)
		live.observerRestart = true
		l.forceTeleportLivePlayer(live, saved, 0, nil)
		l.restartOnceLanded(live, req.RequestType)
		return
	}
	l.restartDeadPlayer(live, req.RequestType)
}

// restartOnceLanded restarts live as a request of requestType asks once
// its teleport in flight, if any, has landed. It runs on live's queue.
func (l *GameClientLink) restartOnceLanded(live *livePlayer, requestType int32) {
	sim.AssertOwner(live.Queue())
	live.teleportMu.Lock()
	if live.Teleporting() {
		// Held apart from the forced-teleport cap: at most one restart
		// waits, as live.observerRestart drops any other.
		live.deferredTeleports = append(live.deferredTeleports, func() { l.restartOnceLanded(live, requestType) })
		live.teleportMu.Unlock()
		return
	}
	live.teleportMu.Unlock()
	live.observerRestart = false
	if live.detached() || !live.Dead() {
		return
	}
	l.restartDeadPlayer(live, requestType)
}

// restartDeadPlayer restarts the dead live as a request of requestType
// asks, after the siege attacker respawn delay when live attacks the siege
// in progress where it lies.
func (l *GameClientLink) restartDeadPlayer(live *livePlayer, requestType int32) {
	if l.restartPoints().AwaitsRespawn(live.Character) {
		l.delaySiegeRestart(live, requestType)
		return
	}
	l.portDeadPlayer(live, requestType)
}

// delaySiegeRestart runs the restart of requestType once the siege
// attacker respawn delay has passed, on live's queue. Nothing answers the
// request meanwhile: the revive and teleport that end the wait are its
// answer, and the death window stays up until then. A request made while
// one is already waiting is dropped: the waiting one restarts the player,
// and a second one would only teleport the player again once revived. The
// wait ends with nothing done when the player was revived meanwhile or has
// left the world.
func (l *GameClientLink) delaySiegeRestart(live *livePlayer, requestType int32) {
	sim.AssertOwner(live.Queue())
	if live.siegeRestart != nil {
		return
	}
	live.siegeRestart = live.after(l.sieges.AttackerRespawn(), func() {
		live.siegeRestart = nil
		if live.detached() || !live.Dead() {
			return
		}
		l.portDeadPlayer(live, requestType)
	})
}

// portDeadPlayer restarts the dead live as a request of requestType asks.
// It runs on live's queue.
func (l *GameClientLink) portDeadPlayer(live *livePlayer, requestType int32) {
	kind, allowed := restartpoint.Select(live.accessLevel(), live.Jailed(), live.FestivalParticipant(), restartpoint.Type(requestType))
	if !allowed {
		return
	}
	points := l.restartPoints()
	dest, outcome := points.Resolve(live.Character, kind)
	switch outcome {
	case restartpoint.Refused:
		return
	case restartpoint.NoPoint:
		// This is a data-loading gap (no restart-point table loaded at
		// all), not a normal rejection: the nearest-town lookup has nothing
		// to return, and nothing downstream handles that safely.
		// With no destination and nothing sent, the dead player is stranded
		// on the death screen; ActionFailed is the minimum that lets the
		// client dismiss the pending death action so the player isn't
		// stuck, while the warn still surfaces the missing data.
		l.log.Warn().Int32("object_id", live.ObjectID()).Msg("game client: no restart point resolved")
		live.SendFrame(serverpackets.FrameActionFailed())
		return
	}

	live.SetIn7sDungeon(false)
	if restore := points.RestoredExp(live.Character, kind); restore > 0 {
		live.ReviveRestoringExp(float64(restore))
	} else {
		live.Revive()
	}
	l.teleportLivePlayer(live, dest, restartTeleportOffset)
}

// teleportLivePlayer relocates live to a scattered point near target, snapped
// to ground height unless live is flying or the point is inside water,
// cancelling any attack, cast or move in progress and resetting the
// selection while keeping the attack stance. It broadcasts the
// discontinuous-position packet to live's own session and every observer,
// then takes live off the grid: it exits every
// zone around the old position, everything around the old position forgets
// live and live forgets it, even what the destination still sees. live
// rejoins the grid and enters the destination's zones once its client
// reports it appeared (completeLivePlayerTeleport). A player lingering after
// its connection dropped has no client to report it, so it lands at once,
// before the enchant, trade and boat cancels. The caller runs on live's queue.
// A teleport asked while live's own is still landing is dropped.
func (l *GameClientLink) teleportLivePlayer(live *livePlayer, target location.Location, randomOffset int) {
	l.jumpOrDefer(live, target, randomOffset, nil)
}

// maxDeferredTeleports bounds the forced teleports held for one landing; a
// client holding its landing back cannot pile up more. A jail or release
// move is held apart and never counts against it.
const maxDeferredTeleports = 8

// forceTeleportLivePlayer is teleportLivePlayer for a move live may not
// slip past by being mid-teleport: refused while live's own teleport is
// still landing, it is made once that landing completes, provided still
// (nil for always) holds then. Moves refused so are retried in the order
// they were asked, each re-checking its own condition, so a later one
// that undoes an earlier one wins. The caller runs on live's queue.
func (l *GameClientLink) forceTeleportLivePlayer(live *livePlayer, target location.Location, randomOffset int, still func() bool) {
	l.retryAfterLanding(live, target, randomOffset, still, func(retry func()) {
		if len(live.deferredTeleports) < maxDeferredTeleports {
			live.deferredTeleports = append(live.deferredTeleports, retry)
		}
	})
}

// atLarge is the condition of a move made once live's own teleport lands
// that yields to a jail term or an Olympiad match begun meanwhile.
func atLarge(live *livePlayer) func() bool {
	return func() bool { return !live.Jailed() && !live.OlympiadMode() }
}

// punishTeleportLivePlayer is forceTeleportLivePlayer for a jail or release
// move. Held, it takes the one place kept for such a move, replacing the
// one held there before, whose condition the newer one's supersedes, so
// that no number of other held moves crowds it out; it is made before them
// once live lands.
func (l *GameClientLink) punishTeleportLivePlayer(live *livePlayer, target location.Location, randomOffset int, still func() bool) {
	l.retryAfterLanding(live, target, randomOffset, still, func(retry func()) {
		live.deferredPunishTeleport = retry
	})
}

// retryAfterLanding teleports live to target, or, refused while live's own
// teleport lands, has hold keep a retry for that landing, under live's
// teleport lock. The retry jumps when still (nil for always) holds then,
// and is held again when refused once more.
func (l *GameClientLink) retryAfterLanding(live *livePlayer, target location.Location, randomOffset int, still func() bool, hold func(retry func())) {
	var retry func()
	retry = func() {
		if still == nil || still() {
			l.jumpOrDefer(live, target, randomOffset, func() { hold(retry) })
		}
	}
	l.jumpOrDefer(live, target, randomOffset, func() { hold(retry) })
}

// jumpOrDefer is teleportLivePlayer, calling hold, nil for none, under
// live's teleport lock when live is still teleporting.
func (l *GameClientLink) jumpOrDefer(live *livePlayer, target location.Location, randomOffset int, hold func()) {
	live.teleportMu.Lock()
	locked := true
	defer func() {
		if locked {
			live.teleportMu.Unlock()
		}
	}()
	if !l.relocateLivePlayer(live, target, randomOffset) {
		if hold != nil {
			hold()
		}
		return
	}
	if live.clientDetached() && !live.detached() {
		landed, followed := l.landTeleportedPlayer(live)
		live.endAskedMove()
		// The NPCs around the landing point notice the summon that followed
		// and live itself with the teleport lock released: their
		// see-creature hooks may teleport live again.
		live.teleportMu.Unlock()
		locked = false
		if landed {
			l.tellLandingOnlookers(live, followed)
		}
		live.teleportMu.Lock()
		locked = true
	}
	// A completed teleport drops the scroll-of-enchant selection, then ends
	// any open trade for both sides, naming the one who moved, then takes
	// a passenger off its boat.
	l.cancelActiveEnchant(live)
	l.cancelActiveTrade(live)
	l.leaveBoat(live)
}

// moveOnOwnQueue makes live's teleport or recall, on live's queue: inside the
// call when the caller runs there (owned), else posted behind the part that
// cannot wait for it (leaveAhead). to is where it goes, nil for not known
// yet. The mark leaveAhead sets ends as soon as the move has taken live off
// the grid (relocateLivePlayer), or, for a live that lands inside it, has put
// it back on (jumpOrDefer), or once it is refused, held for live's own
// landing, or dropped because live is leaving the world.
func (l *GameClientLink) moveOnOwnQueue(live *livePlayer, owned bool, to *location.Location, move func()) {
	if owned {
		move()
		return
	}
	arrive := l.leaveAhead(live, to)
	if !postLive(live, func() {
		if arrive != nil {
			defer arrive()
		}
		if live.detached() {
			return
		}
		live.arrive = arrive
		defer live.endAskedMove()
		move()
	}) && arrive != nil {
		arrive()
	}
}

// leaveAhead is the part of live's teleport or recall made inside a call from
// another queue that asks it (an NPC's hook pulling live). The move itself
// runs on live's own queue, but every hostile around live forgets its threat
// and everyone around stops knowing live at once, so the rest of the asking
// hook, and of the NPC's AI cycle around it, sees live gone and sends it
// nothing more by broadcast, and the hate that hook adds next is kept. A live
// lingering without a client lands inside its teleport, so those around its
// destination, to, know it from here on. A live still landing or leaving the
// world is skipped, and arrive is nil: it has already left those
// surroundings, or it never moves. The mark, the threat tables and the world
// grid are safe to touch from any queue. The caller calls arrive once the
// move has been made or given up.
func (l *GameClientLink) leaveAhead(live *livePlayer, to *location.Location) (arrive func()) {
	if l.world == nil || live.Teleporting() || live.detached() {
		return nil
	}
	if to != nil && live.clientDetached() {
		arrive = l.world.DepartTo(live, to.X, to.Y)
	} else {
		arrive = l.world.Depart(live)
	}
	npc.DropThreatAround(l.world, live)
	return arrive
}

// relocateLivePlayer is teleportLivePlayer up to the position update, under
// live's teleport lock. It reports whether live was not already teleporting.
func (l *GameClientLink) relocateLivePlayer(live *livePlayer, target location.Location, randomOffset int) bool {
	if !live.SetTeleporting(true) {
		return false
	}
	// Fusion channels targeting live are left alone here: fusion has no
	// teleport hook, only death/class-change/logout/party abort triggers.
	// An out-of-range/LOS teleport is instead caught within ≤1s by the
	// existing fixed-rate FusionChannelValid recheck.
	// live.abortAll(true) already reaches the cast controller (it calls
	// p.cast.Stop()), so a second StopCast() here would hit the same
	// Controller instance twice — castController wires live.Character's
	// cast controller to the identical *actorcast.Controller stored in
	// live.cast — and double the unconditional action-failed ack
	// (controller.go's stopInternal fires onStopAck on every call
	// regardless of whether a cast was in flight).
	//
	// The attack stance survives the teleport: no AutoAttackStop here, the
	// stance ends on its own expiry.
	live.abortAll(true)
	// Every hostile around the old position forgets live, dropping its
	// threat even when the destination is still in that hostile's sight. For
	// a move another queue asked, they did inside its call (leaveAhead): what
	// they hold now came after it and stays.
	if live.arrive == nil {
		npc.DropThreatAround(l.world, live)
	}
	target = move.RandomNearbyLocation(l.geo, target, randomOffset, func(at location.Location) bool {
		return live.Flying() || l.inWater(at)
	})
	// Off the grid the heading falls back to the saved one; keep the live
	// facing across the jump.
	heading := live.CurrentHeading()
	l.broadcastLiveFrame(live, func() wire.Frame {
		return serverpackets.FrameTeleportToLocation(live.ObjectID(), target, false)
	})
	// Zone exits come first: a water exit's appearance update still reaches
	// the old neighborhood.
	l.leaveZones(live)
	if l.world != nil {
		// The abort already reset the selection. One made since is
		// forgotten with the old neighborhood, while it still sees live so
		// its observers get the TargetUnselected too; live never knows
		// itself, so a self-selection is not forgotten here.
		if selected := live.Target(); selected != nil && selected.ObjectID() != live.ObjectID() && world.Knows(live, selected) {
			live.forgetTarget(selected)
		}
		// Without a client live lands inside this call (jumpOrDefer): it is
		// known around the point drawn until it is back on the grid there,
		// so that no hostile drops what it added since the call in between.
		lands := live.clientDetached()
		if lands && live.arrive != nil {
			landed := l.world.DepartTo(live, target.X, target.Y)
			live.endAskedMove()
			live.arrive = landed
		}
		l.world.Leave(live)
		if !lands {
			live.endAskedMove()
		}
	}
	// Off the grid the player is in no water, so the breath countdown stops
	// here, after the old neighborhood is forgotten.
	if l.water != nil {
		l.water.Remove(live)
	}
	if live.zoneActor != nil {
		live.zoneActor.sendCurrentCompass()
	}
	l.updateLivePlayerPosition(live, target, heading)
	return true
}

// endAskedMove ends the departure mark of the move p's queue is making for
// another queue, if any. It runs on that queue.
func (p *livePlayer) endAskedMove() {
	if p.arrive != nil {
		p.arrive()
		p.arrive = nil
	}
}

// tellLandingOnlookers has the NPCs around a lingering player's landing
// point run their see-creature hooks (npc.ForceSeeCreature) for the summon
// that followed it, nil for none, then for the player.
func (l *GameClientLink) tellLandingOnlookers(live *livePlayer, followed *summon.Actor) {
	if followed != nil {
		npc.ForceSeeCreature(l.world, followed)
	}
	npc.ForceSeeCreature(l.world, live)
}

// inWater reports whether at lies inside a water zone, where a creature
// swims at its own height instead of standing on the ground below.
func (l *GameClientLink) inWater(at location.Location) bool {
	if l.zones == nil {
		return false
	}
	_, ok := zone.FindAt[*zone.Water](l.zones, at.X, at.Y, at.Z)
	return ok
}

// completeLivePlayerTeleport lands live once its client reports it appeared:
// live rejoins the grid and its zones, and its summon jumps to it.
//
// A summon that followed live tells the NPCs around its landing point about
// itself (npc.ForceSeeCreature) once the teleport lock is released, as its
// see-creature hooks may teleport live again. live's own landing tells
// nobody: the see-creature re-fire runs before an Appearing gives a
// player its region back.
//
// It returns the forced teleports refused while live was landing
// (forceTeleportLivePlayer), for the caller to run on live's queue once it
// has answered the landing.
func (l *GameClientLink) completeLivePlayerTeleport(live *livePlayer) []func() {
	if live == nil {
		return nil
	}
	followed, deferred := l.landLivePlayer(live)
	if followed != nil {
		npc.ForceSeeCreature(l.world, followed)
	}
	return deferred
}

// landLivePlayer is completeLivePlayerTeleport under live's teleport lock.
// It returns the summon that jumped to live, nil for none, and, when live
// was teleporting and landed, the forced teleports held for that landing.
func (l *GameClientLink) landLivePlayer(live *livePlayer) (*summon.Actor, []func()) {
	live.teleportMu.Lock()
	defer live.teleportMu.Unlock()
	landed, followed := l.landTeleportedPlayer(live)
	if !landed {
		return nil, nil
	}
	deferred := live.deferredTeleports
	if punish := live.deferredPunishTeleport; punish != nil {
		deferred = append([]func(){punish}, deferred...)
	}
	live.deferredTeleports, live.deferredPunishTeleport = nil, nil
	return followed, deferred
}

// landTeleportedPlayer is landLivePlayer with live's teleport lock held.
func (l *GameClientLink) landTeleportedPlayer(live *livePlayer) (bool, *summon.Actor) {
	if !live.SetTeleporting(false) {
		return false, nil
	}
	if l.world != nil {
		l.world.Rejoin(live)
	}
	l.rejoinZones(live)
	l.activateSpawnProtection(live)
	closeStoreOnTeleport(live)
	if l.world == nil {
		return true, nil
	}
	active, ok := l.world.Summon(live.ObjectID())
	if !ok {
		return true, nil
	}
	actor, ok := active.(*summon.Actor)
	if !ok {
		return true, nil
	}
	if !l.jumpSummon(live, actor, live.CurrentLocation(), false) {
		return true, nil
	}
	return true, actor
}
