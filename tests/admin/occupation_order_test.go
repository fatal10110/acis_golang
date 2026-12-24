package admin

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/classmaster"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The suites below pin every frame of an occupation change, whoever asks for
// it: the class manager, a script or a GM's //set class. The changer is in a
// party and a clan with the GM, holds a shortcut to a skill the new class
// raises, and the server grants skills automatically.

const (
	orderPlayerID  = 0x7f100009
	orderClanID    = 620
	orderManagerID = 50000
	orderCircletID = 8181
	// orderSkill is known at level 1 before the change and raised to level 2
	// by the new class.
	orderSkill  = 3
	orderScript = "Q001_LettersOfLove"
	orderBefore = 1777
	orderAfter  = 1778
)

// orderNames names the frames an occupation change sends.
var orderNames = map[byte]string{
	serverpackets.OpcodeUserInfo:                   "UserInfo",
	serverpackets.OpcodeCharInfo:                   "CharInfo",
	serverpackets.OpcodeRelationChanged:            "RelationChanged",
	serverpackets.OpcodeStatusUpdate:               "StatusUpdate",
	serverpackets.OpcodeInventoryUpdate:            "InventoryUpdate",
	serverpackets.OpcodeSkillList:                  "SkillList",
	serverpackets.OpcodeMagicSkillUse:              "MagicSkillUse",
	serverpackets.OpcodeShortCutRegister:           "ShortCutRegister",
	serverpackets.OpcodeHennaInfo:                  "HennaInfo",
	serverpackets.OpcodeNpcHtmlMessage:             "NpcHtmlMessage",
	serverpackets.OpcodeActionFailed:               "ActionFailed",
	serverpackets.OpcodePartySmallWindowUpdate:     "PartySmallWindowUpdate",
	serverpackets.OpcodePledgeShowInfoUpdate:       "PledgeShowInfoUpdate",
	serverpackets.OpcodePledgeShowMemberListUpdate: "PledgeShowMemberListUpdate",
	serverpackets.OpcodePledgeShowMemberListDelete: "PledgeShowMemberListDelete",
	0x82: "PledgeShowMemberListDeleteAll",
}

// orderFrames names every frame, a system message with its id and one no
// occupation change sends by its opcode.
func orderFrames(frames [][]byte) []string {
	var out []string
	for _, f := range frames {
		name, ok := orderNames[f[0]]
		switch {
		case f[0] == serverpackets.OpcodeSystemMessage:
			name = fmt.Sprintf("SystemMessage %d", binary.LittleEndian.Uint32(f[1:]))
		case !ok:
			name = fmt.Sprintf("opcode %#x", f[0])
		}
		out = append(out, name)
	}
	return out
}

// occupationWorld is Player, about to change from class from to class to,
// beside the GM, its party and clan mate.
type occupationWorld struct {
	srv      *gameservertest.Server
	gm, user *testsupport.ScriptedClient
	to       int
}

