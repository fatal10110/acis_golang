package network

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	skillhandler "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attack"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// summonSink maps one live summon's events to packets and follow-up actions.
type summonSink struct {
	link  *GameClientLink
	actor *summon.Actor
	// brain and move are the summon's AI loop and movement controller its
	// attack and arrival events re-evaluate; move is nil without geodata.
	brain *ai.Summon
	move  *move.Controller
	// attack and cast are the summon's attack and cast controllers, whose
	// timers run on the summon's queue: a pet corpse handed back to its
	// owner's new session moves them there (relinkToOwner).
	attack *attack.Controller
	cast   *actorcast.Controller
	// corpseQueue is the queue a corpse its owner left behind has of its
	// own, until the corpse leaves the world or its owner comes back for it.
	corpseQueue atomic.Pointer[sim.Queue]
	// cleanupMu guards cleanup and despawned. Registration runs on the
	// owner's queue while the summon can already be driven to Despawned
	// from another actor's queue (a hostile Erase, a signet), so the two
	// sides must not race: onDespawn runs fn immediately when the summon
	// has already left the world, which is what keeps a registration that
	// lost that race from leaking.
	cleanupMu sync.Mutex
	cleanup   []func()
	despawned bool
}

// onDespawn registers fn as runtime cleanup that runs exactly once when the
// summon leaves the world, or immediately when it already has. Register a
// cleanup only after the resource it releases exists, so that the immediate
// path cannot run before the thing it undoes.
func (s *summonSink) onDespawn(fn func()) {
	if fn == nil {
		return
	}
	s.cleanupMu.Lock()
	if s.despawned {
		s.cleanupMu.Unlock()
		fn()
		return
	}
	s.cleanup = append(s.cleanup, fn)
	s.cleanupMu.Unlock()
}

// runDespawn releases every registered cleanup, in registration order, and
// marks the summon despawned so later registrations release themselves.
//
// Each cleanup runs under its own recover. The sink is already marked
// despawned by the time any of them runs, so a panic escaping one would
// strand every cleanup after it with no way to ask again: a later
// event.Despawned returns at the guard above, and only newly registered
// cleanups would still fire. The queue worker recovers and keeps going
// (sim/pool.go), so that would surface as nothing at all -- the AI-task
// registration this type exists to hand back would simply never come back.
// Isolating each one keeps a failing cleanup from taking the rest with it,
// and logs the failure rather than dropping it silently.
func (s *summonSink) runDespawn() {
	s.cleanupMu.Lock()
	if s.despawned {
		s.cleanupMu.Unlock()
		return
	}
	s.despawned = true
	pending := s.cleanup
	s.cleanup = nil
	s.cleanupMu.Unlock()
	for _, fn := range pending {
		s.runCleanup(fn)
	}
}

// runCleanup runs one cleanup, recovering and logging a panic so the
// cleanups after it still run.
func (s *summonSink) runCleanup(fn func()) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if s.link == nil {
			return
		}
		event := s.link.log.Error().Interface("panic", r)
		if s.actor != nil {
			event = event.Int32("summon_id", s.actor.ObjectID())
		}
		event.Msg("summon: recovered panic in despawn cleanup")
	}()
	fn()
}

// Emit maps ev to its packets. Each arm keeps the send order its packets
// reach clients in; every event type belongs to exactly one group.
func (s *summonSink) Emit(ev event.Event) {
	_ = s.emitMotion(ev) || s.emitCombat(ev) || s.emitStatus(ev) || s.emitLifecycle(ev)
}

