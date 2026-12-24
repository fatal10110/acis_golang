package summon

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

func mustServitor(t testing.TB, cfg ServitorConfig) *Actor {
	t.Helper()
	a, err := NewServitor(cfg)
	if err != nil {
		t.Fatal(err)
	}
	a.SetQueue(idleQueue())
	return a
}

func mustPet(t testing.TB, cfg PetConfig) *Actor {
	t.Helper()
	a, err := NewPet(cfg)
	if err != nil {
		t.Fatal(err)
	}
	a.SetQueue(idleQueue())
	return a
}

// TestSummonInPeaceZoneReadsItsZones: a summon is in peace while its zones
// hold it there.
func TestSummonInPeaceZoneReadsItsZones(t *testing.T) {
	form, err := zone.NewCuboid(-100, 100, -100, 100, -100, 100)
	if err != nil {
		t.Fatal(err)
	}
	zones := zone.NewIndex()
	zones.Add(zone.NewPeace(1, form))
	pet := mustPet(t, PetConfig{ObjectID: 1, Zones: zones})
	if pet.InPeaceZone() {
		t.Fatal("InPeaceZone() = true before the summon entered its zones")
	}
	pet.EnterZones()
	if !pet.InPeaceZone() {
		t.Fatal("InPeaceZone() = false for a summon inside a peace zone")
	}
}

// idleQueue is a queue on a virtual clock no test advances: timers armed on
// it never fire.
func idleQueue() *sim.Queue { return sim.NewInline(time.Unix(0, 0)).NewQueue("test") }

// TestServitorHasNoPetState: a servitor carries no pet component, and what
// only a pet has reads as absent.
func TestServitorHasNoPetState(t *testing.T) {
	s := mustServitor(t, ServitorConfig{ObjectID: 1, Level: 40, Name: "Shadow"})
	if s.pet != nil {
		t.Fatal("servitor has a pet component")
	}
	s.SetNamed(true)
	s.AddExpAndSp(1000, 10)
	s.SetExp(1000)
	if fed, hungry := s.AddFed(10); fed != 0 || hungry {
		t.Fatalf("AddFed() = %d, %t, want 0, false", fed, hungry)
	}
	if s.IsPet() || s.IsBabyPet() || s.IsNamed() || s.Hungry() || s.CanEatFood(2515) {
		t.Fatal("servitor answers as a pet")
	}
	if s.ControlItemID() != 0 || s.Exp() != 0 || s.SP() != 0 || s.ExpType() != 0 || s.Fed() != 0 {
		t.Fatal("servitor has pet growth or a collar")
	}
	if s.PetInventory() != nil || s.InventoryLimit() != 0 || s.WeightLimit() != 0 || s.WeightPenalty() != 0 {
		t.Fatal("servitor carries items")
	}
	if _, _, ok := s.PetState(); ok {
		t.Fatal("servitor has pet state to save")
	}
}

// TestMoveToMovesEffectsAndClock: the queue a summon moves to is the one its
// effects and its clock use from then on, and an effect list is there to be
// moved before any effect has landed.
func TestMoveToMovesEffectsAndClock(t *testing.T) {
	s := mustServitor(t, ServitorConfig{ObjectID: 1})
	list := s.EffectListIfBuilt()
	if list == nil || list.Queue() != s.Queue() {
		t.Fatal("effect list is not on the summon's first queue")
	}
	next := sim.NewInline(time.Unix(100, 0)).NewQueue("next")
	s.MoveTo(next)
	if s.Queue() != next || list.Queue() != next || s.EffectList() != list {
		t.Fatal("MoveTo left the effects on the old queue")
	}
	if got := s.Now(); !got.Equal(time.Unix(100, 0)) {
		t.Fatalf("Now() = %v, want the new queue's clock", got)
	}
}