// bootOccupationWorld boots Player at level as class from; an academy member
// when academy is set, else a full member of the clan.
func bootOccupationWorld(t *testing.T, from, to, level int, academy bool) *occupationWorld {
	t.Helper()
	class := func(id int, skillLevel int) *player.Template {
		tmpl := gameservertest.ClassTemplate()
		tmpl.ID = id
		tmpl.Skills = nil
		for l := 1; l <= skillLevel; l++ {
			tmpl.Skills = append(tmpl.Skills, player.SkillGrant{SkillID: orderSkill, Level: l, MinLevel: l, Cost: 10})
		}
		return tmpl
	}
	job, err := classmaster.ParseJobs("1;[];[];2;[];[]")
	if err != nil {
		t.Fatal(err)
	}
	db := sqltest.SharedDB(t)
	skills := skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), modelskill.NewTable([]modelskill.Definition{
		{ID: orderSkill, Level: 1, Activation: modelskill.ActivationPassive},
		{ID: orderSkill, Level: 2, Activation: modelskill.ActivationPassive},
	}), gamesql.NewCharacterSkillStore(db))
	circlet := &item.Template{
		ID: orderCircletID, Name: "Academy Circlet", Kind: item.KindArmor, Slot: item.SlotFace,
		Duration: -1, Weight: 10, Destroyable: true, DefaultAction: item.ActionEquip,
		Armor: &item.ArmorDetail{Type: item.ArmorNone},
	}
	items := append(slices.Clone(gameservertest.ItemTemplates().All()), circlet)
	pledge, joined := 0, 0
	if academy {
		pledge, joined = -1, 20
	}
	pages := map[string]string{}
	for _, page := range []string{"50000", "50000-1", "50000-2", "50000-3", "50000-4"} {
		pages["mods/classmaster/"+page+".htm"] = `<html><body><a action="bypass -h npc_%objectId%_change_class ` + strconv.Itoa(to) + `">x</a></body></html>`
	}
	srv, _ := bootAdmin(t, adminLevel,
		gameservertest.WithAutoLearnSkills(),
		gameservertest.WithReuseDelays(0, 0),
		gameservertest.WithSkills(skills),
		gameservertest.WithClassTemplates(class(from, 1), class(to, 2)),
		gameservertest.WithItemTemplates(item.NewTable(items)),
		gameservertest.WithClassMaster(classmaster.NewConfig(false, job)),
		gameservertest.WithHTMLPages(pages),
		gameservertest.WithScripts([]script.Listing{{Path: "quest." + orderScript}}, script.Catalog{
			"quest." + orderScript: func() script.Script { return script.Script{QuestID: 1} },
		}),
		gameservertest.WithSeed(func(chars *gamesql.CharacterStore, _ *gamesql.ItemStore) {
			ch, err := player.NewCharacter(orderPlayerID, class(from, 1), "player2", "Player", 0, 0, 0, player.SexMale)
			if err != nil {
				t.Fatalf("new player: %v", err)
			}
			ch.CharLevel = level
			if err := chars.Create(context.Background(), ch); err != nil {
				t.Fatalf("store player: %v", err)
			}
		}),
		gameservertest.WithClanSeed(func(db *sql.DB) {
			for _, q := range []string{
				`INSERT INTO clan_data (clan_id, clan_name, clan_level, reputation_score, leader_id) SELECT 620, 'Changers', 7, 20000, obj_Id FROM characters WHERE char_name = 'Admin'`,
				`INSERT INTO clan_subpledges (clan_id, sub_pledge_id, name, leader_id) VALUES (620, -1, 'Academy', 0)`,
				`UPDATE characters SET clanid = 620, power_grade = 0 WHERE char_name = 'Admin'`,
				fmt.Sprintf(`UPDATE characters SET clanid = 620, power_grade = 9, subpledge = %d, lvl_joined_academy = %d WHERE char_name = 'Player'`, pledge, joined),
				fmt.Sprintf(`INSERT INTO character_shortcuts (char_obj_id, slot, page, type, id, level, class_index) VALUES (%d, 3, 0, 'SKILL', %d, 1, 0)`, orderPlayerID, orderSkill),
			} {
				if _, err := db.ExecContext(context.Background(), q); err != nil {
					t.Fatalf("%s: %v", q, err)
				}
			}
		}),
	)
	w := &occupationWorld{srv: srv, gm: srv.Client, to: to}
	enterWorld(t, w.gm)
	w.user = srv.DialClient(t, "player2", 1)
	enterWorld(t, w.user)
	drain(t, w.gm)
	w.user.Send(clientwire.JoinParty("Admin", 0))
	settle(t, w.gm)
	w.gm.Send(encodeAnswerJoinParty(1))
	settle(t, w.gm)
	settle(t, w.user)
	c := onlineCharacter(t, srv, orderPlayerID)
	if got := c.SkillLevels()[orderSkill]; got != 1 || c.ClanID() != orderClanID || c.ClassID() != from {
		t.Fatalf("test setup: skill level %d clan %d class %d, want 1, %d and %d", got, c.ClanID(), c.ClassID(), orderClanID, from)
	}
	return w
}

