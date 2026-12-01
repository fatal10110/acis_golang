package npc

import (
	"math"
	"sync"
	"sync/atomic"
	"testing"
)

// Concurrent adds to one slot are all counted (#5095).
func TestScratchAddIntCountsConcurrentAdds(t *testing.T) {
	s := NewScratch()
	const adders, each = 8, 100
	var wg sync.WaitGroup
	for range adders {
		wg.Go(func() {
			for range each {
				s.AddInt(IntAI1, 1)
			}
		})
	}
	wg.Wait()
	if got := s.Int(IntAI1); got != adders*each {
		t.Fatalf("slot after %d adds = %d", adders*each, got)
	}
	if got := s.AddInt(IntAI1, -1); got != adders*each-1 {
		t.Fatalf("AddInt returned %d, want the sum %d", got, adders*each-1)
	}
	s.SetInt(IntAI2, math.MaxInt32)
	if got := s.AddInt(IntAI2, 1); got != math.MinInt32 {
		t.Fatalf("AddInt past the top = %d, want it wrapped to %d", got, math.MinInt32)
	}
}

// Concurrent bounded adds stop at the bound together: as many succeed as
// fit, and the slot never passes it, raised or lowered (#5095).
func TestScratchAddIntBoundedStopsAtTheBound(t *testing.T) {
	for _, c := range []struct {
		name               string
		start, delta, bnd  int32
		wantOK, wantResult int32
	}{
		{"up to 10 from 0", 0, 1, 10, 10, 10},
		{"down to 0 from 5", 5, -1, 0, 5, 0},
		{"up by 3 to 10 from 0", 0, 3, 10, 3, 9},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := NewScratch()
			s.SetInt(IntAI0, c.start)
			var ok atomic.Int32
			var wg sync.WaitGroup
			for range 64 {
				wg.Go(func() {
					if _, added := s.AddIntBounded(IntAI0, c.delta, c.bnd); added {
						ok.Add(1)
					}
				})
			}
			wg.Wait()
			if ok.Load() != c.wantOK || s.Int(IntAI0) != c.wantResult {
				t.Fatalf("%d adds succeeded, slot %d; want %d, %d", ok.Load(), s.Int(IntAI0), c.wantOK, c.wantResult)
			}
		})
	}

	s := NewScratch()
	s.SetInt(IntAI0, 4)
	if v, ok := s.AddIntBounded(IntAI0, 1, 5); !ok || v != 5 {
		t.Fatalf("add to the bound = %d, %v; want 5, true", v, ok)
	}
	if v, ok := s.AddIntBounded(IntAI0, 1, 5); ok || v != 5 {
		t.Fatalf("add past the bound = %d, %v; want 5, false", v, ok)
	}
	s.SetInt(IntAI0, math.MaxInt32)
	if v, ok := s.AddIntBounded(IntAI0, 1, math.MaxInt32); ok || v != math.MaxInt32 {
		t.Fatalf("add past the top = %d, %v; want no wrap", v, ok)
	}
}

type scratchHolder struct{ id int32 }

func (h *scratchHolder) ObjectID() int32 { return h.id }

// Of several swaps of one creature slot from the same holder at once, one
// succeeds; a nil old matches an empty slot (#5095).
func TestScratchCompareAndSwapCreatureAdmitsOne(t *testing.T) {
	s := NewScratch()
	if !s.CompareAndSwapCreature(CreatureAI0, nil, nil) {
		t.Fatal("nil to nil on an empty slot failed")
	}
	self := &scratchHolder{id: 1}
	if !s.CompareAndSwapCreature(CreatureAI0, nil, self) {
		t.Fatal("swap of an empty slot failed")
	}
	var won atomic.Int32
	var winner atomic.Pointer[scratchHolder]
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			h := &scratchHolder{id: int32(100 + i)}
			if s.CompareAndSwapCreature(CreatureAI0, self, h) {
				won.Add(1)
				winner.Store(h)
			}
		})
	}
	wg.Wait()
	if won.Load() != 1 || s.Creature(CreatureAI0) != ScratchCreature(winner.Load()) {
		t.Fatalf("%d swaps succeeded, slot holds %v; want one, the winner", won.Load(), s.Creature(CreatureAI0))
	}
	if !s.CompareAndSwapCreature(CreatureAI0, winner.Load(), nil) || s.Creature(CreatureAI0) != nil {
		t.Fatal("swap to nil did not empty the slot")
	}
}

// Of several swaps of the script value from 0 at once, one succeeds.
func TestScratchCompareAndSwapScriptValueAdmitsOne(t *testing.T) {
	s := NewScratch()
	var won atomic.Int32
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			if s.CompareAndSwapScriptValue(0, int32(i+1)) {
				won.Add(1)
			}
		})
	}
	wg.Wait()
	if won.Load() != 1 || s.ScriptValue() == 0 {
		t.Fatalf("%d swaps succeeded, value %d; want one", won.Load(), s.ScriptValue())
	}
}

// Concurrent two-slot claims never overspend either budget: with room for
// two in the first slot and five in the second, claims of one admit two;
// a claim needs both slots below their limits (#5095).
func TestScratchAddIntsBelowKeepsBothBudgets(t *testing.T) {
	s := NewScratch()
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			if s.AddIntsBelow(IntAI3, 2, IntAI4, 5, 1) {
				ok.Add(1)
			}
		})
	}
	wg.Wait()
	if ok.Load() != 2 || s.Int(IntAI3) != 2 || s.Int(IntAI4) != 2 {
		t.Fatalf("%d claims, slots %d and %d, want 2, 2 and 2", ok.Load(), s.Int(IntAI3), s.Int(IntAI4))
	}
	s.SetInt(IntAI3, 1)
	s.SetInt(IntAI4, 4)
	if !s.AddIntsBelow(IntAI3, 2, IntAI4, 5, 2) || s.Int(IntAI3) != 3 || s.Int(IntAI4) != 6 {
		t.Fatalf("a claim of two below both limits = slots %d and %d, want 3 and 6", s.Int(IntAI3), s.Int(IntAI4))
	}
	s.SetInt(IntAI3, 0)
	if s.AddIntsBelow(IntAI3, 2, IntAI4, 5, 1) || s.Int(IntAI3) != 0 {
		t.Fatal("a claim with the second slot at its limit added")
	}
}
