package manager

import (
	"sync"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
)

// doorStatusLog records the statuses each door object broadcast. Every Emit
// takes and releases doorMu first, so a broadcast made under it hangs.
type doorStatusLog struct {
	objects *WorldObjects

	mu     sync.Mutex
	byDoor map[*door.Object][]event.DoorStatusChanged
}

type doorStatusLogSink struct {
	log *doorStatusLog
	obj *door.Object
}

func (s doorStatusLogSink) Emit(ev event.Event) {
	s.log.objects.doorMu.Lock()
	s.log.objects.doorMu.Unlock() //nolint:staticcheck // taken only to prove it is free
	status, ok := ev.(event.DoorStatusChanged)
	if !ok {
		return
	}
	s.log.mu.Lock()
	defer s.log.mu.Unlock()
	s.log.byDoor[s.obj] = append(s.log.byDoor[s.obj], status)
}

// logDoorStatuses has every door of objects, standing or reloaded later,
// broadcast into the returned log.
func logDoorStatuses(objects *WorldObjects) *doorStatusLog {
	log := &doorStatusLog{objects: objects, byDoor: make(map[*door.Object][]event.DoorStatusChanged)}
	objects.newSink = func(obj *door.Object) event.Sink { return doorStatusLogSink{log: log, obj: obj} }
	for _, obj := range objects.Doors() {
		obj.Attach(objects.newSink(obj))
	}
	return log
}

// raceDoorWork runs every work rounds times at once and fails the test if
// they do not all finish.
func raceDoorWork(t *testing.T, rounds int, works ...func()) {
	t.Helper()
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, work := range works {
		wg.Go(func() {
			<-start
			for range rounds {
				work()
			}
		})
	}
	close(start)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("the door changes did not finish: a door lock is held across an effect")
	}
}

// Two changes of one door reach observers in the order they were decided,
// each with the state it left: hits never show the HP rising, and each
// status differs from the one before by the one change it reports.
func TestDoorChangesBroadcastInDecisionOrder(t *testing.T) {
	tmpl := &door.Template{ID: 19210001, Name: "gate", Kind: door.KindDoor, Level: 1}
	objects, _, _, _, _ := newTestWorldObjects(t, tmpl)
	objects.UpgradeDoor(tmpl.ID, 1000)
	log := logDoorStatuses(objects)
	gate, _ := objects.Door(tmpl.ID)
	last := gate.Status()

	hit := func() { objects.TakeDoorHP(tmpl.ID, 1) }
	raceDoorWork(
		t, 2000, hit, hit,
		func() { objects.SetDoorOpen(tmpl.ID, true) },
		func() { objects.SetDoorOpen(tmpl.ID, false) },
	)

	statuses := log.byDoor[gate]
	for i, got := range statuses {
		want := last
		if got.HP == last.HP {
			want.Opened = !last.Opened
		} else {
			want.HP--
		}
		want.Damage = got.Damage
		if got != want {
			t.Fatalf("status %d = %+v after %+v, want one change", i, got, last)
		}
		last = got
	}
	if want := gate.Status(); last != want || want.HP != 100*1000-4000 {
		t.Fatalf("last status = %+v, door is %+v after 4000 hits of 1", last, want)
	}
}

// Toggling, breaking, reviving and reloading a door at once leaves its
// geodata, its last broadcast and the world in step with the door standing,
// and no broadcast is made with the door lock held.
func TestDoorToggledDamagedAndReloadedAtOnce(t *testing.T) {
	tmpl := &door.Template{ID: 19210001, Name: "gate", Kind: door.KindDoor, Level: 1, OpenTime: 30, CloseTime: 60}
	objects, geo, doorX, doorY, _ := newTestWorldObjects(t, tmpl)
	table, err := door.NewTable([]*door.Template{tmpl})
	if err != nil {
		t.Fatalf("door table: %v", err)
	}
	log := logDoorStatuses(objects)

	for round := range 500 {
		raceDoorWork(
			t, 4,
			func() { objects.SetDoorOpen(tmpl.ID, true) },
			func() { objects.SetDoorOpen(tmpl.ID, false) },
			func() { objects.TakeDoorHP(tmpl.ID, 60) },
			func() { objects.ReviveDoor(tmpl.ID, 0.7) },
			func() { objects.RespawnDoor(tmpl.ID, 0.7, true) },
			func() {
				if err := objects.ReloadDoors(table); err != nil {
					t.Errorf("ReloadDoors: %v", err)
				}
			},
		)

		gate, _ := objects.Door(tmpl.ID)
		blocked := !geo.CanMove(doorX, doorY, 0, engine.WorldX(1), doorY, 0)
		if want := !gate.Opened() && !gate.Dead(); blocked != want {
			t.Fatalf("round %d: geodata blocked=%v with the door opened=%v dead=%v", round, blocked, gate.Opened(), gate.Dead())
		}
		for obj, statuses := range log.byDoor {
			if last, want := statuses[len(statuses)-1], obj.Status(); last != want {
				t.Fatalf("round %d: door object %d last broadcast %+v, but it is %+v", round, obj.ObjectID(), last, want)
			}
			if _, inWorld := objects.state.Object(obj.ObjectID()); inWorld != (obj == gate) {
				t.Fatalf("round %d: door object %d in the world = %v, standing = %v", round, obj.ObjectID(), inWorld, obj == gate)
			}
		}
		clear(log.byDoor)
	}
}
