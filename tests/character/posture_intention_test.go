package character

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/staticobject"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

func TestStandRequestWaitsForSitDown(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)

	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	c.Send(encodeRequestChangeWaitType(true))
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeChangeWaitType || frame[0] == serverpackets.OpcodeActionFailed {
			t.Fatalf("stand answered during sit-down with opcode %#x", frame[0])
		}
	}
	srv.Advance(t, 2500*time.Millisecond)
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "queued stand")
}

func TestMoveRequestWaitsForStandUp(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	srv.SettlePosture(t, srv.SoleObjectID(t))
	c.Send(encodeRequestChangeWaitType(true))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "stand")

	target := location.Location{X: 80, Y: 70, Z: 30}
	c.Send(clientwire.MoveBackwardToLocation(target, spawnOrigin, 1))
	mustReadOpcode(t, c, serverpackets.OpcodeActionFailed, "queued move")
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeMoveToLocation {
			t.Fatal("walk started during stand-up")
		}
	}
	srv.Advance(t, 2500*time.Millisecond)
	mustReadOpcode(t, c, serverpackets.OpcodeMoveToLocation, "queued move after stand-up")
}

func TestMoveRequestDuringSitDownIsRejectedAtSettlement(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	c.Send(clientwire.MoveBackwardToLocation(location.Location{X: 80, Y: 70, Z: 30}, spawnOrigin, 1))
	mustReadOpcode(t, c, serverpackets.OpcodeActionFailed, "queued move")
	srv.SettlePosture(t, srv.SoleObjectID(t))
	failed := false
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeMoveToLocation {
			t.Fatal("seated player started queued walk")
		}
		if frame[0] == serverpackets.OpcodeActionFailed {
			failed = true
		}
	}
	if !failed {
		t.Fatal("queued seated walk did not answer ActionFailed at settlement")
	}
}

func TestSitRequestWaitsForStandUp(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	srv.SettlePosture(t, srv.SoleObjectID(t))
	c.Send(encodeRequestChangeWaitType(true))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "stand")
	c.Send(encodeRequestChangeWaitType(false))
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeChangeWaitType || frame[0] == serverpackets.OpcodeActionFailed {
			t.Fatalf("sit answered during stand-up with opcode %#x", frame[0])
		}
	}
	srv.Advance(t, 2500*time.Millisecond)
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "queued sit")
}

func TestQueuedSitKeepsChairSelectedAtRequest(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	first := spawnChair(t, srv, c, nil)
	second := spawnChair(t, srv, c, nil)
	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	srv.SettlePosture(t, srv.SoleObjectID(t))
	c.Send(clientwire.Action(first.ObjectID(), 10, 20, 30, false))
	mustReadOpcode(t, c, serverpackets.OpcodeMyTargetSelected, "select first chair")
	c.Send(encodeRequestChangeWaitType(true))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "stand")
	c.Send(encodeRequestChangeWaitType(false))
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeChangeWaitType {
			t.Fatal("queued sit ran before stand-up settled")
		}
	}
	c.Send(clientwire.Action(second.ObjectID(), 10, 20, 30, false))
	mustReadOpcode(t, c, serverpackets.OpcodeMyTargetSelected, "select second chair")
	srv.Advance(t, 2500*time.Millisecond)
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "queued sit")
	mustReadOpcode(t, c, serverpackets.OpcodeChairSit, "first chair sit")
	if !first.Busy() || second.Busy() {
		t.Fatalf("queued sit claimed first=%t second=%t, want true/false", first.Busy(), second.Busy())
	}
}

func TestChairReleasedAfterStandUp(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	chair := spawnChair(t, srv, c, nil)
	sitOnChair(t, c, nil, chair)
	srv.SettlePosture(t, srv.SoleObjectID(t))
	c.Send(encodeRequestChangeWaitType(true))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "stand from chair")
	if !chair.Busy() {
		t.Fatal("chair freed before stand-up settled")
	}
	if !srv.DrivesClock() {
		// The wall clock cannot hold the stand-up's last millisecond.
		srv.AdvanceUntil(t, "chair release", func() bool { return !chair.Busy() })
		return
	}
	srv.Advance(t, 2499*time.Millisecond)
	if !chair.Busy() {
		t.Fatal("chair freed during stand-up")
	}
	srv.Advance(t, time.Millisecond)
	if chair.Busy() {
		t.Fatal("chair still busy after stand-up settled")
	}
}

func TestDamageDuringSitDownDoesNotStandPlayer(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	objID := srv.SoleObjectID(t)
	actor, ok := srv.State.Player(objID)
	if !ok {
		t.Fatal("player missing")
	}
	posture := actor.(interface {
		SittingNow() bool
		StandingNow() bool
		Seated() bool
	})
	hit := actor.(interface {
		ReduceHP(float64, attackable.Combatant, modelskill.Definition)
	})

	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	hit.ReduceHP(1, nil, modelskill.Definition{})
	if !posture.SittingNow() || posture.StandingNow() {
		t.Fatal("hit stood the player during sit-down")
	}
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeChangeWaitType {
			t.Fatal("hit broadcast a stand during sit-down")
		}
	}
	srv.SettlePosture(t, srv.SoleObjectID(t))
	if !posture.Seated() {
		t.Fatal("player did not finish sitting down")
	}
	hit.ReduceHP(1, nil, modelskill.Definition{})
	if !posture.StandingNow() {
		t.Fatal("hit did not stand the seated player")
	}
}

