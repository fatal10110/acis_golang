package npc

import (
	"errors"
	"math"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npcinfo"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

var (
	_ creature.FormulaActor = (*Folk)(nil)
	_ effect.Actor          = (*Folk)(nil)
)

// folkCombat is the state a civilian NPC fights with. Other creatures
// damage, heal and debuff it from their own queues; its regeneration and
// effect ticks run on its own.
type folkCombat struct {
	// world, queue, sink, los, decay, scripts, remover and heldMask are set
	// by Attach before
	// the NPC is published.
	world *world.State
	queue *sim.Queue
	sink  event.Sink
	los   LineOfSight
	decay *task.Decay
	// scripts raises the NPC's script hooks; nil raises none. remover takes
	// it out of the world for DeleteNow; nil decays it with no respawn.
	scripts ScriptHooks
	remover FolkRemover
	// spawns runs the hook of the spawn that placed the NPC when it is
	// shown again in place; nil runs none.
	spawns SpawnHook
	// ground takes the items the NPC picks up out of the world; nil leaves
	// them on the ground.
	ground GroundTaker
	// landing is FolkRuntime.Landing, set by Attach.
	landing move.LandingGeo
	// sight is what the NPC's tick scan has told its see-creature scripts
	// about; seeDistance is its see range, zero for the shipped default.
	sight       sight
	seeDistance int
	// heldMask is the item-type bits of the template's weapon and shield.
	heldMask int32
	// regenSettings is FolkRuntime.Regen, set by Attach.
	regenSettings RegenSettings
	// roll overrides the combat random source; nil draws at random.
	roll func(n int) int

	effects *effect.List

	// statSlots are the NPC's live stat chains. A Stat without a slot
	// computes from the builtin funcs alone.
	statSlots effect.StatSlots
	// speedMu orders move-speed hand-offs to a walking NPC's movement.
	speedMu sync.Mutex

	running        atomic.Bool
	inCombat       atomic.Bool
	abnormalEffect atomic.Int32
	invul          creature.SourceSet
	immobilized    creature.SourceSet
	// paralyzed is the transient paralysis lock a GM sets; see SetParalyzed.
	paralyzed atomic.Bool

	// vitalsMu guards hp, mp and the death state: dead, decayed and the
	// corpse's decay deadline (zero while none is registered).
	vitalsMu       sync.Mutex
	hp, mp         float64
	dead, decayed  bool
	corpseDeadline time.Time
	// hpBar is the health-bar segment state PublishHP advances.
	hpBar creature.HPBar
	// regen is the HP/MP regeneration task SettleRegen arms on a drop.
	regen creature.Regen
}

// FolkRuntime is what a civilian NPC needs to take part in combat beyond
// its template. Queue is required: the regeneration and attack-stance tasks
// post to the queue of every NPC they track. A nil Sink shows the NPC's
// changes to nobody, and a nil World leaves it knowing nobody.
type FolkRuntime struct {
	World *world.State
	// Queue is the NPC's own queue its regeneration, effects and stance
	// expiry run on.
	Queue *sim.Queue
	Sink  event.Sink
	// Effects is the server's effect-list context.
	Effects effect.Env
	// AI is the AI task the NPC's spawner put it on, which it leaves when
	// it dies; nil for none.
	AI FolkAI
	// LOS answers the NPC's line of sight; nil sees everything.
	LOS LineOfSight
	// Items resolves the template's held weapon and shield; nil leaves the
	// NPC holding nothing.
	Items *item.Table
	// Decay removes the NPC's corpse once its template corpse time has
	// passed; nil leaves a dead NPC's corpse in place.
	Decay *task.Decay
	// Zones are the zones the NPC's membership follows; nil leaves it in
	// none.
	Zones *zone.Index
	// Scripts raises the NPC's script hooks; nil raises none.
	Scripts ScriptHooks
	// Remover takes the NPC out of the world for DeleteNow; nil decays it
	// with no respawn.
	Remover FolkRemover
	// Spawns runs the hook of the spawn that placed the NPC when it is
	// shown again in place; nil runs none.
	Spawns SpawnHook
	// Ground takes the items the NPC picks up out of the world; nil leaves
	// them on the ground.
	Ground GroundTaker
	// Landing is the geodata the teleports of an NPC with no movement land
	// through (move.Land); nil lands them where they aim. An NPC that can
	// move lands through its movement's geodata instead.
	Landing move.LandingGeo
	// SeeRange is the configured see range (DefaultSeeRange); zero keeps
	// the shipped default.
	SeeRange int
	// Tower is a control tower's siege and working form; a control tower
	// without them stands dead for good. Any other NPC ignores it.
	Tower TowerRuntime
	// Regen answers the base regeneration multipliers in force; nil takes
	// the shipped ones.
	Regen RegenSettings
	// HallBuffs is what a clan hall manager lands its own support buff
	// with; a zero one lands none. Any other NPC ignores it.
	HallBuffs HallBuffs
}

// FolkRemover takes a civilian NPC out of the world at once, with no
// corpse, and answers its spawn as for a decayed corpse.
type FolkRemover interface {
	RemoveFolk(f *Folk)
}

// admits reports whether the NPC holds e: a control tower holds every
// effect; any other civilian NPC only plain buffs and debuffs, every other
// effect being dropped before it starts.
func (f *Folk) admits(e *effect.Effect) bool {
	return f.Tower() || e.Type == effect.TypeBuff || e.Type == effect.TypeDebuff
}

// initCombat fills the NPC's HP and MP. Its template passives give it no
// stats: they only count for an attackable NPC.
func (f *Folk) initCombat() {
	f.effects = effect.NewList(f, effect.WithAdmission(f.admits))
	f.running.Store(true)
	f.hp = float64(f.MaxHP())
	f.mp = math.Trunc(f.MaxMPValue())
	f.hpBar.Calibrate(float64(f.MaxHP()))
}

// Attach installs rt. Call it once, before the NPC is published. It
// refuses a runtime without a queue.
func (f *Folk) Attach(rt FolkRuntime) error {
	if rt.Queue == nil {
		return errors.New("npc: folk runtime needs a queue")
	}
	f.world, f.queue, f.sink, f.los, f.decay = rt.World, rt.Queue, rt.Sink, rt.LOS, rt.Decay
	f.scripts, f.remover, f.spawns, f.ground, f.landing = rt.Scripts, rt.Remover, rt.Spawns, rt.Ground, rt.Landing
	f.seeDistance = rt.SeeRange
	f.regenSettings = rt.Regen
	if f.Tower() {
		f.towerState.siege, f.towerState.working = rt.Tower.Siege, rt.Tower.Working
	}
	f.zones.ix = rt.Zones
	f.cast.ai = rt.AI
	f.cast.hallBuffs = rt.HallBuffs
	f.Scratch().setLife(f)
	f.heldMask = templateHeldMask(f.Instance.Template, rt.Items)
	f.resolveWeapon(rt.Items)
	f.effects = effect.NewList(f, effect.WithEnv(rt.Effects), effect.WithAdmission(f.admits))
	f.effects.SetQueue(rt.Queue)
	f.keepTerritory()
	return nil
}

// Queue returns the queue the NPC's regeneration and effects run on.
func (f *Folk) Queue() *sim.Queue { return f.queue }

func (f *Folk) emit(ev event.Event) {
	if f.sink != nil {
		f.sink.Emit(ev)
	}
}

// OnInactiveRegion stops every effect the NPC holds and clears its threat
// table once no player is near its region, and puts its AI to sleep unless
// it is a noSleepMode NPC or stands outside its territory. The departing
// player's goroutine calls it, so the reset runs on the NPC's own queue,
// and only if the region is still inactive then.
func (f *Folk) OnInactiveRegion() {
	f.aiSleep.settle(f.world, f)
	if f.queue == nil {
		return
	}
	f.queue.Post(func() {
		if f.world != nil {
			if placed, active := f.world.RegionActivity(f); !placed || active {
				return
			}
		}
		f.effects.StopAll()
		f.fight.aggro.Clear()
	})
}

// OnActiveRegion wakes the NPC's AI once players wake its region.
func (f *Folk) OnActiveRegion() { f.aiSleep.settle(f.world, f) }

// OnRegionArrival decides the NPC's AI sleep when it comes onto the grid, as
// OnInactiveRegion and OnActiveRegion do. Walking or teleporting into
// another region leaves it as it was.
func (f *Folk) OnRegionArrival(_, joined bool) {
	if joined {
		f.aiSleep.settle(f.world, f)
	}
}

// CharacterName returns the template name.
func (f *Folk) CharacterName() string { return f.Instance.Name() }

// Karma reports 0: NPCs carry no PK karma.
func (f *Folk) Karma() int { return 0 }

// AlikeDead reports whether the NPC is dead: it never feigns death.
func (f *Folk) AlikeDead() bool { return f.Dead() }

// FakeDeath reports false: NPCs never feign death.
func (f *Folk) FakeDeath() bool { return false }

// RecentFakeDeath reports false: NPCs never feign death.
func (f *Folk) RecentFakeDeath() bool { return false }

// MovementDisabled reports a template that cannot move, an immobilized,
// paralyzed or dead NPC, or a teleport under way.
func (f *Folk) MovementDisabled() bool {
	return !f.Instance.Template.CanMove || f.immobilized.Held() || f.Paralyzed() || f.Dead() || (f.motion != nil && f.motion.teleporting.Load())
}

// SilentMoving reports whether an effect lets the NPC move unseen.
func (f *Folk) SilentMoving() bool { return f.effects.IsAffected(effect.FlagSilentMove) }

// Knows reports whether other is in the NPC's known list. One a teleport is
// taking away, or an invisible player or its summon, is never known.
func (f *Folk) Knows(other attackable.Combatant) bool {
	tracked, ok := other.(world.Tracked)
	return ok && world.Knows(f, tracked) && !attackable.HiddenActingPlayer(other)
}

// inWorld reports whether target is still registered in f's world. With no
// world attached, nothing has left it.
func (f *Folk) inWorld(target attackable.Combatant) bool {
	if f.world == nil {
		return true
	}
	_, ok := f.world.Object(target.ObjectID())
	return ok
}

// SpawnProtected reports false: spawn protection is a player state.
func (f *Folk) SpawnProtected() bool { return false }

// CanGiveDamage reports true: only access levels revoke damage.
func (f *Folk) CanGiveDamage() bool { return true }

// RaidRelated reports false.
func (f *Folk) RaidRelated() bool { return false }

// SiegeGuard reports false.
func (f *Folk) SiegeGuard() bool { return false }

// Guard reports false: a civilian NPC is no guard.
func (f *Folk) Guard() bool { return false }

// Attackable reports false: a civilian NPC is no attackable NPC, so the
// aggro controls that act only on one do nothing on it.
func (f *Folk) Attackable() bool { return false }

// TestCursesOnAttack reports false: a raid curses only players and summons.
func (f *Folk) TestCursesOnAttack(attackable.Combatant) bool { return false }

// NotePvPAttack does nothing: an NPC attacks for no player.
func (f *Folk) NotePvPAttack(attackable.Combatant) {}

// Running reports the NPC's run stance: it spawns running, or walking
// for a route walker in walk mode; a hit, or an attack or cast desire it
// acts on, switches it to run, and its AI going idle back to walk.
func (f *Folk) Running() bool { return f.running.Load() }

// InCombat reports whether the NPC holds an attack stance.
func (f *Folk) InCombat() bool { return f.inCombat.Load() }

// SetInCombat records the attack stance and reports whether it changed.
// The stance tracker clears it when the stance expires.
func (f *Folk) SetInCombat(inCombat bool) bool { return f.inCombat.Swap(inCombat) != inCombat }

// NotifyAttacked reports a damaging hit or an offensive skill reaching the
// NPC: it enters its attack stance.
func (f *Folk) NotifyAttacked(attacker attackable.Combatant) {
	f.emit(event.Attacked{Attacker: attacker})
}

// NotifyEvaded reports a missed hit, which the NPC does not react to.
func (f *Folk) NotifyEvaded(attackable.Combatant) {}

// BroadcastAutoAttackStop reports that the attack stance expired.
func (f *Folk) BroadcastAutoAttackStop() { f.emit(event.AutoAttackStopped{}) }

// SetRunStance puts the NPC in its run stance when run is true, in its
// walk stance otherwise, as a script asks; a change is shown as the AI's
// own stance changes are.
func (f *Folk) SetRunStance(run bool) {
	if run {
		f.forceRunStance()
		return
	}
	f.forceWalkStance()
}

// SetRunning puts f in its run stance, or its walk stance, and reports
// whether the stance changed. The movement takes the stance's speed; the
// players around f are not told.
func (f *Folk) SetRunning(running bool) bool {
	if !f.running.CompareAndSwap(!running, running) {
		return false
	}
	f.refreshMoveSpeed()
	return true
}

// forceRunStance switches a walking NPC to its run stance, as any hit
// does: the movement speeds up, and observers see the stance change and
// the NPC's info again.
func (f *Folk) forceRunStance() {
	if !f.running.CompareAndSwap(false, true) {
		return
	}
	f.refreshMoveSpeed()
	if f.MoveSpeed() != 0 {
		f.emit(event.MoveTypeChanged{Running: true})
	}
	f.emit(event.NPCInfoChanged{})
}

// forceWalkStance switches a running NPC to its walk stance, as its AI
// does when it idles: the movement slows down, and observers see the stance
// change and the NPC's info again.
func (f *Folk) forceWalkStance() {
	if !f.running.CompareAndSwap(true, false) {
		return
	}
	f.refreshMoveSpeed()
	if f.MoveSpeed() != 0 {
		f.emit(event.MoveTypeChanged{Running: false})
	}
	f.emit(event.NPCInfoChanged{})
}

// Roll draws a uniform random integer in [0, n) from f's combat random
// source.
func (f *Folk) Roll(n int) int {
	if n <= 0 {
		return 0
	}
	if f.roll != nil {
		return f.roll(n)
	}
	return rand.Intn(n)
}

// SetRollSource overrides the combat random source Roll draws from (the
// skill landing rolls, the hit and critical rolls), for deterministic
// tests. Set it on the NPC's queue.
func (f *Folk) SetRollSource(roll func(n int) int) {
	f.roll = roll
}

// AbnormalEffect returns the NPC's client-visible abnormal-effect bits.
func (f *Folk) AbnormalEffect() int {
	return int(f.abnormalEffect.Load()) | f.effects.CrowdControlAbnormalEffect()
}

// StartAbnormalEffect adds mask to the NPC's abnormal state.
func (f *Folk) StartAbnormalEffect(mask int) { f.abnormalEffect.Or(int32(mask)) }

// StopAbnormalEffect removes mask from the NPC's abnormal state.
func (f *Folk) StopAbnormalEffect(mask int) { f.abnormalEffect.And(^int32(mask)) }

// UpdateAbnormalEffect shows observers the NPC's info again.
func (f *Folk) UpdateAbnormalEffect() { f.emit(event.AbnormalEffectChanged{}) }

// ServerObjectInfoSnapshot is NPCInfoSnapshot with the server-side name
// always shown, the view an NPC that cannot move is announced with. It never
// shows a form.
func (f *Folk) ServerObjectInfoSnapshot() npcinfo.Snapshot {
	s := f.infoSnapshot()
	s.Name = f.Instance.Name()
	return s
}

// ForEachKnownCombatantInRadius visits the combatants within radius of f,
// as Hostile.ForEachKnownCombatantInRadius does.
func (f *Folk) ForEachKnownCombatantInRadius(radius int, fn func(attackable.Combatant)) {
	if f.world == nil {
		return
	}
	f.world.ForEachKnownInRadius(f, radius, func(candidate world.Tracked) {
		if combatant, ok := candidate.(attackable.Combatant); ok {
			fn(combatant)
		}
	})
}

// ForEachKnownHitTargetInRadius is ForEachKnownCombatantInRadius: an NPC
// never hits a door.
func (f *Folk) ForEachKnownHitTargetInRadius(radius int, fn func(attackable.Combatant)) {
	f.ForEachKnownCombatantInRadius(radius, fn)
}
