package npc

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// Dead reports whether the NPC has died. A corpse stays dead once it
// decays: a respawn is a new NPC.
func (f *Folk) Dead() bool {
	f.vitalsMu.Lock()
	defer f.vitalsMu.Unlock()
	return f.dead
}

// Decayed reports whether the NPC has left the world for good: its corpse
// decayed or it was deleted.
func (f *Folk) Decayed() bool {
	f.vitalsMu.Lock()
	defer f.vitalsMu.Unlock()
	return f.decayed
}

// die runs the NPC's death once and reports whether this call ran it: its
// HP drops to zero, observers see the empty health bar, its walk, swing and
// cast stop and its desires drop, every effect that does not last through
// death ends, observers see it die and leave its attack stance, it idles
// (deathIdle), and its corpse is registered for decay after the template
// corpse time. A
// civilian NPC pays no reward. Its dying script hooks are scheduled, then
// its party is told, then its clan members in range. A siege headquarters
// then leaves its clan, which takes it out of the world.
func (f *Folk) die(killer attackable.Combatant) bool {
	f.vitalsMu.Lock()
	if f.dead {
		f.vitalsMu.Unlock()
		return false
	}
	f.hp = 0
	f.dead = true
	f.vitalsMu.Unlock()
	f.aiSleep.sleep()

	f.BroadcastStatus()
	f.stopMoving()
	f.stopAttack()
	f.AbortCast()
	f.effects.StopAllExceptThoseThatLastThroughDeath()
	f.BroadcastStatus()
	f.emit(event.Died{})
	if f.motion != nil && f.motion.cfg.Control != nil {
		// The route walker releases a dead NPC from its route.
		f.motion.cfg.Control.Emit(event.Died{})
	}
	f.deathIdle()
	f.scheduleDecay()
	f.raiseDying(killer)
	partyDied(f.scripts, f)
	raiseClanDied(f.scripts, f.world, f, killer)
	if f.SiegeFlag() {
		f.headquartersDied()
	}
	return true
}

// deathIdle is the idle a death leaves the NPC in, run by die on its own
// goroutine with brain not held: its walk, swing and cast are already
// stopped, so it switches to its walk stance and opens the no-desire point,
// once. A clan hall manager runs its own idle instead (thinkIdle).
func (f *Folk) deathIdle() {
	if f.ClanHallManager() {
		f.hallManagerIdle()
		return
	}
	f.forceWalkStance()
	f.AtHookPoint(ai.HookNoDesire)
}

// scheduleDecay registers the NPC's corpse with the decay task for the
// template corpse time.
func (f *Folk) scheduleDecay() {
	if f.decay == nil {
		return
	}
	deadline := f.decay.Add(f, f.CorpseTime())
	f.vitalsMu.Lock()
	if !f.decayed {
		f.corpseDeadline = deadline
	}
	f.vitalsMu.Unlock()
}

// HasCorpse reports whether the NPC is a corpse awaiting its decay.
func (f *Folk) HasCorpse() bool {
	f.vitalsMu.Lock()
	defer f.vitalsMu.Unlock()
	return f.dead && !f.decayed && !f.corpseDeadline.IsZero()
}

// CorpseDeadline returns when the NPC's corpse decays, if one is
// registered.
func (f *Folk) CorpseDeadline() (time.Time, bool) {
	f.vitalsMu.Lock()
	defer f.vitalsMu.Unlock()
	return f.corpseDeadline, !f.corpseDeadline.IsZero()
}

// CorpseLeft returns how long until the NPC's corpse decays, on the clock
// of its queue, if a decay is registered.
func (f *Folk) CorpseLeft() (time.Duration, bool) {
	deadline, ok := f.CorpseDeadline()
	if !ok {
		return 0, false
	}
	return deadline.Sub(sim.ClockNow(f.Queue())), true
}

// CorpseTime returns how long the template's corpse stays.
func (f *Folk) CorpseTime() time.Duration {
	return time.Duration(f.Instance.Template.CorpseTime) * time.Second
}

// Decay removes the NPC's corpse from the world, ends every effect it still
// holds and runs respawn, if any, then closes its queue. Its decayed script
// hooks run first, while it is still in the world. It runs once; a
// repeat call reports false. worldState may be nil when the NPC was never
// placed.
func (f *Folk) Decay(worldState *world.State, respawn func()) bool {
	return f.DecayWithRespawn(worldState, func(int32) func() { return respawn })
}

// DecayWithRespawn is Decay with the respawn hook resolved by respawnFor,
// called with this NPC's object id only once this call has won the decay
// and before its decayed hooks run. Of several concurrent decays, only the
// winner claims the spawn's respawn, so it is armed exactly once.
// respawnFor may be nil.
func (f *Folk) DecayWithRespawn(worldState *world.State, respawnFor func(id int32) func()) bool {
	if !f.markDecayed() {
		return false
	}
	f.aiSleep.sleep()
	var respawn func()
	if respawnFor != nil {
		respawn = respawnFor(f.ObjectID())
	}
	f.raiseDecayed()
	f.leaveWorld(worldState, respawn)
	return true
}

// Hide takes this NPC out of the world without a decay: it leaves its zones
// and the players around it see it go. Unlike a decay, no decayed hook runs
// and nothing respawns it. The hidden NPC takes no more work: its effects
// end, its queue closes and its behavior timers stop, with no hook. It
// reports whether this call hid it; an NPC already decayed or hidden is left
// as it is.
func (f *Folk) Hide(worldState *world.State) bool {
	if !f.markDecayed() {
		return false
	}
	f.aiSleep.sleep()
	if f.scripts != nil {
		f.scripts.FolkHidden(f)
	}
	f.leaveWorld(worldState, nil)
	return true
}

// markDecayed marks this NPC decayed, and dead, and reports whether this
// call did: of several concurrent decays, only one wins.
func (f *Folk) markDecayed() bool {
	f.vitalsMu.Lock()
	defer f.vitalsMu.Unlock()
	if f.decayed {
		return false
	}
	f.decayed, f.dead = true, true
	f.corpseDeadline = time.Time{}
	return true
}

// leaveWorld takes this decayed NPC out of the world, then runs respawn
// when it is not nil, and closes its queue.
func (f *Folk) leaveWorld(worldState *world.State, respawn func()) {
	// The NPC leaves its zones while its observers still know it.
	f.zones.leave()
	if worldState != nil {
		worldState.Despawn(f)
	}
	// End what outlived the death strip after the world removal, so nobody
	// sees it go; Untrack keeps a straggler tick from tracking the list
	// again.
	f.effects.StopAll()
	f.effects.Untrack()
	if respawn != nil {
		respawn()
	}
	// A respawn is a new NPC on a new queue; this one takes no more work.
	if f.queue != nil {
		f.queue.Close()
	}
}

// DeleteMe takes the NPC out of the world on its own queue, leaving no
// corpse; see DeleteNow.
func (f *Folk) DeleteMe() {
	f.Queue().Post(f.DeleteNow)
}

// DeleteNow takes the NPC out of the world at once, leaving no corpse, on
// the calling goroutine, and answers its spawn as for a decayed corpse: it
// is out of the world when it returns. It does not wait for a task this
// NPC's queue is running; see the package doc for what keeps that task from
// acting.
func (f *Folk) DeleteNow() {
	if f.remover != nil {
		f.remover.RemoveFolk(f)
		return
	}
	f.Decay(f.world, nil)
}
