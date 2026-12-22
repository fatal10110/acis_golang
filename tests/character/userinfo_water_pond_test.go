package character

import (
	"math"
	"testing"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// The Talking Island pond (17_25_water1, top at Z -3779) and two points the
// live bot scenario of #5590 visits. pondShore is dry ground in the real
// geodata (-3400). pondShore2 lies over the pond (real ground -3888); it is
// above the water only on the flat -3400 geodata this test runs on, which
// makes it the first point out of the water zone on the way to pondShore.
var (
	pondFloor  = location.Location{X: -89204, Y: 246347, Z: -3800}
	pondShore  = location.Location{X: -86472, Y: 249421, Z: -3400}
	pondShore2 = location.Location{X: -88900, Y: 246600, Z: -3400}
)

// TestTalkingIslandPondUserInfoMultiplierFollowsWater replays the live
// scenario of #5590 against the datapack's water zones: every UserInfo,
// including the first one of a session, carries the multiplier of the water
// state the player is in when it is sent, and leaving the pond resends the
// land multiplier.
func TestTalkingIslandPondUserInfoMultiplierFollowsWater(t *testing.T) {
	t.Parallel()
	zones, err := gamexml.LoadZones(datapack.Path(t, "data", "xml", "zones"))
	if err != nil {
		t.Fatal(err)
	}
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacterAt("Newbie", 5, 0, pondShore),
		gameservertest.WithWantChars(1),
		gameservertest.WithZones(zones),
		gameservertest.WithGeo(gameservertest.FlatGeo{Z: pondShore.Z}),
	)
	objID := srv.SoleObjectID(t)
	c := srv.Client
	c.Send(encodeRequestGameStart(0))
	c.Read() // SSQInfo
	c.Read() // CharSelected
	c.Send(encodeEnterWorld())
	character, _ := soleOnlineCharacter(t, srv)
	land, swim := waterMults(t, character)
	assertBurstMult(t, "login on the shore", readUntilQuiet(c), land)

	character.TeleportTo(pondFloor.X, pondFloor.Y, pondFloor.Z, 0)
	readUntilQuiet(c)
	assertBurstMult(t, "teleport into the pond", appear(t, c), swim)
	if !character.InWater() {
		t.Fatal("pond floor: character not in the water")
	}

	// Leaving the water zone resends the land multiplier.
	mover := srv.PlayerMove(t, objID)
	sync := func() [][]byte {
		return testsupport.SyncBarrierFrames(t, c, func() { c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestItemList)) }, serverpackets.OpcodeItemList)
	}
	for _, dest := range []location.Location{pondShore2, pondShore} {
		c.Send(clientwire.MoveBackwardToLocation(dest, mover.Position(), 1))
		frames := sync()
		for update := 0; mover.Moving() && update < 3000; update++ {
			srv.TickPositions()
		}
		frames = append(frames, sync()...)
		if dest != pondShore2 {
			continue
		}
		if character.InWater() {
			t.Fatalf("walked out of the pond to %+v: character still in the water", mover.Position())
		}
		all := userInfoSpeedsAmong(t, frames, "leaving the pond")
		if last := all[len(all)-1]; math.Abs(last.moveMult-land) > 1e-5 {
			t.Fatalf("leaving the pond: last UserInfo move multiplier = %v, want land %v", last.moveMult, land)
		}
	}

	// Case 1: the session ends on dry ground over the pond's column.
	c, burst := relogBurst(t, srv, c, objID)
	character, _ = soleOnlineCharacter(t, srv)
	assertBurstMult(t, "relog on the shore", burst, land)

	// Case 2: the session ends in the pond; the player then idles there.
	character.TeleportTo(pondFloor.X, pondFloor.Y, pondFloor.Z, 0)
	readUntilQuiet(c)
	appear(t, c)
	c, burst = relogBurst(t, srv, c, objID)
	character, _ = soleOnlineCharacter(t, srv)
	assertBurstMult(t, "relog in the pond", burst, swim)
	c.Send(encodeValidatePosition(pondFloor))
	for range 50 {
		srv.TickPositions()
	}
	if later := readUntilQuiet(c); firstOpcode(later, serverpackets.OpcodeUserInfo) >= 0 {
		assertBurstMult(t, "idling in the pond", later, swim)
	}
	if !character.InWater() {
		t.Fatal("idling in the pond: character left the water")
	}
}
