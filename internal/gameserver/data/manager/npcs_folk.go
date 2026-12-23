package manager

import (
	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attack"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/rs/zerolog"
)

// FolkSpawner places civilian NPCs in the world, each on a queue of its
// own that its regeneration, effects, AI, swings and walks run on, and on
// the AI task, each with the attack controller its attack desires swing
// with. A civilian whose template alias names a walker route
// (walkerRoutes.xml, keyed by that alias for both the route and the NPC)
// is given movement and walks its route desires on the walker task. Every
// other one stands at its spawn point; one whose template can move is given
// movement too, to walk toward the target of an attack or cast desire and to
// flee and follow.
type FolkSpawner struct {
	State  *world.State
	Walker *task.Walker
	Geo    move.Geo
	// Positions ticks a moving NPC's position while it walks.
	Positions move.PositionUpdateRegistry
	Queues    Queues
	// NewSink builds the sink the NPC shows its movement and status
	// through; nil leaves them unseen.
	NewSink func(*npc.Folk) event.Sink
	Zones   *zone.Index
	// Skills resolves the skills the NPC casts; nil leaves it without a cast
	// runtime.
	Skills actorcast.Definitions
	// CastEffects dispatches the effects of the NPC's casts, and runs the
	// chance procs of its casts and of the hits it lands.
	CastEffects actorcast.EffectHandlers
	// AI ticks the NPC once a second while its region is active; nil
	// leaves it without an AI.
	AI *task.AI
	// Items resolves the template's held weapon and shield.
	Items *item.Table
	// Decay removes a dead NPC's corpse; nil leaves corpses in place.
	Decay *task.Decay
	// Effects is the server's effect-list context.
	Effects             effect.Env
	MaxGeoPathFailCount int
	// Log is the logger every civilian NPC shares.
	Log *zerolog.Logger
	// Scripts raises the NPC's script hooks; nil raises none.
	Scripts npc.ScriptHooks
	// Remover takes the NPC out of the world for a script delete; nil
	// decays it with no respawn.
	Remover npc.FolkRemover
	// Spawns runs the hook of the spawn that placed the NPC when it is
	// shown again in place; nil runs none.
	Spawns npc.SpawnHook
	// Ground takes the items the NPC picks up out of the world; nil leaves
	// them on the ground.
	Ground npc.GroundTaker
	// SeeRange is the configured NPC see range; zero keeps the shipped
	// default.
	SeeRange int
	// Regen answers the NPC's base regeneration multipliers; nil gives the
	// shipped ones.
	Regen npc.RegenSettings
	// HallSupportMagic gives a clan hall manager the support magic function
	// of its hall, which picks the buff it lands on itself; nil, or no
	// Skills, lands none.
	HallSupportMagic func(npcID int) (level int, rented, ok bool)
}

// Spawn builds a civilian NPC from inst, places it at (loc, heading) and
// on the AI task, and starts its route walk when it has one. slot is the
// spawn slot placing it; nil for none.
func (s FolkSpawner) Spawn(inst *npc.Instance, loc location.Location, heading int, slot npc.SpawnSlot) (*npc.Folk, error) {
	return s.spawn(inst, loc, heading, slot, nil, npc.TowerRuntime{})
}