// byManager changes the class at the class manager.
func (w *occupationWorld) byManager(t *testing.T) {
	t.Helper()
	x, y, z := w.srv.PlayerPosition(t, orderPlayerID)
	manager := w.srv.SpawnFolkNPCAt(t, gameservertest.FolkTemplate("ClassMaster", orderManagerID), location.Location{X: x + 30, Y: y, Z: z})
	settle(t, w.gm)
	for range 2 {
		exchange(t, w.user, clientwire.Action(manager.ObjectID(), int32(x), int32(y), int32(z), false))
	}
	settle(t, w.gm)
	w.user.Send(clientwire.Bypass(fmt.Sprintf("npc_%d_change_class %d", manager.ObjectID(), w.to)))
}

// byScript changes the class from a hook, a message sent on either side.
func (w *occupationWorld) byScript(t *testing.T) {
	t.Helper()
	if !w.srv.RunScript(t, orderPlayerID, orderScript, func(_ *script.Script, p *script.Player) {
		p.SystemMessage(orderBefore)
		p.SetClassID(int32(w.to))
		p.SystemMessage(orderAfter)
	}) {
		t.Fatal("script invocation panicked")
	}
}

// byGM changes the class with //set class, up to the end of its delay.
func (w *occupationWorld) byGM(t *testing.T) {
	t.Helper()
	selectPlayer(t, w.gm, w.user, orderPlayerID)
	exchange(t, w.gm, encodeBuildCmd("set class "+strconv.Itoa(w.to)))
	settle(t, w.user)
	settle(t, w.gm)
	advanceRespawn(t, w.srv)
}

// occupationOrder is one way of asking for the change and the frames each
// side gets.
type occupationOrder struct {
	name       string
	change     func(*occupationWorld, *testing.T)
	user, mate []string
}

func (o occupationOrder) run(t *testing.T, w *occupationWorld) {
	t.Helper()
	o.change(w, t)
	frames := settle(t, w.user)
	if got := orderFrames(frames); !slices.Equal(got, o.user) {
		t.Errorf("player frames:\n got %q\nwant %q", got, o.user)
	}
	if got := orderFrames(settle(t, w.gm)); !slices.Equal(got, o.mate) {
		t.Errorf("mate frames:\n got %q\nwant %q", got, o.mate)
	}
	for _, f := range frames {
		if f[0] != serverpackets.OpcodeShortCutRegister {
			continue
		}
		r := wire.NewReader(f[1:])
		if _, slot, id, level := r.ReadInt32(), r.ReadInt32(), r.ReadInt32(), r.ReadInt32(); slot != 3 || id != orderSkill || level != 2 {
			t.Errorf("ShortCutRegister = slot %d skill %d level %d, want skill %d level 2 at slot 3", slot, id, level, orderSkill)
		}
	}
	if c := onlineCharacter(t, w.srv, orderPlayerID); c.ClassID() != w.to {
		t.Errorf("class = %d, want %d", c.ClassID(), w.to)
	}
}