// emitMotion maps the summon's movement, turning, teleport and social
// animation events. It reports whether ev was one of them.
func (s *summonSink) emitMotion(ev event.Event) bool {
	l, actor := s.link, s.actor
	frames := serverpackets.NpcFrameBuilder{}
	switch e := ev.(type) {
	case event.Move:
		l.broadcastSummon(actor, func() wire.Frame { return frames.Move(actor.ObjectID(), e) })
	case event.MoveDebugStart, event.MoveDebugStep, event.PathDebug:
		drawMoveDebug(l.world, actor, ev)
	case event.MoveToPawn:
		l.broadcastSummon(actor, func() wire.Frame {
			return frames.MoveToPawn(actor.ObjectID(), e.TargetID, e.Distance, e.Origin)
		})
	case event.Stopped:
		x, y, z := actor.Position()
		l.broadcastSummon(actor, func() wire.Frame {
			return frames.Stop(actor.ObjectID(), location.Location{X: x, Y: y, Z: z}, actor.Heading())
		})
	case event.Flight:
		x, y, z := actor.Position()
		at := location.Location{X: x, Y: y, Z: z}
		l.broadcastSummon(actor, func() wire.Frame { return frames.FlyTo(actor.ObjectID(), e.Dest, at, e.Flight) })
	case event.PositionCorrected:
		x, y, z := actor.Position()
		at, heading := location.Location{X: x, Y: y, Z: z}, actor.Heading()
		l.broadcastSummon(actor, func() wire.Frame { return frames.ValidateLocation(actor.ObjectID(), at, heading) })
	case event.ForcedTurn:
		start, stop := forcedTurnFrames(actor.ObjectID(), e)
		l.broadcastSummon(actor, start)
		l.broadcastSummon(actor, stop)
	case event.SocialAction:
		l.broadcastSummon(actor, func() wire.Frame { return frames.SocialAction(actor.ObjectID(), e.ID) })
	case event.MoveTypeChanged:
		swimming := actor.InsideZone(zone.FlagWater)
		l.broadcastSummon(actor, func() wire.Frame {
			return serverpackets.FrameChangeMoveType(actor.ObjectID(), e.Running, swimming)
		})
	case event.Arrived:
		actor.SyncPosition(s.move.Position())
		// A move's end revalidates the zones at once.
		actor.SettleZones()
		if s.brain.Arrived() {
			actor.TryToIdle()
			return true
		}
		s.brain.Think()
	case event.MoveBlocked:
		s.move.BroadcastBlockedCorrection()
	case event.InstantTeleportRequested:
		// A script asks it from any queue: the jump runs on the summon's
		// own queue, as a player's does.
		j := e.Jump
		if q := actor.Queue(); q != nil {
			q.Post(func() { l.instantTeleportSummon(actor, j) })
		}
	case event.SummonTeleportRequested:
		// A script asks it from any queue: the teleport runs on the
		// summon's own queue.
		j := e.Jump
		if q := actor.Queue(); q != nil {
			q.Post(func() { l.teleportSummon(actor, j) })
		}
	default:
		return false
	}
	return true
}

