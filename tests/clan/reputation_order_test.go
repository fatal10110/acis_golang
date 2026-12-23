package clan

import (
	"context"
	"database/sql"
	"os"
	"slices"
	"testing"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// TestClanWarDeathReputationOrder pins where the victim of a war kill is
// shown its clan's loss among the frames of its own death: a score staying
// above 0 refreshes the clan header in place, ahead of the experience-loss
// UserInfo, while one falling to 0 turns the clan skills off behind it.
func TestClanWarDeathReputationOrder(t *testing.T) {
	t.Parallel()
	mutual := []string{warStmt(knightsClanID, rivalsClanID), warStmt(rivalsClanID, knightsClanID)}
	for _, tt := range []struct {
		name string
		rep  int
		want []byte // the victim's frames behind its Die
	}{
		{name: "loses reputation", rep: 100, want: []byte{serverpackets.OpcodePledgeShowInfoUpdate, serverpackets.OpcodeUserInfo}},
		{name: "falls to 0", rep: 1, want: []byte{
			serverpackets.OpcodeUserInfo, serverpackets.OpcodeSystemMessage,
			serverpackets.OpcodeSkillList, serverpackets.OpcodePledgeShowInfoUpdate,
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stmts := append([]string{
				`UPDATE clan_data SET reputation_score = ` + itoa(int32(tt.rep)) + ` WHERE clan_id = ` + itoa(knightsClanID),
				`UPDATE clan_data SET reputation_score = 100 WHERE clan_id = ` + itoa(rivalsClanID),
			}, mutual...)
			w := bootAllianceCast(t, nil, stmts, gameservertest.WithAllowDelevel(true))

			killPlayer(t, w, w.leaderID, w.memberID)
			frames := drainFrames(t, w.leader)
			die := slices.IndexFunc(frames, func(f []byte) bool { return f[0] == serverpackets.OpcodeDie })
			if die < 0 {
				t.Fatalf("victim's frames %x hold no Die", opcodes(frames))
			}
			if got := opcodes(frames[die+1:]); !slices.Equal(got, tt.want) {
				t.Fatalf("victim's frames behind its Die = %x, want %x", got, tt.want)
			}
		})
	}
}

// TestAdminPledgeReputationOnSelfOrder has a game master add reputation to
// its own clan: it is shown the new score before it is answered.
func TestAdminPledgeReputationOnSelfOrder(t *testing.T) {
	t.Parallel()
	admin, err := gamexml.LoadAdminData(datapack.Path(t, "data", "xml"))
	if err != nil {
		t.Fatalf("load admin data: %v", err)
	}
	menu, err := os.ReadFile(datapack.Path(t, "data", "html", "admin", "game_menu.htm"))
	if err != nil {
		t.Fatalf("read game menu: %v", err)
	}
	w := bootClanWorldCarrying(t, 40, 0, nil,
		gameservertest.WithClanSeed(func(db *sql.DB) {
			seedClanRows(t, clanSeed{level: 5, reputation: 100}, db)
			if _, err := db.ExecContext(context.Background(), "UPDATE characters SET accesslevel = 7 WHERE char_name = 'Founder'"); err != nil {
				t.Fatalf("set access level: %v", err)
			}
		}),
		gameservertest.WithAdmin(admin),
		gameservertest.WithHTMLPages(map[string]string{"admin/game_menu.htm": string(menu)}))

	w.leader.Send(encodeBuildCmd("pledge rep 500"))
	want := []byte{serverpackets.OpcodePledgeShowInfoUpdate, serverpackets.OpcodeSystemMessage, serverpackets.OpcodeNpcHtmlMessage}
	if got := opcodes(drainFrames(t, w.leader)); !slices.Equal(got, want) {
		t.Fatalf("//pledge rep 500 on itself = %x, want %x", got, want)
	}
}