// The frames of the change itself, the same whoever asks for it: what the
// changer gets, and what its party and clan mate gets while it sees the changer.
var (
	changeFrames     = []string{"MagicSkillUse", "SystemMessage 1308", "PartySmallWindowUpdate", "PledgeShowMemberListUpdate", "ShortCutRegister", "SkillList"}
	changeMateFrames = []string{"MagicSkillUse", "PartySmallWindowUpdate", "PledgeShowMemberListUpdate"}

	graduationFrames = []string{
		"PledgeShowInfoUpdate", "SystemMessage 1748", "SystemMessage 1749", "SystemMessage 197",
		"SkillList", "UserInfo", "PledgeShowMemberListDeleteAll", "SystemMessage 30",
		"MagicSkillUse", "SystemMessage 1308", "PartySmallWindowUpdate", "ShortCutRegister", "SkillList",
	}
	graduationNotices    = []string{"PledgeShowInfoUpdate", "SystemMessage 1748", "PledgeShowMemberListDelete", "SystemMessage 223"}
	graduationMateFrames = slices.Concat(graduationNotices, []string{"CharInfo", "RelationChanged", "MagicSkillUse", "PartySmallWindowUpdate"})
)

// The frames around the change: the class manager's page, and the changer
// coming back on the grid at the end of //set class, which the change itself
// comes before.
var (
	managerFrames     = []string{"HennaInfo", "UserInfo", "NpcHtmlMessage", "ActionFailed"}
	managerMateFrames = []string{"CharInfo", "RelationChanged"}
	gmFrames          = []string{"RelationChanged", "CharInfo", "RelationChanged", "HennaInfo", "UserInfo", "UserInfo", "ActionFailed"}
	gmMateFrames      = []string{"CharInfo", "RelationChanged", "RelationChanged", "CharInfo", "RelationChanged", "CharInfo", "RelationChanged", "SystemMessage 1987"}
)

// TestOccupationChangeOrder: the visual, the transfer message, the party and
// clan rows, the raised skill's shortcut and the skill list, in this order for
// every way of changing occupation. The visual of a //set class shows to no
// one else: the changer is off the grid.
func TestOccupationChangeOrder(t *testing.T) {
	t.Parallel()
	for _, o := range []occupationOrder{
		{
			"class manager", (*occupationWorld).byManager,
			slices.Concat(changeFrames, managerFrames), slices.Concat(changeMateFrames, managerMateFrames),
		},
		{
			"script", (*occupationWorld).byScript,
			slices.Concat([]string{"SystemMessage 1777"}, changeFrames, []string{"SystemMessage 1778"}), changeMateFrames,
		},
		{
			"GM", (*occupationWorld).byGM,
			slices.Concat(changeFrames, gmFrames), slices.Concat(changeMateFrames[1:], gmMateFrames),
		},
	} {
		t.Run(o.name, func(t *testing.T) {
			t.Parallel()
			o.run(t, bootOccupationWorld(t, 0, 1, 20, false))
		})
	}
}

// TestGraduatingOccupationChangeOrder: an academy member taking its second
// occupation graduates first: it is out of its clan, the circlet in its bag,
// before the change shows, which refreshes no clan row.
func TestGraduatingOccupationChangeOrder(t *testing.T) {
	t.Parallel()
	for _, o := range []occupationOrder{
		{
			"class manager", (*occupationWorld).byManager,
			slices.Concat(graduationFrames, managerFrames), slices.Concat(graduationMateFrames, managerMateFrames),
		},
		{
			"script", (*occupationWorld).byScript,
			slices.Concat([]string{"SystemMessage 1777"}, graduationFrames, []string{"SystemMessage 1778"}), graduationMateFrames,
		},
		{
			"GM", (*occupationWorld).byGM,
			slices.Concat(graduationFrames, gmFrames), slices.Concat(graduationNotices, []string{"PartySmallWindowUpdate"}, gmMateFrames),
		},
	} {
		t.Run(o.name, func(t *testing.T) {
			t.Parallel()
			w := bootOccupationWorld(t, 1, 2, 40, true)
			o.run(t, w)
			if c := onlineCharacter(t, w.srv, orderPlayerID); c.ClanID() != 0 || c.Inventory().ItemCount(orderCircletID, -1, true) != 1 {
				t.Errorf("clan %d circlets %d, want no clan and one circlet", c.ClanID(), c.Inventory().ItemCount(orderCircletID, -1, true))
			}
		})
	}
}
