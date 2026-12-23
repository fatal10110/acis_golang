package task

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/geo/walk"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

// TestWalkerTickRefusedWalkLogsDebug pins the levels of the route tick: a walk
// the actor refuses, asked for again every tick, is one debug line naming the
// actor and the step, while a fault in the route data stays an error.
func TestWalkerTickRefusedWalkLogsDebug(t *testing.T) {
	self := &walkerCtlSelf{}
	// A walker with no speed refuses every walk off its own cell.
	mover, err := move.NewCreatureMove(location.Location{}, 0, routedGeo{}, move.WithQueue(sim.NewInline(time.Unix(0, 0)).NewQueue("walker")))
	if err != nil {
		t.Fatal(err)
	}
	ctl, err := move.NewController(mover, self, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ctl.Stop)
	actor := &controllerWalker{self: self, ctl: ctl}

	now := time.Unix(0, 0)
	routes := route.WalkerRoutes{"r": {"n": {{Location: location.Location{X: 500}}}}}
	w, err := NewWalker(routes, wrapBlockedPath{}, func() time.Time { return now }, nil)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	w.log = zerolog.New(&buf)
	if err := w.StartRoute(actor, "r", "n"); err == nil {
		t.Fatal("StartRoute() error = nil, want the walk refused")
	}

	type logLine struct {
		Level    string `json:"level"`
		Error    string `json:"error"`
		ObjectID int32  `json:"object_id"`
		Step     string `json:"step"`
	}
	tick := func() (line logLine) {
		t.Helper()
		buf.Reset()
		now = now.Add(WalkerTick)
		w.Tick()
		testLoop.Run()
		// Unmarshal refuses a second line.
		if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
			t.Fatalf("tick log = %q, want one line: %v", buf.String(), err)
		}
		return line
	}

	want := "task: walker 1: " + walk.ErrZeroSpeed.Error()
	if got := tick(); got.Level != "debug" || got.Step != "route tick" || got.ObjectID != 1 || got.Error != want {
		t.Errorf("refused walk logged %+v, want a debug line for actor 1 with %q", got, want)
	}

	w.SetRoutes(nil, nil)
	if got := tick(); got.Level != "error" {
		t.Errorf("missing route logged %+v, want an error line", got)
	}
}
