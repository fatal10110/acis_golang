package pets

import (
	"math"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// servitorTrip is a servitor owner that walked far from the world's
// origin, more than one region, before anything else, and every frame its
// client read since.
type servitorTrip struct {
	*servitorOwner
	frames [][]byte
}

// bootFarServitorOwner boots a servitor owner with the AI task and walks it
// 6000 along X, away from the world's origin.
func bootFarServitorOwner(t *testing.T) *servitorTrip {
	t.Helper()
	o := &servitorTrip{servitorOwner: bootServitorOwner(t, gameservertest.WithAITask())}
	o.walk(t, 6000)
	o.frames = nil
	return o
}

// walk sends the owner dx along X in legs short enough to finish within
// AdvanceUntil's bound, with an AI think after each so a following summon
// keeps up, collecting every frame read on the way.
func (o *servitorTrip) walk(t *testing.T, dx int) {
	t.Helper()
	for dx > 0 {
		leg := min(dx, 500)
		dx -= leg
		x, y, z := o.srv.PlayerPosition(t, o.id)
		dest := x + leg
		o.client.Send(encodeMoveBackwardToLocation(int32(dest), int32(y), int32(z)))
		o.srv.AdvanceUntil(t, "owner reaching the walk destination", func() bool {
			o.collect(t)
			ox, _, _ := o.srv.PlayerPosition(t, o.id)
			return ox == dest
		})
		o.think(t)
	}
}

// think lets one AI interval pass and runs the AI cycle it ends with.
func (o *servitorTrip) think(t *testing.T) {
	t.Helper()
	o.srv.Advance(t, task.AITick)
	if err := o.srv.AI.Tick(); err != nil {
		t.Fatalf("AI.Tick() = %v", err)
	}
	o.srv.Settle(t)
	o.collect(t)
}

func (o *servitorTrip) collect(t *testing.T) {
	t.Helper()
	o.frames = append(o.frames, drainFrames(t, o.client)...)
}

// requireServitorKept fails when the owner was told to delete its servitor.
func (o *servitorTrip) requireServitorKept(t *testing.T, servitor *summon.Actor) {
	t.Helper()
	if at, _ := framesAbout(o.frames, serverpackets.OpcodeDeleteObject, servitor.ObjectID()); len(at) > 0 {
		t.Fatalf("owner read DeleteObject of its live servitor at frames %v of %x", at, frameOpcodes(o.frames))
	}
}

// moveOrigins returns the origins of the MoveToLocation frames about id.
func moveOrigins(frames [][]byte, id int32) []location.Location {
	_, moves := framesAbout(frames, serverpackets.OpcodeMoveToLocation, id)
	origins := make([]location.Location, 0, len(moves))
	for _, f := range moves {
		r := wire.NewReader(f[1:])
		r.ReadInt32()
		r.ReadInt32()
		r.ReadInt32()
		r.ReadInt32()
		origins = append(origins, location.Location{X: int(r.ReadInt32()), Y: int(r.ReadInt32()), Z: int(r.ReadInt32())})
	}
	return origins
}

// TestServitorFollowsOwnerWalkingAway summons a servitor far from the
// world's origin, then walks the owner off, across region borders. The
// servitor's first follow walk sets out from where it was summoned, it keeps
// up with its owner, and the owner never forgets it.
func TestServitorFollowsOwnerWalkingAway(t *testing.T) {
	t.Parallel()
	o := bootFarServitorOwner(t)
	servitor := o.summonServitor(t)
	sx, sy, sz := servitor.Position()
	spawned := location.Location{X: sx, Y: sy, Z: sz}

	o.walk(t, 250)
	origins := moveOrigins(o.frames, servitor.ObjectID())
	if len(origins) == 0 {
		t.Fatalf("owner frames %x hold no servitor follow walk", frameOpcodes(o.frames))
	}
	if origins[0] != spawned {
		t.Fatalf("servitor's first follow walk sets out from %v, want its summon point %v", origins[0], spawned)
	}

	o.walk(t, 2500)
	for range 10 {
		o.think(t)
	}
	o.requireServitorKept(t, servitor)
	ox, oy, _ := o.srv.PlayerPosition(t, o.id)
	px, py, _ := servitor.Position()
	if d := math.Hypot(float64(ox-px), float64(oy-py)); d >= petCloseToOwner {
		t.Fatalf("servitor %v from its owner after the walk, want it within %d", d, petCloseToOwner)
	}
}

// TestServitorSummonedAfterOwnerWalkedAttacksOnOrder summons a servitor
// once its owner walked far from the world's origin, then orders it onto a
// monster 250 away: the servitor goes for it and swings, and the owner
// never forgets it.
func TestServitorSummonedAfterOwnerWalkedAttacksOnOrder(t *testing.T) {
	t.Parallel()
	o := bootFarServitorOwner(t)
	servitor := o.summonServitor(t)
	x, y, z := o.srv.PlayerPosition(t, o.id)
	hostile := o.srv.SpawnHostileNPCAt(t, location.Location{X: x + 250, Y: y, Z: z})
	drainUntilQuiet(t, o.client)

	o.client.Send(clientwire.Action(hostile.ObjectID(), int32(x), int32(y), int32(z), false))
	drainUntilQuiet(t, o.client)
	o.client.Send(encodeRequestActionUse(servitorAttackAction, false))
	o.srv.AdvanceUntil(t, "the servitor's swing", func() bool {
		o.collect(t)
		at, _ := framesAbout(o.frames, serverpackets.OpcodeAttack, servitor.ObjectID())
		return len(at) > 0
	})
	o.requireServitorKept(t, servitor)
}