// emitCombat maps the summon's attack and cast events and the combat
// messages its owner reads. It reports whether ev was one of them.
func (s *summonSink) emitCombat(ev event.Event) bool {
	l, actor := s.link, s.actor
	frames := serverpackets.NpcFrameBuilder{}
	switch e := ev.(type) {
	case event.Attack:
		l.broadcastSummon(actor, func() wire.Frame { return frames.Attack(e) })
	case event.MagicSkillUse:
		l.broadcastSummon(actor, func() wire.Frame {
			return frames.SkillUse(e.CasterID, e.CasterAt, e.TargetID, e.TargetAt, e.SkillID, e.Level, e.HitTime, e.ReuseDelay, false)
		})
	case event.SkillLaunched:
		l.broadcastSummon(actor, func() wire.Frame {
			return frames.SkillLaunched(actor.ObjectID(), e.SkillID, e.Level, e.TargetIDs)
		})
	case event.HitDamageApplied:
		// The hit runs on the owner's queue: a PK kill it just made takes
		// the owner's items off and resets its flag before anything else
		// the hit sends.
		l.settleSummonOwnerPvPChanges(actor)
	case event.HitLanded:
		l.combat.chance.AttackHit(actor, e)
	case event.ShotsRechargeRequested:
		// The summon's work runs on its owner's queue, which owns the
		// owner's inventory and auto-use set.
		if owner, ok := liveSummonOwner(actor); ok {
			l.rechargeBeastShots(owner, actor, e.Physical, e.Magic)
		}
	case event.AttackStanceRequested, event.Attacked:
		l.startSummonAttackStance(actor)
	case event.CastAborted:
		// The cancel animation goes to every observer; the owner reads an
		// interrupt only once the AI has moved on (see CastFinished).
		l.broadcastSummon(actor, func() wire.Frame { return frames.SkillCanceled(actor.ObjectID()) })
	case event.AutoAttackStopped:
		l.broadcastSummonFrame(actor, serverpackets.FrameAutoAttackStop(actor.ObjectID()))
	case event.AttackTargetRefused:
		if owner, ok := l.currentSummonOwner(actor); ok {
			owner.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetIncorrect))
		}
	case event.AttackRefused:
		if owner, ok := l.currentSummonOwner(actor); ok {
			owner.SendFrame(serverpackets.FrameSystemMessage(attackRefusalMessage(e.Reason)))
		}
	case event.Damaged:
		owner, ok := l.currentSummonOwner(actor)
		if !ok {
			return true
		}
		messageID := serverpackets.SystemMessageSummonReceivedS2ByS1
		if actor.IsPet() {
			messageID = serverpackets.SystemMessagePetReceivedS2DamageByS1
		}
		owner.SendFrame(serverpackets.FrameSystemMessageStringNumber(messageID, e.AttackerName, e.Damage))
	case event.HitDealt:
		owner, ok := l.currentSummonOwner(actor)
		if !ok {
			return true
		}
		source := skillhandler.DamageByServitor
		if actor.IsPet() {
			source = skillhandler.DamageByPet
		}
		sendDamageMessage(owner, hitDamage(e, source))
		l.notifyCompetitorDamage(owner, e.TargetID, e.Damage)
	case event.AttackFinished:
		actor.FinishedAttack()
	case event.AttackAborted:
		// A swing stopped at its hit sends the summon idle; its owner is
		// told nothing.
		actor.TryToIdle()
	case event.CastFinished:
		if !e.Interrupted {
			actor.FinishedCasting()
			return true
		}
		// A stopped cast moves the AI on and sends the summon idle; an
		// interrupt then tells the owner, since a summon's own messages
		// reach its owner.
		actor.CastStopped()
		if e.Broken {
			if owner, ok := l.livePlayerByID(actor.OwnerID()); ok {
				owner.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageCastingInterrupted))
			}
		}
	default:
		return false
	}
	return true
}

// emitStatus maps the summon's status, effect, experience, upkeep and
// feeding events. It reports whether ev was one of them.
func (s *summonSink) emitStatus(ev event.Event) bool {
	l, actor := s.link, s.actor
	switch e := ev.(type) {
	case event.StatusChanged:
		l.broadcastSummonStatus(actor)
	case event.HPChanged:
		// A vitals change updates the health bar of the players targeting
		// the summon; the StatusChanged that follows refreshes its owner
		// and observers.
		s.broadcastHP()
	case event.OwnerInfoChanged:
		if e.EffectPass {
			// The effect list's pass ends with its own icon refresh,
			// which follows this window: the icons it clears are not
			// resent here.
			sendSummonPetInfo(actor)
		} else {
			sendSummonInfosToOwner(actor)
		}
	case event.AbnormalEffectChanged:
		l.refreshSummonAbnormalEffect(actor)
	case event.EffectIconsChanged:
		sendSummonPartySpelled(actor)
	case event.ExpGained:
		if owner, ok := l.livePlayerByID(actor.OwnerID()); ok {
			owner.SendFrame(serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessagePetEarnedS1Exp, int32(e.Exp)))
		}
	case event.PetUsedSkill:
		if owner, ok := l.livePlayerByID(actor.OwnerID()); ok {
			owner.SendFrame(serverpackets.FrameSystemMessageSkillName(serverpackets.SystemMessagePetUsesS1, e.SkillID, e.Level))
		}
	case event.LifetimeShown:
		if owner, ok := l.currentSummonOwner(actor); ok {
			owner.SendFrame(serverpackets.FrameSetSummonRemainTime(int32(e.Total), int32(e.Remaining)))
		}
	case event.UpkeepPaid:
		if owner, ok := l.currentSummonOwner(actor); ok {
			sendDestroyedMessage(owner, e.ItemID, e.Count)
		}
	case event.UpkeepShort:
		l.sendSummonOwnerMessage(actor, serverpackets.SystemMessageNotEnoughItems)
	case event.PetFoodDue:
		l.autoFeedPet(actor, e.ObjectID)
	case event.PetHungry:
		message := serverpackets.SystemMessageYourPetIsVeryHungryBeCareful
		if e.Starving {
			message = serverpackets.SystemMessageYourPetIsVeryHungry
		}
		l.sendSummonOwnerMessage(actor, message)
	case event.PetLeavingHungry:
		l.sendSummonOwnerMessage(actor, serverpackets.SystemMessageStarvingPetHasLeft)
	default:
		return false
	}
	return true
}

