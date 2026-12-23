package manager

import (
	"bytes"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

// arrivalLogWalker is a route walker over one two-node route starting where
// the walker under test stands, so its first walk is accepted whatever it can
// do and the arrival asks for the walk on to the second node.
func arrivalLogWalker(t *testing.T, from location.Location) *task.Walker {
	t.Helper()
	next := location.Location{X: from.X + 500, Y: from.Y, Z: from.Z}
	routes := route.WalkerRoutes{"r": {"n": {{Location: from}, {Location: next}}}}
	walker, err := task.NewWalker(routes, alwaysOpenPath{}, time.Now, nil)
	if err != nil {
		t.Fatalf("NewWalker() error: %v", err)
	}
	return walker
}

// checkArrivalLog emits an arrival twice: with the walker refusing the walk on,
// which is one debug line, then with its route gone, which stays a warning.
func checkArrivalLog(t *testing.T, sink event.Sink, walker *task.Walker, buf *bytes.Buffer, id int32) {
	t.Helper()
	type logLine struct {
		Level    string `json:"level"`
		Error    string `json:"error"`
		ObjectID int32  `json:"object_id"`
		Step     string `json:"step"`
	}
	arrive := func() (line logLine) {
		t.Helper()
		buf.Reset()
		sink.Emit(event.Arrived{})
		// Unmarshal refuses a second line.
		if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
			t.Fatalf("arrival log = %q, want one line: %v", buf.String(), err)
		}
		return line
	}

	if got := arrive(); got.Level != "debug" || got.Step != "route arrived" || got.ObjectID != id || got.Error == "" {
		t.Errorf("refused walk logged %+v, want a debug line for actor %d", got, id)
	}

	walker.SetRoutes(nil, nil)
	if got := arrive(); got.Level != "warn" {
		t.Errorf("missing route logged %+v, want a warning", got)
	}
}

func TestHostileArrivalRefusedWalkLogsDebug(t *testing.T) {
	// An NPC with no speed refuses every walk off its own cell.
	inst := &npc.Instance{ObjectID: 7, Template: &npc.Template{ID: 9001, Type: "Monster"}, Kind: npc.KindMonster}
	state := world.New()
	var buf bytes.Buffer
	log := zerolog.New(&buf)
	nop := zerolog.Nop()
	hostile, walkerRef, err := newLiveHostile(inst, 0, blockedHomeGeo{}, task.NewPositionUpdates(state), &nop, nil, &actorcast.EffectHandlers{}, nil, 0, nil, nil, npcQueues().NewQueue("npc"))
	if err != nil {
		t.Fatalf("newLiveHostile() error: %v", err)
	}
	hostile.Attach(npc.Runtime{World: state, Sink: &event.Recorder{}})

	walker := arrivalLogWalker(t, walkerRef.Position())
	if err := walker.StartRoute(walkerRef, "r", "n"); err != nil {
		t.Fatalf("StartRoute() error: %v", err)
	}
	var routeMove atomic.Bool
	routeMove.Store(true)
	control := &hostileControl{hostile: hostile, move: walkerRef.moveCtl, walker: walker, walkerRef: walkerRef, routeMove: &routeMove, log: &log}

	checkArrivalLog(t, control, walker, &buf, 7)
}

func TestFolkArrivalRefusedWalkLogsDebug(t *testing.T) {
	inst, err := npc.NewInstance(8, &npc.Template{ID: 31677, TemplateID: 31677, Type: "Folk", Level: 70, HPMax: 2444, WalkSpeed: 50, CanMove: true})
	if err != nil {
		t.Fatal(err)
	}
	folk, err := npc.NewFolk(inst)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := folk.EnableMovement(npc.FolkMovement{Geo: fakeGeo{}, Queue: npcQueues().NewQueue("npc"), World: world.New()})
	if err != nil {
		t.Fatal(err)
	}

	walker := arrivalLogWalker(t, ref.Position())
	if err := walker.StartRoute(ref, "r", "n"); err != nil {
		t.Fatalf("StartRoute() error: %v", err)
	}
	// From here on the NPC refuses to walk: its movement is disabled.
	inst.Template.CanMove = false
	var buf bytes.Buffer
	log := zerolog.New(&buf)

	checkArrivalLog(t, &folkControl{walker: walker, ref: ref, log: &log}, walker, &buf, 8)
}
