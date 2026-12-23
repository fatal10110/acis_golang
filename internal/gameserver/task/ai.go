package task

import (
	"errors"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/commons/scheduler"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// ErrReentrantTick is returned by AI, Decay, and AttackStance's Tick, and
// logged (but not returned, since its Tick signature predates this guard)
// by PositionUpdates's Tick, when a call arrives while another Tick on the
// same registry is still running. Each of those types documents a
// single-goroutine, one-call-at-a-time contract; a caller that bypasses
// their Start wiring and invokes Tick from more than one goroutine gets
// this error instead of silently corrupting the in-flight tick's shared
// scratch buffer.
var ErrReentrantTick = errors.New("task: Tick called concurrently; Tick is single-goroutine only")

// AITick is the fixed hostile-NPC AI interval.
const AITick = time.Second

// AIActor is the narrow actor brain surface the AI task runs.
type AIActor interface {
	world.Tracked
	Queued
	Tick()
	TickThink() error
}

// aiSleepLatched is an actor that keeps its own AI-sleep latch, decided at
// its lifecycle points; the AI task reads only that.
type aiSleepLatched interface {
	AISleeping() bool
}

// AI runs active actor brains once per tick.
//
// Add and Remove are safe to call concurrently with Tick. Tick only ever
// runs on the scheduler ticker's single goroutine, one call at a time;
// ticking enforces that contract by logging and returning ErrReentrantTick
// on reentrant or concurrent Tick calls instead of running, since Start's
// caller is the only reliable place that can act on the returned error.
type AI struct {
	state *world.State
	log   zerolog.Logger

	*activeRegistry[int32, *aiEntry]
}

// aiEntry is one registered actor and the cycle Tick posts to its queue.
// actor never changes after Add. cycle is built the first time Tick posts
// the actor, so an actor that never wakes costs no closure and a steady tick
// makes none; it is read and written only by the goroutine running Tick.
type aiEntry struct {
	actor AIActor
	cycle func()
}

// NewAI returns an empty active-AI registry. A nil state treats every actor
// as active. When state is non-nil, registered actors must already be
// spawned into it; off-grid actors are not ticked.
func NewAI(state *world.State, log zerolog.Logger) *AI {
	return &AI{state: state, log: log, activeRegistry: newActiveRegistry[int32, *aiEntry]()}
}

// Start launches the fixed one-second AI task.
func (a *AI) Start(log zerolog.Logger) *scheduler.Ticker {
	// Tick already logs its only error, ErrReentrantTick.
	return scheduler.Start(AITick, func() { _ = a.Tick() }, log)
}

// Add registers actor for recurring AI ticks.
func (a *AI) Add(actor AIActor) {
	if actor == nil {
		return
	}
	a.add(actor.ObjectID(), &aiEntry{actor: actor})
}

// cycleOf returns the one-second AI cycle run on actor's queue.
func (a *AI) cycleOf(actor AIActor) func() {
	return func() {
		actor.Tick()
		// A think's only errors are movement ones.
		if err := actor.TickThink(); err != nil {
			move.TraceError(&a.log, actor.ObjectID(), "ai tick", err)
		}
	}
}

// Remove unregisters actor from recurring AI ticks. It leaves a different
// actor registered under the same object id in place, so a late Remove from
// a holder whose id was released and reissued cannot stop the new one.
func (a *AI) Remove(actor AIActor) {
	if actor == nil {
		return
	}
	a.removeMatch(actor.ObjectID(), func(e *aiEntry) bool { return e.actor == actor })
}

// Tick runs one AI cycle, on each actor's queue, for every registered actor
// that is awake: an NPC whose AI-sleep latch is awake, or another actor in
// an active region (or in an inactive one it opts not to sleep in). It
// logs and returns ErrReentrantTick without doing anything else if another
// Tick call is already in flight.
func (a *AI) Tick() error {
	if !a.beginTick(a.log, "task: AI.Tick") {
		return ErrReentrantTick
	}
	defer a.endTick()
	defer a.releaseSnapshot()

	for _, e := range a.snapshot() {
		actor := e.actor
		if latched, ok := actor.(aiSleepLatched); ok {
			if latched.AISleeping() {
				continue
			}
		} else if !canWorkInRegion(a.state, actor) {
			continue
		}
		if e.cycle == nil {
			e.cycle = a.cycleOf(actor)
		}
		actor.Queue().Post(e.cycle)
	}
	return nil
}
