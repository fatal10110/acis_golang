package social

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/commons/wire"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/clientpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
)

// TestChatTellRefusalOrder pins which refusal a whisper meets when several
// apply (ChatTell.java:32-51): a chat-banned target refuses everyone, game
// master included, before its blocks are looked at, and blocking everything
// answers before the block list does.
func TestChatTellRefusalOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		banned bool
		gm     bool
	}{
		{name: "player to a blocking target"},
		{name: "player to a chat banned, blocking target", banned: true},
		{name: "game master to a chat banned, blocking target", banned: true, gm: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := bootPair(t, gmLevels(t))
			if tc.gm {
				p.setAccessLevel(t, p.aliceID, 7)
			}
			if tc.banned {
				if _, err := p.srv.DB.ExecContext(context.Background(), "UPDATE characters SET punish_level = 1, punish_timer = 600000 WHERE obj_Id = ?", p.bobbyID); err != nil {
					t.Fatalf("ban Bobby from chat: %v", err)
				}
			}
			startInWorld(t, p.alice)
			// A chat-banned login carries a reminder, so Bobby's burst is
			// drained, not matched.
			p.bobby.Send(clientwire.RequestGameStart(0))
			assertOpcode(t, p.bobby.Read(), serverpackets.OpcodeSSQInfo, "SSQInfo")
			assertOpcode(t, p.bobby.Read(), serverpackets.OpcodeCharSelected, "CharSelected")
			p.bobby.Send(wire.NewPacketWriter(clientpackets.OpcodeEnterWorld).Bytes())
			drainUntilQuiet(t, p.bobby)
			p.bobby.Send(encodeBlock(clientpackets.BlockAdd, "Alice"))
			p.bobby.Send(encodeBlock(clientpackets.BlockAll, ""))
			drainUntilQuiet(t, p.bobby)
			drainUntilQuiet(t, p.alice)

			p.alice.Send(encodeTell("psst", "Bobby"))
			if tc.banned {
				assertStaticSystemMessage(t, p.alice.Read(), serverpackets.SystemMessageTargetIsChatBanned)
			} else {
				assertSystemMessageText(t, p.alice.Read(), serverpackets.SystemMessageS1BlockedEverything, "Bobby")
			}
			assertNoSay(t, p.bobby, "refused whisper")
		})
	}
}