// emitLifecycle maps the summon's death, revival, decay and departure
// events. It reports whether ev was one of them.
func (s *summonSink) emitLifecycle(ev event.Event) bool {
	l, actor := s.link, s.actor
	frames := serverpackets.NpcFrameBuilder{}
	switch ev.(type) {
	case event.Died:
		// Observers see the summon fall, then its own combat stance end. The
		// stance is its owner's: the owner stays in combat and keeps its own
		// stance icon.
		l.broadcastSummon(actor, func() wire.Frame { return frames.Die(actor.ObjectID(), false) })
		l.broadcastSummonFrame(actor, serverpackets.FrameAutoAttackStop(actor.ObjectID()))
	case event.DeathSettled:
		l.notifyOwnerOfSummonDeath(actor)
		if l.summoning.decay != nil {
			actor.SetCorpseDeadline(l.summoning.decay.Add(actor, actor.DecayDelay()))
		}
	case event.Revived:
		l.broadcastSummon(actor, func() wire.Frame { return serverpackets.FrameRevive(actor.ObjectID()) })
	case event.DecayCanceled:
		if l.summoning.decay != nil {
			l.summoning.decay.Cancel(actor)
		}
	case event.PetCorpseDecayed, event.PetDeserted:
		l.destroyDecayedPet(actor)
	case event.CorpseLeftBehind:
		s.leaveCorpseBehind()
	case event.OwnerRelinked:
		s.relinkToOwner()
	case event.Unsummoning:
		if actor.OwnerLeft() {
			// A corpse its owner left behind has not acted since its row was
			// saved (leaveCorpseBehind); a pet's items are all that is left
			// to settle. One revived since is a living summon leaving the
			// world (a signet's unsummon, a servitor's decay): it stops what
			// it was doing, and a pet's row is saved again first, alive,
			// with its owner's collar lifted to the level it regained.
			// Either way its effects end, with no owner to show them to.
			alive := !actor.Dead()
			if alive && s.brain != nil {
				s.runCleanup(s.brain.AbortAll)
			}
			s.runCleanup(actor.EffectList().StopAll)
			if alive && actor.IsPet() {
				s.runCleanup(func() {
					l.savePet(actor, nil)
					l.liftLeftPetCollar(actor)
				})
			}
			s.runCleanup(func() { l.settleLeftCorpseItems(actor) })
			return true
		}
		// Recovered like a despawn cleanup: this runs inside the summon's
		// one-time despawn, so a panic escaping it would leave the summon in
		// the world with no second despawn to take it out. The abort comes
		// first, so a stop broadcast still reaches observers and a cast or
		// attack in flight cannot land from a summon that is leaving. A pet's
		// items go back before its effects end, and its row is saved after
		// they ended; the owner sees the icons cleared before PetDelete.
		if s.brain != nil {
			s.runCleanup(s.brain.AbortAll)
		}
		s.runCleanup(func() { l.returnPetItems(actor) })
		s.runCleanup(actor.StopAllEffects)
		s.runCleanup(func() { l.storeDepartingPet(actor) })
	case event.SummonRemoved:
		if owner, ok := l.currentSummonOwner(actor); ok {
			owner.SendFrame(serverpackets.FramePetDelete(actor.SummonType(), actor.ObjectID()))
		}
	case event.Despawned:
		// The owner's tail of the departure follows the summon's
		// DeleteObject, ahead of the runtime cleanups.
		s.runCleanup(func() { l.releaseSummonOwner(actor) })
		s.runDespawn()
	default:
		return false
	}
	return true
}