func TestChairInteractAfterStandUpDoesNotSit(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	chair := spawnChair(t, srv, c, nil)
	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	srv.SettlePosture(t, srv.SoleObjectID(t))
	c.Send(clientwire.Action(chair.ObjectID(), 10, 20, 30, false))
	mustReadOpcode(t, c, serverpackets.OpcodeMyTargetSelected, "select chair")
	c.Send(encodeRequestChangeWaitType(true))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "stand")
	c.Send(clientwire.Action(chair.ObjectID(), 10, 20, 30, false))
	mustReadOpcode(t, c, serverpackets.OpcodeActionFailed, "queued chair interact")
	if chair.Busy() {
		t.Fatal("chair claimed during stand-up")
	}
	srv.SettlePosture(t, srv.SoleObjectID(t))
	failed := false
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		switch frame[0] {
		case serverpackets.OpcodeActionFailed:
			failed = true
		case serverpackets.OpcodeChangeWaitType, serverpackets.OpcodeChairSit:
			t.Fatalf("queued chair interact seated the player: %x", frame[0])
		}
	}
	if !failed || chair.Busy() {
		t.Fatalf("queued chair interact: ActionFailed=%t, chair busy=%t", failed, chair.Busy())
	}
}

func TestTownMapInteractWaitsForStandUp(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	mapObject, err := staticobject.NewObject(srv.NewObjectID(), &staticobject.Template{
		ID: 24180018, Location: spawnOrigin, Type: staticobject.MapType, Texture: "testmap",
	})
	if err != nil {
		t.Fatal(err)
	}
	srv.State.Spawn(mapObject, spawnOrigin.X, spawnOrigin.Y, spawnOrigin.Z, 0)
	mustReadOpcode(t, c, serverpackets.OpcodeStaticObjectInfo, "town map StaticObjectInfo")
	drainQuiet(t, c)
	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	srv.SettlePosture(t, srv.SoleObjectID(t))
	c.Send(clientwire.Action(mapObject.ObjectID(), 10, 20, 30, false))
	mustReadOpcode(t, c, serverpackets.OpcodeMyTargetSelected, "select town map")
	c.Send(encodeRequestChangeWaitType(true))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "stand")
	c.Send(clientwire.Action(mapObject.ObjectID(), 10, 20, 30, false))
	mustReadOpcode(t, c, serverpackets.OpcodeActionFailed, "queued town map interact")
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeShowTownMap {
			t.Fatal("town map opened during stand-up")
		}
	}
	srv.Advance(t, 2500*time.Millisecond)
	mustReadOpcode(t, c, serverpackets.OpcodeShowTownMap, "town map after stand-up")
}

func TestChairInteractDuringSitDownIsRejectedAtSettlement(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	chair := spawnChair(t, srv, c, nil)
	c.Send(encodeRequestChangeWaitType(false))
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "sit")
	c.Send(clientwire.Action(chair.ObjectID(), 10, 20, 30, false))
	mustReadOpcode(t, c, serverpackets.OpcodeMyTargetSelected, "select chair")
	c.Send(clientwire.Action(chair.ObjectID(), 10, 20, 30, false))
	mustReadOpcode(t, c, serverpackets.OpcodeActionFailed, "queued chair interact")
	srv.SettlePosture(t, srv.SoleObjectID(t))
	failed := false
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeChairSit {
			t.Fatal("seated player claimed chair")
		}
		failed = failed || frame[0] == serverpackets.OpcodeActionFailed
	}
	if !failed || chair.Busy() {
		t.Fatalf("seated chair interaction: ActionFailed=%t, chair busy=%t", failed, chair.Busy())
	}
}

func TestStandRequestDuringFakeDeathGetUpAnswersAtSettlement(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1))
	c := srv.Client
	enterWorld(t, c)
	drainQuiet(t, c)
	actor, ok := srv.State.Player(srv.SoleObjectID(t))
	if !ok {
		t.Fatal("player missing")
	}
	fake := actor.(interface {
		StartFakeDeath() bool
		StopFakeDeath() bool
		StandingNow() bool
		SittingNow() bool
	})
	fake.StartFakeDeath()
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "fake death")
	// The lie-down lasts 3000ms over the movement speed multiplier; a get-up
	// started before it ends would leave the player seated when it does.
	srv.AdvanceUntil(t, "fake-death lie-down ended", func() bool { return !fake.SittingNow() })
	fake.StopFakeDeath()
	mustReadOpcode(t, c, serverpackets.OpcodeChangeWaitType, "fake death get-up")
	if !fake.StandingNow() {
		t.Fatal("get-up transition did not start")
	}
	c.Send(encodeRequestChangeWaitType(true))
	for _, frame := range testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList))
	}, serverpackets.OpcodeItemList) {
		if frame[0] == serverpackets.OpcodeActionFailed {
			t.Fatal("stand request answered during get-up")
		}
	}
	srv.Advance(t, 2500*time.Millisecond)
	mustReadOpcode(t, c, serverpackets.OpcodeActionFailed, "queued stand rejection")
}
