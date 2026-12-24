package admin

import (
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// assertOrder requires the frames of frames with an opcode in want to be
// exactly want, in order.
func assertOrder(t *testing.T, what string, frames [][]byte, want ...byte) {
	t.Helper()
	if got := testsupport.FrameOpcodes(only(frames, want...)); !slices.Equal(got, want) {
		t.Fatalf("%s frames = %x (of %x), want %x in order", what, got, testsupport.FrameOpcodes(frames), want)
	}
}

// assertStoredNow requires objID's punishment row to be level and timer as
// it is now, without waiting for the persistence lanes.
func assertStoredNow(t *testing.T, srv *gameservertest.Server, objID int32, level int, timer int64) {
	t.Helper()
	var gotLevel int
	var gotTimer int64
	if err := srv.DB.QueryRow("SELECT punish_level, punish_timer FROM characters WHERE obj_Id = ?", objID).Scan(&gotLevel, &gotTimer); err != nil {
		t.Fatalf("read punishment: %v", err)
	}
	if gotLevel != level || gotTimer != timer {
		t.Fatalf("stored punishment now = %d/%d, want %d/%d", gotLevel, gotTimer, level, timer)
	}
}

// TestPunishmentFramesDoNotWaitForStore pins the order of a punishment's
// steps on an online player (Punishment.setType): the player is told and
// moved first, a jail showing its notice, its page, then the teleport and a
// release its page, then the teleport, and the row is written behind them on
// the player's lane, one write per command, in command order.
func TestPunishmentFramesDoNotWaitForStore(t *testing.T) {
	t.Parallel()
	srv := bootPunish(t)
	gm := srv.Client
	enterWorld(t, gm)
	user, userID := addPlayer(t, srv, "player2", "Player", userLevel)
	drain(t, gm)
	srv.FlushPersistence(t)

	release := srv.HoldPersistenceLane(t, userID)
	assertTexts(t, exchange(t, gm, encodeBuildCmd("ban chat Player 5")), "Player is chat banned for 5 minutes.")
	assertChatBanStart(t, settle(t, user), "Chatting has been suspended for 5 minute(s).")
	assertTexts(t, exchange(t, gm, encodeBuildCmd("unban chat Player")), "Player's chat ban has been lifted.")
	assertChatBanEnd(t, settle(t, user))

	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("jail Player 30"))), "Player is jailed for 30 minutes.")
	frames := settle(t, user)
	assertOrder(t, "jail", frames, serverpackets.OpcodeSystemMessage, serverpackets.OpcodeNpcHtmlMessage, serverpackets.OpcodeTeleportToLocation)
	if at := teleportOf(t, frames, userID); at != jailAt {
		t.Fatalf("jail teleport = %v, want %v", at, jailAt)
	}
	appear(t, user)

	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("unjail Player"))), "Player has been unjailed.")
	frames = settle(t, user)
	assertOrder(t, "release", frames, serverpackets.OpcodeNpcHtmlMessage, serverpackets.OpcodeTeleportToLocation)
	if at := teleportOf(t, frames, userID); !near(at, floranAt, 20) {
		t.Fatalf("release teleport = %v, want within 20 of %v", at, floranAt)
	}
	appear(t, user)

	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("jail Player"))), "Player is jailed.")
	// Without end, the jail has no notice.
	frames = settle(t, user)
	assertOrder(t, "endless jail", frames, serverpackets.OpcodeNpcHtmlMessage, serverpackets.OpcodeTeleportToLocation)
	if got := messages(frames); len(got) != 0 {
		t.Fatalf("endless jail system messages = %x, want none", got)
	}
	assertStoredNow(t, srv, userID, punishNone, 0)

	release()
	if level, timer := storedPunishment(t, srv, userID); level != punishJail || timer != 0 {
		t.Fatalf("stored punishment = %d/%d, want the last command's, jail/0", level, timer)
	}
}

// TestPunishmentRunsOutOnline pins a punishment running out on a player in
// the world (Punishment's task, setType(NONE, 0)): the player gets what a
// lift by a game master gets, at the end of the term and not before, and the
// row is cleared.
func TestPunishmentRunsOutOnline(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, line string
		level      int
		end        func(t *testing.T, frames [][]byte, userID int32)
	}{
		{"chat ban", "ban chat Player 1", punishChat, func(t *testing.T, frames [][]byte, _ int32) {
			assertChatBanEnd(t, only(frames, serverpackets.OpcodeEtcStatusUpdate, serverpackets.OpcodeSystemMessage, serverpackets.OpcodePlaySound))
		}},
		{"jail", "jail Player 1", punishJail, func(t *testing.T, frames [][]byte, userID int32) {
			assertOrder(t, "release", frames, serverpackets.OpcodeNpcHtmlMessage, serverpackets.OpcodeTeleportToLocation)
			if at := teleportOf(t, frames, userID); !near(at, floranAt, 20) {
				t.Fatalf("release teleport = %v, want within 20 of %v", at, floranAt)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := bootPunish(t)
			gm := srv.Client
			enterWorld(t, gm)
			user, userID := addPlayer(t, srv, "player2", "Player", userLevel)
			drain(t, gm)
			exchange(t, gm, encodeBuildCmd(tc.line))
			appear(t, user)

			srv.Advance(t, 50*time.Second)
			settle(t, user)
			if level, timer := storedPunishment(t, srv, userID); level != tc.level || timer != 60_000 {
				t.Fatalf("stored punishment before the end = %d/%d, want %d/60000", level, timer, tc.level)
			}
			srv.Advance(t, 10*time.Second)
			tc.end(t, settle(t, user), userID)
			if level, timer := storedPunishment(t, srv, userID); level != punishNone || timer != 0 {
				t.Fatalf("stored punishment after the end = %d/%d, want none/0", level, timer)
			}
		})
	}
}

// TestPunishmentTermStandsStillOffline pins that a stored term does not run
// while its character is out of the world (Punishment.handle re-arms the
// stored timer): however long it stays away, the row keeps the term and the
// login reminds of all of it, a jailed player before it is taken back to the
// jail.
func TestPunishmentTermStandsStillOffline(t *testing.T) {
	t.Parallel()
	srv := bootPunish(t)
	gm := srv.Client
	enterWorld(t, gm)
	ch := srv.SeedCharacterFor(t, "player2", "Player", 1, 0)
	assertTexts(t, exchange(t, gm, encodeBuildCmd("ban chat Player 3")), "Player is chat banned for 3 minutes.")
	srv.Advance(t, 5*time.Minute)
	if level, timer := storedPunishment(t, srv, ch.ID); level != punishChat || timer != 180_000 {
		t.Fatalf("stored punishment after 5 minutes away = %d/%d, want chat/180000", level, timer)
	}

	// The same for a jail term, stored out of the jail so the login moves it.
	setPunishment(t, srv, ch.ID, punishJail, 180_000)
	srv.Advance(t, 5*time.Minute)
	assertStoredNow(t, srv, ch.ID, punishJail, 180_000)
	user := srv.DialClient(t, "player2", 1)
	frames := burst(t, user)
	reminder, teleport := textAt(frames, "You are still jailed for 3 minutes."), index(frames, serverpackets.OpcodeTeleportToLocation)
	if reminder < 0 || teleport < reminder {
		t.Fatalf("burst = %x, reminder at %d, teleport at %d, want the reminder, then the teleport", testsupport.FrameOpcodes(frames), reminder, teleport)
	}
}