// broadcastHP sends the summon's current HP to the known players targeting
// it, its owner included.
func (s *summonSink) broadcastHP() {
	if s.link.world == nil || s.actor == nil {
		return
	}
	sendHPToWatchers(s.link.world.KnownPlayers(s.actor), s.actor.ObjectID(), s.actor.PublishHP)
}

// leaveCorpseBehind settles a dead summon whose owner is leaving the world
// while its corpse stays: a pet's row and collar are saved, as for any other
// departure, and its items stay with the corpse until it decays or its owner
// comes back for it. The corpse's work moves to a queue of its own, which
// closes when the corpse leaves the world or its owner comes back: a pet's
// corpse revived meanwhile lives on there. It runs on the leaving owner's
// queue, before that queue closes.
func (s *summonSink) leaveCorpseBehind() {
	l, actor := s.link, s.actor
	if actor.IsPet() {
		var ownerInv *itemcontainer.Inventory
		if owner, ok := liveSummonOwner(actor); ok {
			ownerInv = owner.Inventory()
		}
		s.runCleanup(func() { l.savePet(actor, ownerInv) })
	}
	if l.queues == nil {
		return
	}
	q := l.queues.NewQueue(fmt.Sprintf("corpse-%d", actor.ObjectID()))
	s.corpseQueue.Store(q)
	actor.AdoptCorpseQueue(q)
	s.moveWorkTo(q)
	s.onDespawn(q.Close)
	if l.combat.attackStance != nil {
		// A corpse revived meanwhile is in a stance of its own
		// (startSummonAttackStance), whose expiry the closed queue would
		// never run.
		s.onDespawn(func() { l.combat.attackStance.Remove(actor) })
	}
}

// relinkToOwner moves the rest of a relinked pet's work onto its owner's
// queue, which the pet itself already runs on (summon.Actor.RelinkOwner).
// The corpse's own queue then closes. It runs as that queue's owner, as the
// relink does.
func (s *summonSink) relinkToOwner() {
	s.moveWorkTo(s.actor.Queue())
	if corpse := s.corpseQueue.Swap(nil); corpse != nil {
		corpse.Close()
	}
}

// moveWorkTo moves the summon's attack and cast timers and its
// offensive-follow ticker onto q, the queue the summon itself has just moved
// to. The ticker on the queue it left stops when that queue closes. It runs
// as the owner of the queue the summon left.
func (s *summonSink) moveWorkTo(q *sim.Queue) {
	if s.attack != nil {
		s.attack.SetQueue(q)
	}
	if s.cast != nil {
		s.cast.SetQueue(q)
	}
	if s.brain != nil {
		s.onDespawn(s.brain.StartOffensiveFollowTicker(q))
	}
}

