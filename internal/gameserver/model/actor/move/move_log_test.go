package move

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/shared/geo/walk"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// stuckController is a controller whose actor has no speed, so every walk it
// requests is rejected with walk.ErrZeroSpeed.
func stuckController(t *testing.T, self Actor, log *bytes.Buffer) *Controller {
	t.Helper()
	mover, err := NewCreatureMove(location.Location{}, 0, staticGeo{canMove: true}, WithQueue(newMoveClock().q))
	if err != nil {
		t.Fatal(err)
	}
	controller, err := NewController(mover, self, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	logger := zerolog.New(log)
	controller.SetLogger(&logger)
	return controller
}

func TestControllerTracesDroppedMoveErrors(t *testing.T) {
	far := location.Location{X: 1000}
	target := &followTarget{x: 1000}
	player := func() Actor { return &playerFollowSelf{} }
	npc := func() Actor { return &summonFollowSelf{} }
	for _, tc := range []struct {
		step    string
		self    func() Actor
		request func(*Controller)
	}{
		{"move to location", npc, func(c *Controller) { _, _ = c.MoveToLocation(far) }},
		{"move straight to location", npc, func(c *Controller) { _, _ = c.MoveStraightToLocation(far) }},
		{"move to pawn", npc, func(c *Controller) { c.MoveToPawn(target, 0) }},
		{"move home", npc, func(c *Controller) { _ = c.MoveHome(far) }},
		{"offensive follow", npc, func(c *Controller) { _, _ = c.MaybeStartOffensiveFollow(target, 40) }},
		{"offensive follow", player, func(c *Controller) { _, _ = c.MaybeStartOffensiveFollow(target, 40) }},
		{"friendly follow", npc, func(c *Controller) { _, _ = c.MaybeStartFriendlyFollow(target, 40) }},
		{"friendly follow", player, func(c *Controller) { _, _ = c.MaybeStartFriendlyFollow(target, 40) }},
	} {
		var buf bytes.Buffer
		tc.request(stuckController(t, tc.self(), &buf))

		var line struct {
			Level    string `json:"level"`
			Error    string `json:"error"`
			ObjectID int32  `json:"object_id"`
			Step     string `json:"step"`
		}
		if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
			t.Errorf("%s: logged %q, want exactly one line: %v", tc.step, buf.String(), err)
			continue
		}
		if line.Level != "debug" || line.Step != tc.step || line.ObjectID != 1 || line.Error != walk.ErrZeroSpeed.Error() {
			t.Errorf("%s: logged %+v, want a debug line for actor 1 with %q", tc.step, line, walk.ErrZeroSpeed)
		}
	}
}

func TestControllerRefusedMoveIsSilent(t *testing.T) {
	var buf bytes.Buffer
	controller := stuckController(t, &summonFollowSelf{tickerOwnedFollowSelf{playerFollowSelf{disabled: true}}}, &buf)
	var target attackable.Combatant = &followTarget{x: 1000}

	_, _ = controller.MaybeStartOffensiveFollow(target, 40)
	_, _ = controller.MaybeStartFriendlyFollow(target, 40)
	controller.HoldOffensiveFollow(target, 40)

	if got := buf.String(); got != "" {
		t.Fatalf("logged = %q, want nothing for an actor that cannot move", got)
	}
}

func TestTraceErrorAllocatesNothingWithDebugOff(t *testing.T) {
	log := zerolog.New(io.Discard).Level(zerolog.InfoLevel)
	err := errors.New("cause")
	for name, logger := range map[string]*zerolog.Logger{"info level": &log, "no logger": nil, "zero logger": {}} {
		if got := testing.AllocsPerRun(100, func() { TraceError(logger, 1, "step", err) }); got != 0 {
			t.Errorf("%s: allocations = %v, want 0", name, got)
		}
	}
}
