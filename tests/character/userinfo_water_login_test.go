package character

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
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

// waterMults returns the UserInfo movement multipliers of a running
// character on land and in the water: its run or swim speed over its base
// run speed.
func waterMults(t *testing.T, character *player.Character) (land, swim float64) {
	t.Helper()
	if !character.Running() {
		t.Fatal("character is walking; the multipliers below assume running")
	}
	if character.RunSpeed() == character.SwimSpeed() {
		t.Fatalf("run speed equals swim speed (%v): the water multiplier would be indistinguishable", character.RunSpeed())
	}
	base := float32(character.BaseRunSpeed())
	return float64(float32(character.RunSpeed()) / base), float64(float32(character.SwimSpeed()) / base)
}

func assertBurstMult(t *testing.T, when string, frames [][]byte, want float64) {
	t.Helper()
	assertMoveMult(t, when, userInfoSpeedsAmong(t, frames, when), want)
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
	srv.Client.Send(encodeRequestGameStart(0))
	srv.Client.Read() // SSQInfo
	srv.Client.Read() // CharSelected
	srv.Client.Send(encodeEnterWorld())
	burst := readUntilQuiet(srv.Client)
	character, objID := soleOnlineCharacter(t, srv)
	if !character.InWater() {
		t.Fatal("login in the water: character not in the water")
	}
	land, swim := waterMults(t, character)
	assertBurstMult(t, "login in the water", burst, swim)

	// Out of the water, above its surface.
	character.TeleportTo(0, 0, 500, 0)
	readUntilQuiet(srv.Client)
	assertBurstMult(t, "above the water", appear(t, srv.Client), land)

	_, burst = relogBurst(t, srv, srv.Client, objID)
	assertBurstMult(t, "relog above the water", burst, land)
}