// reclaimPetCorpse hands the pet corpse live's character left behind, if
// any, back to live, whether it is still a corpse or was revived meanwhile:
// the pet answers to live from then on and its work runs on live's queue.
// It runs on live's queue, so a logout of live cannot interleave with it,
// and takes over the corpse's own queue for the relink, so none of the
// corpse's work (its decay) runs meanwhile. Taking it over waits only for
// a drain already in progress; a job the queue accepted but has not started
// runs after the relink. The corpse's own jobs (its decay,
// through Decay.post; anything through summon.Actor.Post) check the queue
// they run on first and move on to live's queue. A job posted there
// directly does not: the AI sweep's think, and for a pet revived while live
// was away its regeneration and effect ticks, can run once more on the
// corpse queue, which closes but still drains what it accepted. Each takes
// the locks it needs, as a hit landing from another actor's queue does, and
// a pet revived while its owner was away has only its departed owner to
// follow, whom it does not know. Nothing on a corpse's queue waits on its
// owner's, so taking it over from here cannot deadlock.
func (l *GameClientLink) reclaimPetCorpse(live *livePlayer) {
	if l.world == nil {
		return
	}
	obj, ok := l.world.Summon(live.ObjectID())
	if !ok {
		return
	}
	actor, ok := obj.(*summon.Actor)
	if !ok || !actor.IsPet() || !actor.OwnerLeft() {
		return
	}
	corpse := actor.Queue()
	if corpse == nil {
		return
	}
	sim.RunOwned(corpse, func() {
		actor.RelinkOwner(live, live.Inventory(), live.Queue())
	})
}

// settleLeftCorpseItems hands the items of a pet corpse its owner left
// behind to that owner as the corpse decays. An owner back in the world
// whose session has not taken the corpse over yet gets them in its
// inventory, on its own queue, as for any other departure (returnPetItems).
// Otherwise the owner is offline: every item becomes a row of the owner's
// carried inventory, without a capacity check or a stack merge, since the
// inventory of a session that left holds nothing; the owner's next login
// merges the stacks. The rows are written on the owner's persistence lane,
// ahead of the collar delete the decay queues next. A selection of the owner
// under way holds the settle until it ends (settleWithLeftOwner).
func (l *GameClientLink) settleLeftCorpseItems(actor *summon.Actor) {
	petInv := actor.PetInventory()
	if petInv == nil {
		return
	}
	ownerID := actor.OwnerID()
	l.settleWithLeftOwner(ownerID, func(owner *livePlayer) {
		l.transferPetInventory(actor, owner.Inventory())
		l.flushItemPersistence(petInv)
	}, func() {
		// The pet's container stops persisting first, so the items leave
		// it carrying no writer; the owner's rows are written below. The
		// pet container's own last write is queued only after they left:
		// one that read them would, on failure, abandon items the carried
		// write still has to land.
		petInv.ReleasePersistence()
		carried := itemcontainer.NewPlayerInventory(ownerID, petInv.Templates())
		for _, inst := range petInv.Items() {
			st := inst.Snapshot()
			if _, _, _, err := petInv.TransferItem(st.ObjectID, st.Count, carried, l.nextObjectID); err != nil {
				l.log.Error().Err(err).Int32("object_id", st.ObjectID).Msg("allocate left pet corpse item")
			}
		}
		l.flushItemPersistence(petInv)
		l.flushItemPersistence(carried)
	})
}

// liftLeftPetCollar sets the collar of a pet revived while its owner was
// away to the pet's level, as savePet does for an owner in the world: on
// the owner's inventory when the owner has come back meanwhile, and on the
// owner's saved collar row otherwise, since the departed session's inventory
// no longer persists. It runs as settleLeftCorpseItems does.
func (l *GameClientLink) liftLeftPetCollar(actor *summon.Actor) {
	collarID, state, ok := actor.PetState()
	if !ok {
		return
	}
	ownerID := actor.OwnerID()
	l.settleWithLeftOwner(ownerID, func(owner *livePlayer) {
		inv := owner.Inventory()
		inv.SetEnchantLevel(inv.ItemByObjectID(collarID), state.Level)
	}, func() { l.setOfflineItemEnchant(ownerID, collarID, state.Level) })
}

// currentSummonOwner returns the connected player actor answers to. That is
// its owner's session, until the owner leaves the world with actor lying
// dead. A pet's corpse then answers to whichever session its owner comes back
// with, and a servitor's corpse to nobody, revived or not.
func (l *GameClientLink) currentSummonOwner(actor *summon.Actor) (*livePlayer, bool) {
	if !actor.OwnerLeft() {
		return liveSummonOwner(actor)
	}
	if !actor.IsPet() {
		return nil, false
	}
	return l.livePlayerByID(actor.OwnerID())
}

