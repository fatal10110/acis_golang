package cubic

import (
	"slices"
	"sync"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// Set is a player's active cubics with their timers, capped at a
// caller-supplied slot count and ordered by grant time, so the oldest is
// evicted first when a new cubic is admitted past the cap. The zero value is
// an empty set; without a Host its cubics are listed but never act or expire.
//
// Any goroutine may call it: a party member's mass cubic grants, and evicts,
// on the caster's queue while the owner's cubics tick on the owner's. mu is a
// leaf lock. Under it a method decides and arms or stops timers, nothing
// else; the Host is called, and events are sent, after it is released.
type Set struct {
	// host is set once, before the owner is published into the world.
	host Host

	mu     sync.Mutex
	cubics []*Cubic
}

// Cubic is one active cubic. Its set removes it at most once, for good: the
// same id granted again is another Cubic, so nothing the removed one still
// has under way can pass for the new one's.
type Cubic struct {
	set          *Set
	grant        Grant
	givenByOther bool
	queue        *sim.Queue

	// The fields below are guarded by set.mu.

	// removed marks a cubic its set no longer holds. It never starts,
	// ticks or expires again.
	removed bool
	running bool
	// run numbers the starts and stops of the tick. A tick carries the
	// number it was armed under, so one whose run was stopped, and maybe
	// started again, while it was under way neither casts nor arms a
	// second chain of ticks.
	run    int
	action *sim.Timer
	// life numbers the lifetimes granted, so an expiry already under way
	// when a new grant extends the cubic does not end it.
	life   int
	expiry *sim.Timer
}

// SetHost wires the owner the cubics act for. It is called once, before the
// owner is published into the world.
func (s *Set) SetHost(h Host) { s.host = h }

// Grant admits the cubic g describes, or, when one of its id is active,
// restarts that one's lifetime and leaves the rest of it alone. added reports
// which. A new cubic first evicts the oldest one when more than maxSlots are
// active. The Life Cubic starts ticking at once; every other kind waits for
// its owner to enter combat stance (Start).
func (s *Set) Grant(g Grant, givenByOther bool, maxSlots int) (added bool) {
	var q *sim.Queue
	if s.host != nil {
		q = s.host.Queue()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	var c *Cubic
	if i := slices.IndexFunc(s.cubics, func(c *Cubic) bool { return c.grant.ID == g.ID }); i >= 0 {
		c = s.cubics[i]
	} else {
		if len(s.cubics) > 0 && len(s.cubics) > maxSlots {
			s.cubics[0].retireLocked()
			s.cubics = slices.Delete(s.cubics, 0, 1)
		}
		c = &Cubic{set: s, grant: g, givenByOther: givenByOther, queue: q}
		s.cubics = append(s.cubics, c)
		added = true
	}
	c.extendLocked(g)
	if g.ID == Life {
		c.startLocked()
	}
	return added
}

// IDs returns the ids of the active cubics, oldest grant first.
func (s *Set) IDs() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]int, len(s.cubics))
	for i, c := range s.cubics {
		ids[i] = c.ID()
	}
	return ids
}

// Active returns the active cubics, oldest grant first.
func (s *Set) Active() []*Cubic {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.cubics)
}

// RemoveAll removes every cubic and reports whether there was any. It tells
// no one.
func (s *Set) RemoveAll() bool {
	return s.removeWhere(func(*Cubic) bool { return true })
}

// RemoveGivenByOthers removes the cubics another player granted, leaving the
// owner's own, and reports whether there was any. It tells no one.
func (s *Set) RemoveGivenByOthers() bool {
	return s.removeWhere(func(c *Cubic) bool { return c.givenByOther })
}

// removeWhere removes the cubics match picks, which it calls with mu held.
func (s *Set) removeWhere(match func(*Cubic) bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := len(s.cubics)
	s.cubics = slices.DeleteFunc(s.cubics, func(c *Cubic) bool {
		if !match(c) {
			return false
		}
		c.retireLocked()
		return true
	})
	return len(s.cubics) < before
}

// Halt stops every cubic's timers and keeps the cubics listed, for an owner
// that is leaving the world.
func (s *Set) Halt() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.cubics {
		c.stopLocked()
		stopTimer(c.expiry)
	}
}

// end removes the cubics match picks, if they are still active, and tells the
// owner's observers.
func (s *Set) end(match func(*Cubic) bool) {
	if s.removeWhere(match) {
		s.host.Emit(event.CubicsChanged{})
	}
}
