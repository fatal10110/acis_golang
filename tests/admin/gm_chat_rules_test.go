package admin

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// TestPunishedChatByAccessLevel pins who may chat while punished
// (Say2.java:89-93): a jailed player's line is refused, a jailed game
// master's is said, and a chat ban refuses a game master like anyone else.
func TestPunishedChatByAccessLevel(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		level   int
		punish  int
		refused bool
	}{
		{"jailed player", userLevel, punishJail, true},
		{"jailed game master", adminLevel, punishJail, false},
		{"chat banned game master", adminLevel, punishChat, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := bootPunish(t)
			ch := srv.SeedCharacterFor(t, "player2", "Player", 1, 0)
			if _, err := srv.DB.ExecContext(context.Background(), "UPDATE characters SET accesslevel = ? WHERE obj_Id = ?", tc.level, ch.ID); err != nil {
				t.Fatalf("set access level: %v", err)
			}
			setPunishment(t, srv, ch.ID, tc.punish, 90_000)
			user := srv.DialClient(t, "player2", 1)

			frames := burst(t, user)
			if tc.punish == punishJail {
				if index(frames, serverpackets.OpcodeTeleportToLocation) < 0 {
					t.Fatalf("burst = %x, want the jail teleport", testsupport.FrameOpcodes(frames))
				}
				appear(t, user)
			}
			drain(t, user)

			frames = exchange(t, user, encodeSay("hello"))
			if tc.refused {
				assertRefused(t, frames, chattingProhibited)
				return
			}
			if says := only(frames, serverpackets.OpcodeCreatureSay); len(says) != 1 {
				t.Fatalf("frames = %x, want the line said", testsupport.FrameOpcodes(frames))
			}
		})
	}
}