// notifyOwnerOfSummonDeath closes a summon's death for its owner: the
// owner's summon auto-shots are turned off, then the owner reads the death
// message for a servitor or a pet.
func (l *GameClientLink) notifyOwnerOfSummonDeath(actor *summon.Actor) {
	owner, ok := l.currentSummonOwner(actor)
	if !ok {
		return
	}
	for _, itemID := range item.SummonShotIDs() {
		if owner.AutoSoulShotEnabled(itemID) {
			l.disableAutoShot(owner, itemID)
		}
	}
	message := serverpackets.SystemMessageServitorPassedAway
	if actor.IsPet() {
		message = serverpackets.SystemMessageResurrectPetWithin20Minutes
	}
	owner.SendFrame(serverpackets.FrameSystemMessage(message))
}

// releaseSummonOwner ends what a departed summon's owner held for it: the
// owner's Contract Payment effects stop, then each of the owner's summon
// auto-shots still enabled is turned off. A corpse its owner left behind
// answers to nobody here, and an owner leaving the world reads nothing.
func (l *GameClientLink) releaseSummonOwner(actor *summon.Actor) {
	if actor.OwnerLeft() {
		return
	}
	owner, ok := liveSummonOwner(actor)
	if !ok || owner.detached() {
		return
	}
	owner.StopSkillEffectsByID(modelskill.ContractPaymentSkillID)
	for _, itemID := range item.SummonShotIDs() {
		if owner.AutoSoulShotEnabled(itemID) {
			l.disableAutoShot(owner, itemID)
		}
	}
}

// petRowDeleter deletes a pet's saved row. The production pet store has it;
// a store without it keeps the row.
type petRowDeleter interface {
	DeleteByItemObjectID(ctx context.Context, itemObjectID int32) error
}

// destroyDecayedPet ends a pet whose corpse decayed, or that left its owner
// from hunger: its owner loses the collar and the pets row is deleted. The pet has already left the world
// through the same settle as any other departure (returnPetItems), so its items
// are already back with its owner and its row was saved; the delete is queued
// on the collar's persistence lane, behind that save, held until it lands like
// the save, so neither lands out of order. Deleting the row again is harmless:
// a later save of the row waits behind the delete.
//
// A corpse whose owner left had its row saved when the owner left, and its
// items went to the owner as it left the world (settleLeftCorpseItems). The
// collar then goes from the owner's current session, on that session's queue,
// behind the items, or, with the owner offline, straight from the items table
// on the owner's lane, behind the rows the owner's logout and the items
// wrote (settleWithLeftOwner).
func (l *GameClientLink) destroyDecayedPet(actor *summon.Actor) {
	itemObjectID := actor.ControlItemID()
	if actor.OwnerLeft() {
		ownerID := actor.OwnerID()
		l.settleWithLeftOwner(ownerID, func(owner *livePlayer) {
			if inv := owner.Inventory(); inv != nil {
				inv.DestroyByObjectID(itemObjectID, 1)
			}
		}, func() { l.deleteOfflineItem(ownerID, itemObjectID) })
	} else if owner, ok := liveSummonOwner(actor); ok {
		if inv := owner.Inventory(); inv != nil {
			inv.DestroyByObjectID(itemObjectID, 1)
		}
	}
	store, ok := l.summoning.store.(petRowDeleter)
	if !ok || l.persist == nil {
		return
	}
	seq := l.summoning.queued.remove(itemObjectID)
	l.queuePetWrite(itemObjectID, "delete decayed pet", func(ctx context.Context) error {
		if err := store.DeleteByItemObjectID(ctx, itemObjectID); err != nil {
			return err
		}
		l.summoning.queued.written(itemObjectID, seq)
		return nil
	})
}

