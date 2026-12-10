package app

import (
	"sync/atomic"

	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// WorldDecayEffects removes a decayed actor from the world once its corpse
// display interval elapses, and — once a spawn population has wired its own
// respawn resolution in via SetRespawnHook — arms that actor's next
// respawn. Actors without a decay hook are left alone: nothing outside the
// corpse-decay task itself is expected to register an actor that can't
// decay.
//
// The respawn hook is set after construction (manager.Npcs needs *task.Decay
// itself to register newly spawned actors, so it can't be built first), so
// it's published atomically: the decay ticker reads it without a lock.
type WorldDecayEffects struct {
	state *world.State

	respawnHook atomic.Pointer[func(id int32) func()]
}

type decayableActor interface {
	Decay(*world.State, func()) bool
}

// spawnDecayer is an actor whose removal can race this corpse decay off its
// queue; it resolves the respawn hook only once it has won its decay.
type spawnDecayer interface {
	DecayWithRespawn(*world.State, func(id int32) func()) bool
}

func (w *WorldDecayEffects) Decay(actor task.DecayActor) {
	obj, ok := w.state.Object(actor.ObjectID())
	if !ok {
		return
	}

	var hook func(id int32) func()
	if p := w.respawnHook.Load(); p != nil {
		hook = *p
	}

	switch d := obj.(type) {
	case spawnDecayer:
		d.DecayWithRespawn(w.state, hook)
	case decayableActor:
		var respawn func()
		if hook != nil {
			respawn = hook(actor.ObjectID())
		}
		d.Decay(w.state, respawn)
	}
}

// SetRespawnHook records the callback used to arm a decayed actor's next
// respawn. Call it once, before the decay ticker starts.
func (w *WorldDecayEffects) SetRespawnHook(f func(id int32) func()) {
	if f == nil {
		w.respawnHook.Store(nil)
		return
	}
	w.respawnHook.Store(&f)
}

// NpcRespawnEffects re-instantiates one spawn slot once its respawn
// deadline elapses. Like WorldDecayEffects, its real resolution
// (manager.Npcs.Respawn) is wired in after construction, since Npcs itself
// needs *task.Respawn to schedule respawns in the first place.
type NpcRespawnEffects struct {
	hook atomic.Pointer[func(slot task.SlotID)]
}

func (e *NpcRespawnEffects) Respawn(slot task.SlotID) {
	if hook := e.hook.Load(); hook != nil {
		(*hook)(slot)
	}
}

// SetHook records the callback that re-instantiates a due spawn slot. Call
// it once, before the respawn ticker starts.
func (e *NpcRespawnEffects) SetHook(f func(slot task.SlotID)) {
	if f == nil {
		e.hook.Store(nil)
		return
	}
	e.hook.Store(&f)
}

// DoorTimerEffects applies one door's scheduled auto open/close change once
// its deadline elapses. Like NpcRespawnEffects, its real resolution
// (manager.WorldObjects.SetDoorOpen) is wired in after construction, since
// WorldObjects itself needs *task.Door to schedule door timers in the first
// place.
type DoorTimerEffects struct {
	hook atomic.Pointer[func(id int, open bool) bool]
}

func (e *DoorTimerEffects) SetDoorOpen(id int, open bool) bool {
	hook := e.hook.Load()
	return hook != nil && (*hook)(id, open)
}

// SetHook records the callback that applies a due door change. Call it
// once, before the door-timer ticker starts.
func (e *DoorTimerEffects) SetHook(f func(id int, open bool) bool) {
	if f == nil {
		e.hook.Store(nil)
		return
	}
	e.hook.Store(&f)
}
