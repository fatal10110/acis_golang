package script

import (
	"sync"
	"sync/atomic"
	"testing"
)

// race runs claim on n goroutines at once and returns how many succeeded.
func race(n int, claim func(i int) bool) int32 {
	var won atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range n {
		wg.Go(func() {
			<-start
			if claim(i) {
				won.Add(1)
			}
		})
	}
	close(start)
	wg.Wait()
	return won.Load()
}

// Of several takes of one flag at once, one succeeds (#5095).
func TestBoolCellCompareAndSwapAdmitsOne(t *testing.T) {
	var c BoolCell
	c.Set(true)
	if won := race(32, func(int) bool { return c.CompareAndSwap(true, false) }); won != 1 || c.Get() {
		t.Fatalf("%d takes succeeded, flag %v; want one, false", won, c.Get())
	}
	if c.CompareAndSwap(true, true) {
		t.Fatal("a swap from a value the cell does not hold succeeded")
	}
}

// Of several reservations of an empty NPC cell at once, one succeeds; the
// reserved cell is not empty and holds no NPC until Set fills it, and a
// Set of nothing or a Clear gives it back (#5095).
func TestNPCCellReserveAdmitsOne(t *testing.T) {
	var c NPCCell
	if won := race(32, func(int) bool { return c.Reserve() }); won != 1 {
		t.Fatalf("%d reservations succeeded, want one", won)
	}
	if c.Empty() || c.Get() != nil || c.SetIfEmpty(newNPCHandle(t, 300, 31524)) {
		t.Fatal("a reserved cell reads empty, holds an NPC, or took a set-if-empty")
	}
	n := newNPCHandle(t, 301, 31524)
	c.Set(n)
	if c.Reserve() || !Same(c.Get(), n) {
		t.Fatal("a filled cell was reserved again or does not hold its NPC")
	}
	c.Clear()
	if !c.Reserve() {
		t.Fatal("a cleared cell could not be reserved")
	}
	c.Set(nil)
	if !c.Empty() || !c.Reserve() {
		t.Fatal("a set of nothing did not give the reservation back")
	}
}

// Of several reservations of one key at once, one succeeds; the key reads
// held, mapped to no NPC, until Set maps it (#5095).
func TestNPCMapCellReserveAdmitsOne(t *testing.T) {
	var c NPCMapCell
	key, other := newNPCHandle(t, 400, 31524), newNPCHandle(t, 401, 31525)
	if won := race(32, func(int) bool { return c.Reserve(key) }); won != 1 {
		t.Fatalf("%d reservations succeeded, want one", won)
	}
	if !c.Has(key) || c.Get(key) != nil {
		t.Fatal("a reserved key does not read held, or maps to an NPC")
	}
	if !c.Reserve(other) {
		t.Fatal("another key could not be reserved")
	}
	value := newNPCHandle(t, 402, 31526)
	c.Set(key, value)
	if !Same(c.Get(key), value) || c.Reserve(key) {
		t.Fatal("a mapped key does not hold its value, or was reserved again")
	}
	c.Delete(other)
	if !c.Reserve(other) {
		t.Fatal("a deleted reservation could not be taken again")
	}
}

// Of several payers swapping an NPC's creature slot from the NPC itself at
// once, one succeeds and the slot holds it (#5095).
func TestNPCCompareAndSwapSlotAdmitsOne(t *testing.T) {
	self := newNPCHandle(t, 500, 31524)
	self.SetSlot(SlotCreature0, self)
	payers := make([]*NPC, 16)
	for i := range payers {
		payers[i] = newNPCHandle(t, int32(501+i), 31525)
	}
	var winner atomic.Int32
	if won := race(len(payers), func(i int) bool {
		if self.CompareAndSwapSlot(SlotCreature0, self, payers[i]) {
			winner.Store(int32(i))
			return true
		}
		return false
	}); won != 1 {
		t.Fatalf("%d swaps succeeded, want one", won)
	}
	if !Same(self.Slot(SlotCreature0), payers[winner.Load()]) {
		t.Fatal("the slot does not hold the winning payer")
	}
}