// deleteOfflineItem deletes an offline owner's item row, queued on the
// owner's persistence lane behind every write the owner's logout queued for
// it. A row the owner no longer owns is left alone: the item has changed
// hands since, and it is its new owner's now.
func (l *GameClientLink) deleteOfflineItem(ownerID, objectID int32) {
	if l.belongings.items == nil || l.persist == nil {
		return
	}
	l.queueItemWrite(l.itemWrites.Reserve(objectID), func([]int32) error {
		ctx, cancel := context.WithTimeout(context.Background(), livePlayerDetachSaveTimeout)
		defer cancel()
		if _, err := l.belongings.items.DeleteOwned(ctx, ownerID, objectID); err != nil {
			l.log.Error().Err(err).Int32("object_id", objectID).Msg("delete offline item")
			return err
		}
		return nil
	}, ownerID)
}

// setOfflineItemEnchant sets the enchant of item row objectID, while
// offline player ownerID still owns it, on that owner's persistence lane,
// where the rest of the owner's item writes run.
func (l *GameClientLink) setOfflineItemEnchant(ownerID, objectID int32, enchant int) {
	if l.belongings.items == nil || l.persist == nil {
		return
	}
	l.queueItemWrite(l.itemWrites.Reserve(objectID), func([]int32) error {
		ctx, cancel := context.WithTimeout(context.Background(), livePlayerDetachSaveTimeout)
		defer cancel()
		if _, err := l.belongings.items.SetEnchantOwned(ctx, ownerID, objectID, enchant); err != nil {
			l.log.Error().Err(err).Int32("object_id", objectID).Msg("set offline item enchant")
			return err
		}
		return nil
	}, ownerID)
}

// returnPetItems and storeDepartingPet settle a pet on its way out of the
// world, whatever took it out: its items go back to its owner, then its row
// and collar are saved, and its container is flushed and unregistered, since
// nothing else will ever write it. They run while the pet and its owner are
// both still in the world, before PetDelete is sent; the pet's effects end
// between the two.
//
// A dead pet is settled the same way. The routes that must leave a corpse
// alone refuse before reaching here (Actor.Unsummon), so a dead pet only
// arrives with its corpse's decay while its owner is here, or after dying
// mid-despawn. Its items go to the owner now, since the collar goes with the
// decay, and skipping the row would restore it alive from an older save. A
// corpse its owner left behind is settled apart (settleLeftCorpseItems).
func (l *GameClientLink) returnPetItems(actor *summon.Actor) {
	if actor.IsPet() {
		l.transferPetInventory(actor, departingPetOwnerInventory(actor))
	}
}

// storeDepartingPet saves a departing pet's row and collar, then flushes its
// container (see returnPetItems).
func (l *GameClientLink) storeDepartingPet(actor *summon.Actor) {
	if !actor.IsPet() {
		return
	}
	l.savePet(actor, departingPetOwnerInventory(actor))
	if inv := actor.PetInventory(); inv != nil {
		l.flushItemPersistence(inv)
	}
}

// departingPetOwnerInventory is the inventory of the live owner a departing
// pet answers to, or nil.
func departingPetOwnerInventory(actor *summon.Actor) *itemcontainer.Inventory {
	if owner, ok := liveSummonOwner(actor); ok {
		return owner.Inventory()
	}
	return nil
}

// broadcastSummon builds one frame lazily, only once a known observer capable
// of receiving frames is found, and hands every such receiver its own copy.
func (l *GameClientLink) broadcastSummon(actor *summon.Actor, build func() wire.Frame) {
	if l.world == nil {
		return
	}
	broadcastFrame(build, func(send func(frameReceiver)) {
		for o := range l.world.KnownPlayers(actor) {
			if receiver, ok := o.(frameReceiver); ok {
				send(receiver)
			}
		}
	})
}

// broadcastSummonFrame sends an already-built frame to every known observer
// of actor capable of receiving one, taking ownership of frame.
func (l *GameClientLink) broadcastSummonFrame(actor *summon.Actor, frame wire.Frame) {
	broadcastBuiltFrame(frame, func(send func(frameReceiver)) {
		if l.world == nil {
			return
		}
		for o := range l.world.KnownPlayers(actor) {
			if receiver, ok := o.(frameReceiver); ok {
				send(receiver)
			}
		}
	})
}
