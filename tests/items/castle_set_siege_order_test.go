package items

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestAdminCastleSetDuringSiegeOrder has a game master who leads a clan
// attacking ownerless Gludio Castle give it to its own clan with //castle
// set while the siege runs: the clan header and the victory music come
// first, then the siege turning to its new owner, the attackers' alliance
// ending and the new siege state, then the castle page: AdminSiege shows it
// once Castle.setOwner, the mid-victory included, has returned.
func TestAdminCastleSetDuringSiegeOrder(t *testing.T) {
	t.Parallel()
	w := bootCastleWorld(t, 0, func(db *sql.DB) {
		for _, q := range []string{
			"UPDATE characters SET accesslevel = 7 WHERE char_name = 'Newbie'",
			"INSERT INTO siege_clans (castle_id, clan_id, type) SELECT 1, clan_id, 'ATTACKER' FROM clan_data WHERE clan_name = 'Lords'",
		} {
			if _, err := db.ExecContext(context.Background(), q); err != nil {
				t.Fatalf("seed: %v", err)
			}
		}
	}, gameservertest.WithSieges(siege.DefaultConfig()))
	enterAsClanMember(w.leader)
	drainUntilQuiet(t, w.leader)
	w.leader.Send(clientwire.Action(w.leaderID, 0, 0, 0, false))
	drainUntilQuiet(t, w.leader)
	gludio, ok := w.srv.Sieges.Get(1)
	if !ok {
		t.Fatal("no Gludio siege")
	}
	gludio.Start()
	drainUntilQuiet(t, w.leader)
	if !gludio.InProgress() {
		t.Fatal("siege not under way")
	}

	cmd := wire.NewPacketWriter(clientpackets.OpcodeSendBypassBuildCmd)
	cmd.WriteString("castle set gludio_castle")
	w.leader.Send(cmd.Bytes())
	got := opcodesOf(collectFrames(w.leader))
	want := []byte{
		serverpackets.OpcodePledgeShowInfoUpdate, serverpackets.OpcodePlaySound,
		serverpackets.OpcodeSystemMessage, serverpackets.OpcodeUserInfo, serverpackets.OpcodeNpcHtmlMessage,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the game master got %x, want %x", got, want)
	}
	if gludio.Side(castleClanID) != siege.SideOwner {
		t.Fatalf("side = %s, want OWNER", gludio.Side(castleClanID))
	}
}
