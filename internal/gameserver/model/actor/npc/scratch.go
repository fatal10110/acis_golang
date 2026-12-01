package npc

import (
	"sync"
	"sync/atomic"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
)

// IntSlot names one integer of an NPC's script memory.
type IntSlot uint8

// The integer slots. AVQuest0 and AVQuest1 are the two that scripts also
// update with CompareAndExchangeInt.
const (
	IntAI0 IntSlot = iota
	IntAI1
	IntAI2
	IntAI3
	IntAI4
	IntQuest0
	IntQuest1
	IntQuest2
	IntQuest3
	IntQuest4
	IntParam1
	IntParam2
	IntParam3
	IntFlag
	IntRespawnTime
	IntWeightPoint
	IntAVQuest0
	IntAVQuest1
	intSlotCount
)

// CreatureSlot names one creature reference of an NPC's script memory.
type CreatureSlot uint8

// The creature slots.
const (
	CreatureAI0 CreatureSlot = iota
	CreatureAI1
	CreatureAI2
	CreatureAI3
	CreatureAI4
	CreatureQuest0
	CreatureQuest1
	CreatureQuest2
	CreatureQuest3
	CreatureQuest4
	creatureSlotCount
)

// ScratchCreature is a creature a script keeps in a creature slot. The
// slot holds the value it was given, whatever happens to the creature
// since.
type ScratchCreature interface {
	ObjectID() int32
}

// Scratch is what a spawn slot keeps of its NPC from one life to the next,
// since a respawn is the same NPC in a new life: the memory
// scripts keep on the NPC (integer and creature slots and the script
// value), the NPC's party membership, its out-of-territory state, and its
// current life. A spawn slot
// owns one and hands it to every NPC it spawns; Respawned clears the script
// value for each new life. A Scratch is the NPC's identity across its
// lives. It is safe for concurrent use; each call is atomic on its own.
type Scratch struct {
	mu   sync.Mutex
	ints [intSlotCount]int32
	// creatures are the creature slots, nil until one is first set: few
	// NPCs' scripts keep a creature.
	creatures   *[creatureSlotCount]ScratchCreature
	scriptValue int32
	// life is the NPC the slot placed last, nil before the first.
	life PartyMember
	// lookNeighbor is when the slot's NPC last looked around; it carries
	// over to the next life with the rest of the NPC's identity.
	lookNeighbor lookNeighborClock
	// membership is the NPC's master and privates, in every life; nil
	// until the NPC first joins a party (partyOf). Once made it is never
	// replaced.
	membership atomic.Pointer[party]
	// territory is the NPC's out-of-territory state, in every life.
	territory ai.TerritoryMemory
	// scriptTimers is what the script engine keeps of the timers bound to
	// the NPC, opaque here; see ScriptTimers.
	scriptTimers atomic.Value
}

// ScriptTimers returns what the script engine keeps of the timers bound to
// the NPC, nil before it keeps anything.
func (s *Scratch) ScriptTimers() any { return s.scriptTimers.Load() }

// KeepScriptTimers stores v as ScriptTimers unless a value is stored
// already, and returns the stored value. Every v must have the same
// concrete type.
func (s *Scratch) KeepScriptTimers(v any) any {
	if s.scriptTimers.CompareAndSwap(nil, v) {
		return v
	}
	return s.scriptTimers.Load()
}

// NewScratch returns the memory of an NPC that has never lived: every slot
// zero or empty, except the weight point, which starts at 1.
func NewScratch() *Scratch {
	s := &Scratch{}
	s.ints[IntWeightPoint] = 1
	return s
}

// Int returns the value of slot.
func (s *Scratch) Int(slot IntSlot) int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ints[slot]
}

// SetInt stores v in slot.
func (s *Scratch) SetInt(slot IntSlot, v int32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ints[slot] = v
}

// CompareAndExchangeInt stores v in slot when it holds expected, and
// returns the value slot held before the call either way.
func (s *Scratch) CompareAndExchangeInt(slot IntSlot, expected, v int32) int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.ints[slot]
	if old == expected {
		s.ints[slot] = v
	}
	return old
}

