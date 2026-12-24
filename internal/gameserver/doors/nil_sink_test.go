package doors

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/staticobject"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/rs/zerolog"
)

// A nil sink factory silently disables every client broadcast for the doors
// spawned. Broadcasts report no error to detect it by, so the wiring gap has
// to be loud at construction instead.

func TestNewWorldObjectsRequiresSinkFactory(t *testing.T) {
	doors, err := door.NewTable(nil)
	if err != nil {
		t.Fatalf("door.NewTable(): %v", err)
	}
	statics, err := staticobject.NewTable(nil)
	if err != nil {
		t.Fatalf("staticobject.NewTable(): %v", err)
	}
	doorTimers, err := task.NewDoor(doorTimerRecorder{}, time.Now)
	if err != nil {
		t.Fatalf("NewDoor: %v", err)
	}
	geo, _, _ := newDoorGeo(t)

	if _, err := NewWorldObjects(doors, statics, &worldObjectIDs{next: 1000}, geo, world.New(), doorTimers, task.NewDoorRegen(nil), nil, zerolog.Nop()); err == nil {
		t.Fatal("NewWorldObjects() with no door sink factory error = nil, want a wiring error")
	}
}

// discardDoorSinks gives every door a sink that drops its events, for tests
// that do not watch door broadcasts.
func discardDoorSinks(*door.Object) event.Sink { return discardSink{} }

type discardSink struct{}

func (discardSink) Emit(event.Event) {}
