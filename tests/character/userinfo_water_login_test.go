package character

import (
	"math"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/clientpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// relogBurst logs the character out on c, logs it in again on a new
// connection and returns that connection with its enter-world burst.
func relogBurst(t *testing.T, srv *gameservertest.Server, c *testsupport.ScriptedClient, objID int32) (*testsupport.ScriptedClient, [][]byte) {
	t.Helper()
	c.Send(encodeSingleOpcode(clientpackets.OpcodeLogout))
	if !c.AwaitClose(5 * time.Second) {
		t.Fatal("server kept the connection open after Logout")
	}
	srv.AdvanceUntil(t, "player left the world", func() bool {
		_, ok := srv.State.Player(objID)
		return !ok
	})
	next := srv.DialClient(t, srv.Account(), 1)
	next.Send(encodeRequestGameStart(0))
	next.Read() // SSQInfo
	next.Read() // CharSelected
	next.Send(encodeEnterWorld())
	return next, readUntilQuiet(next)
}

func onlineCharacter(t *testing.T, srv *gameservertest.Server, objID int32) *player.Character {
	t.Helper()
	obj, ok := srv.State.Player(objID)
	if !ok {
		t.Fatal("player missing from world state")
	}
	character, ok := network.OnlineCharacter(obj)
	if !ok {
		t.Fatalf("player %T is not an online character", obj)
	}
	return character
}

// landMult and swimMult are the movement multipliers a UserInfo whose run
// speed is s.runSpd carries for character on land and in the water.
func landMult(character *player.Character) func(userInfoSpeeds) float64 {
	return func(s userInfoSpeeds) float64 { return float64(float32(character.RunSpeed()) / float32(s.runSpd)) }
}

func swimMult(character *player.Character) func(userInfoSpeeds) float64 {
	return func(s userInfoSpeeds) float64 { return float64(float32(character.SwimSpeed()) / float32(s.runSpd)) }
}

func assertUserInfoMults(t *testing.T, when string, frames [][]byte, want func(userInfoSpeeds) float64) {
	t.Helper()
	for i, s := range userInfoSpeedsAmong(t, frames, when) {
		if w := want(s); math.Abs(s.moveMult-w) > 1e-5 {
			t.Fatalf("%s: UserInfo %d move multiplier = %v, want %v", when, i, s.moveMult, w)
		}
	}
}

// TestLoginAboveWaterAfterSwimmingSendsLandMultiplier: a character whose
// last session swam and then left the water logs in standing above the
// water volume. Its spawn revalidates its zones before the UserInfo, so the
// first UserInfo carries the land movement multiplier (#5590).
func TestLoginAboveWaterAfterSwimmingSendsLandMultiplier(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacterAt("Newbie", 5, 0, location.Location{X: 0, Y: 0, Z: 100}),
		gameservertest.WithWantChars(1),
		gameservertest.WithZones(waterZones(t, -1_000, 1_000)),
	)
	objID := srv.SoleObjectID(t)
	srv.Client.Send(encodeRequestGameStart(0))
	srv.Client.Read() // SSQInfo
	srv.Client.Read() // CharSelected
	srv.Client.Send(encodeEnterWorld())
	burst := readUntilQuiet(srv.Client)
	character := onlineCharacter(t, srv, objID)
	if !character.InWater() {
		t.Fatal("login in the water: character not in the water")
	}
	assertUserInfoMults(t, "login in the water", burst, swimMult(character))

	// Out of the water, above its surface.
	character.TeleportTo(0, 0, 500, 0)
	readUntilQuiet(srv.Client)
	assertUserInfoMults(t, "above the water", appear(t, srv.Client), landMult(character))

	_, burst = relogBurst(t, srv, srv.Client, objID)
	character = onlineCharacter(t, srv, objID)
	assertUserInfoMults(t, "relog above the water", burst, landMult(character))
}