// AddInt adds delta to slot, wrapping on overflow, and returns the sum, in
// one step: concurrent adds are all counted.
func (s *Scratch) AddInt(slot IntSlot, delta int32) int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ints[slot] += delta
	return s.ints[slot]
}

// AddIntBounded adds delta to slot when the sum does not pass bound: no
// higher than bound for a positive delta, no lower for a negative one. It
// returns the value slot holds after the call and whether it added, in one
// step, so concurrent adds never take the slot past bound together.
func (s *Scratch) AddIntBounded(slot IntSlot, delta, bound int32) (int32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.ints[slot]
	sum := int64(v) + int64(delta)
	if delta > 0 && sum > int64(bound) || delta < 0 && sum < int64(bound) {
		return v, false
	}
	s.ints[slot] = int32(sum)
	return s.ints[slot], true
}

// AddIntsBelow adds delta to slots a and b when a holds less than aBelow
// and b less than bBelow, and reports whether it added, in one step: a
// two-counter budget several queues spend at once is never overspent.
func (s *Scratch) AddIntsBelow(a IntSlot, aBelow int32, b IntSlot, bBelow int32, delta int32) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ints[a] >= aBelow || s.ints[b] >= bBelow {
		return false
	}
	s.ints[a] += delta
	s.ints[b] += delta
	return true
}

// Creature returns the creature in slot, nil when it holds none.
func (s *Scratch) Creature(slot CreatureSlot) ScratchCreature {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.creatures == nil {
		return nil
	}
	return s.creatures[slot]
}

// SetCreature stores c in slot; nil empties it.
func (s *Scratch) SetCreature(slot CreatureSlot, c ScratchCreature) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.creatures == nil {
		if c == nil {
			return
		}
		s.creatures = new([creatureSlotCount]ScratchCreature)
	}
	s.creatures[slot] = c
}

// CompareAndSwapCreature stores c in slot when it holds old, and reports
// whether it did, in one step; a nil old matches an empty slot and a nil c
// empties it.
func (s *Scratch) CompareAndSwapCreature(slot CreatureSlot, old, c ScratchCreature) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	var held ScratchCreature
	if s.creatures != nil {
		held = s.creatures[slot]
	}
	if held != old {
		return false
	}
	if s.creatures == nil {
		if c == nil {
			return true
		}
		s.creatures = new([creatureSlotCount]ScratchCreature)
	}
	s.creatures[slot] = c
	return true
}

// partyOf returns the NPC's party membership. create makes it when the
// NPC has none, the first one published winning; otherwise nil is
// returned for none.
func (s *Scratch) partyOf(create bool) *party {
	if p := s.membership.Load(); p != nil || !create {
		return p
	}
	if p := new(party); s.membership.CompareAndSwap(nil, p) {
		return p
	}
	return s.membership.Load()
}

// ScriptValue returns the script value.
func (s *Scratch) ScriptValue() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scriptValue
}

// SetScriptValue stores v as the script value.
func (s *Scratch) SetScriptValue(v int32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scriptValue = v
}

// CompareAndSwapScriptValue stores v as the script value when it is old,
// and reports whether it did, in one step.
func (s *Scratch) CompareAndSwapScriptValue(old, v int32) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scriptValue != old {
		return false
	}
	s.scriptValue = v
	return true
}

// Respawned starts a new life of the slot: the script value goes back to
// zero and every other slot keeps its value.
func (s *Scratch) Respawned() {
	s.SetScriptValue(0)
}

// Territory returns the NPC's out-of-territory state, which every life of
// the slot shares.
func (s *Scratch) Territory() *ai.TerritoryMemory { return &s.territory }

// Life returns the NPC the slot placed last, nil before the first: once
// the slot respawns its NPC, the new life.
func (s *Scratch) Life() PartyMember {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.life
}

// setLife records m as the slot's current life. An NPC records itself as
// it attaches, before it is published.
func (s *Scratch) setLife(m PartyMember) {
	s.mu.Lock()
	s.life = m
	s.mu.Unlock()
}