// spawn is Spawn for a private of master, which a nil master spawns none
// for: the NPC is linked to master before it enters the world. tower is
// what a control tower works with.
func (s FolkSpawner) spawn(inst *npc.Instance, loc location.Location, heading int, slot npc.SpawnSlot, master npc.PartyMember, tower npc.TowerRuntime) (*npc.Folk, error) {
	inst.Slot = slot
	f, err := npc.NewFolk(inst)
	if err != nil {
		return nil, err
	}
	rt := npc.FolkRuntime{
		World:    s.State,
		Queue:    s.Queues.NewQueue("npc").Serial(inst.ObjectID),
		Effects:  s.Effects,
		Items:    s.Items,
		Decay:    s.Decay,
		Zones:    s.Zones,
		Scripts:  s.Scripts,
		Remover:  s.Remover,
		Spawns:   s.Spawns,
		Ground:   s.Ground,
		Landing:  s.Geo,
		SeeRange: s.SeeRange,
		Tower:    tower,
		Regen:    s.Regen,
		HallBuffs: npc.HallBuffs{
			SupportMagic: s.HallSupportMagic,
			Skills:       s.Skills,
			Land:         landOnSelf,
		},
	}
	if s.NewSink != nil {
		rt.Sink = s.NewSink(f)
	}
	if s.AI != nil {
		rt.AI = s.AI
	}
	if los, ok := s.Geo.(npc.LineOfSight); ok {
		rt.LOS = los
	}
	if err := f.Attach(rt); err != nil {
		return nil, err
	}
	swing := attack.NewNPC(f, folkAttackEvents{ai: f.AttackEvents(), f: f, chance: s.CastEffects.Chance}, rt.Queue)
	f.SetAttacker(swing)
	if s.Skills != nil {
		ctl := actorcast.NewController(actorcast.FolkActor{Folk: f}, f.CastEvents(), rt.Queue)
		// A delete closes the NPC's queue without stopping its cast.
		ctl.OutliveQueueClose()
		f.SetCaster(ctl, &actorcast.AIController{
			Controller:  ctl,
			Definitions: s.Skills,
			Effects:     s.CastEffects,
			Caster:      f,
			// Target-addressed messages, such as a restored resource, reach
			// a player target whoever casts.
			OnHitResult: s.CastEffects.OnHitResult,
		})
	}
	alias := inst.Template.Alias
	walksRoute := s.Walker != nil && alias != "" && s.Walker.HasRoute(alias, alias)
	var control *folkControl
	if walksRoute || (inst.Template.CanMove && s.Geo != nil) {
		m := s.movement(rt)
		if walksRoute {
			control = &folkControl{walker: s.Walker, log: s.Log}
			m.Control, m.Route = control, s.Walker
		}
		walker, err := f.EnableMovement(m)
		if err != nil {
			return nil, err
		}
		if control != nil {
			control.ref = walker
		}
	}
	// A respawned private is still the private it was: its slot kept its
	// master link and its place among master's privates.
	if master != nil && f.SpawnMaster() == nil {
		f.SetMaster(master)
		master.AddMinion(f)
	}
	// An NPC enters the world walking, so the players who see it appear
	// are shown it so, then enters the zones at its position (water shows
	// it swimming), and then takes its run stance (ChangeMoveType, then its
	// info again).
	f.SetRunning(false)
	s.State.Spawn(f, loc.X, loc.Y, loc.Z, heading)
	f.EnterZones()
	f.SetRunStance(true)
	f.SettleRegen() // vitals below max regenerate one period from the spawn
	if s.AI != nil {
		s.AI.Add(f)
	}
	return f, nil
}

// folkAttackEvents hands a civilian NPC's attack controller events to its
// AI, and runs the chance procs of each hit it lands, on the NPC's queue in
// the hit's own call.
type folkAttackEvents struct {
	ai     event.Sink
	f      *npc.Folk
	chance *actorcast.ChanceProcs
}

func (e folkAttackEvents) Emit(ev event.Event) {
	if hit, ok := ev.(event.HitLanded); ok {
		e.chance.AttackHit(e.f, hit)
		return
	}
	e.ai.Emit(ev)
}

// movement is what the NPC rt runs moves with.
func (s FolkSpawner) movement(rt npc.FolkRuntime) npc.FolkMovement {
	m := npc.FolkMovement{
		Geo:                 s.Geo,
		Queue:               rt.Queue,
		Positions:           s.Positions,
		World:               s.State,
		Sink:                rt.Sink,
		MaxGeoPathFailCount: s.MaxGeoPathFailCount,
		Log:                 s.Log,
	}
	if s.Zones != nil {
		m.WaterSurface = waterSurface(s.Zones)
		m.InWater = func(at location.Location) bool {
			_, ok := zone.FindAt[*zone.Water](s.Zones, at.X, at.Y, at.Z)
			return ok
		}
	}
	return m
}

// folkControl hands a walking civilian NPC's arrivals to the route walker
// task. Spawn fills ref before the first walk starts.
type folkControl struct {
	walker *task.Walker
	ref    *npc.FolkWalker
	log    *zerolog.Logger
}

// Emit advances the NPC's route on each arrival, and takes the NPC off it
// when it dies: its corpse keeps the node it headed for and its direction
// until it decays.
func (c *folkControl) Emit(ev event.Event) {
	switch ev.(type) {
	case event.Arrived:
		if err := c.walker.Arrived(c.ref); err != nil && !task.TraceRefusedWalk(c.log, c.ref.ObjectID(), "route arrived", err) {
			c.log.Warn().Err(err).Msg("task: walker arrived")
		}
	case event.Died:
		c.walker.LeaveRoute(c.ref)
	}
}

// waterSurface reports the water zone at a position and its surface level,
// the mover's move.WithWaterSurface query.
func waterSurface(zones *zone.Index) func(location.Location) (int, bool) {
	return func(position location.Location) (int, bool) {
		water, ok := zone.FindAt[*zone.Water](zones, position.X, position.Y, position.Z)
		if !ok {
			return 0, false
		}
		return water.WaterLevel(), true
	}
}

// landOnSelf lands def's effects on f from f itself, outside any cast.
func landOnSelf(f *npc.Folk, def modelskill.Definition) { handlerskill.LandEffects(f, f, def) }
