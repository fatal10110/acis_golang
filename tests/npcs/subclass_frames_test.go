package npcs

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cubic"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// The class change frame scenarios' sword, its attached passive skill, the
// soulshot set to fire by itself and the player watching the change.
const (
	frameSwordID    int32 = 9101
	frameSwordSkill       = 9102
	autoShotID      int32 = 1463
	frameWatcherID  int32 = 0x10000777
)

// frameNames names the packets a class change sends.
var frameNames = map[byte]string{
	serverpackets.OpcodeActionFailed:         "ActionFailed",
	serverpackets.OpcodeUserInfo:             "UserInfo",
	serverpackets.OpcodeCharInfo:             "CharInfo",
	serverpackets.OpcodeSkillList:            "SkillList",
	serverpackets.OpcodeEtcStatusUpdate:      "EtcStatusUpdate",
	serverpackets.OpcodeHennaInfo:            "HennaInfo",
	serverpackets.OpcodeShortCutInit:         "ShortCutInit",
	serverpackets.OpcodeSocialAction:         "SocialAction",
	serverpackets.OpcodeSkillCoolTime:        "SkillCoolTime",
	serverpackets.OpcodeSystemMessage:        "SystemMessage",
	serverpackets.OpcodeNpcHtmlMessage:       "NpcHtmlMessage",
	serverpackets.OpcodeStatusUpdate:         "StatusUpdate",
	serverpackets.OpcodeAbnormalStatusUpdate: "AbnormalStatusUpdate",
	serverpackets.OpcodeQuestList:            "QuestList",
	serverpackets.OpcodeInventoryUpdate:      "InventoryUpdate",
	serverpackets.OpcodeDeleteObject:         "DeleteObject",
	serverpackets.OpcodePetDelete:            "PetDelete",
	serverpackets.OpcodePetStatusShow:        "PetStatusShow",
	serverpackets.OpcodeRelationChanged:      "RelationChanged",
	serverpackets.OpcodeStopMove:             "StopMove",
}

// frameLog is every one of frames in order, with what tells how far the
// change had come when it was built: a UserInfo's class and level, a
// SkillList's skills, a SystemMessage's id and an extended packet's sub-opcode.
func frameLog(t *testing.T, frames [][]byte) []string {
	t.Helper()
	log := make([]string, 0, len(frames))
	for _, f := range frames {
		name, ok := frameNames[f[0]]
		switch {
		case f[0] == serverpackets.OpcodeExtended:
			name = fmt.Sprintf("Ex%#x", binary.LittleEndian.Uint16(f[1:]))
		case !ok:
			name = fmt.Sprintf("%#x", f[0])
		}
		switch f[0] {
		case serverpackets.OpcodeUserInfo:
			info := decodeUserInfoHead(t, f)
			name += fmt.Sprintf(" class %d level %d", info.visibleClass, info.level)
		case serverpackets.OpcodeSkillList:
			name += fmt.Sprint(" ", skillListIDs(t, f))
		case serverpackets.OpcodeSystemMessage:
			name += fmt.Sprint(" ", systemMessageID(f))
		}
		log = append(log, name)
	}
	return log
}

func requireFrames(t *testing.T, what string, frames [][]byte, want []string) {
	t.Helper()
	if got := frameLog(t, frames); !slices.Equal(got, want) {
		t.Errorf("%s sent\n\t%s\nwant\n\t%s", what, strings.Join(got, "\n\t"), strings.Join(want, "\n\t"))
	}
}

// TestSubclassFrameSequence pins every frame a plain character is sent by a
// subclass add, a change to the base class and back, and a replace.
func TestSubclassFrameSequence(t *testing.T) {
	w := bootSubclassWorld(t)

	requireFrames(t, "add", w.addSpellhowler(t), []string{
		"ActionFailed",
		"UserInfo class 2 level 40",
		"SkillList [294]",
		"EtcStatusUpdate",
		"StatusUpdate",
		"StatusUpdate",
		"HennaInfo",
		"UserInfo class 2 level 40",
		"ShortCutInit",
		"SocialAction",
		"SkillCoolTime",
		"SystemMessage 1269",
		"NpcHtmlMessage",
		"ActionFailed",
	})
	requireFrames(t, "change to the base class", w.changeTo(t, 0), []string{
		"UserInfo class 2 level 40",
		"ActionFailed",
		"UserInfo class 2 level 75",
		"SkillList [900001]",
		"EtcStatusUpdate",
		"StatusUpdate",
		"StatusUpdate",
		"StatusUpdate",
		"HennaInfo",
		"UserInfo class 2 level 75",
		"ShortCutInit",
		"SocialAction",
		"SkillCoolTime",
		"SystemMessage 1270",
		"ActionFailed",
	})
	requireFrames(t, "change to the subclass", w.changeTo(t, 1), []string{
		"UserInfo class 2 level 75",
		"ActionFailed",
		"UserInfo class 2 level 40",
		"SkillList [294]",
		"EtcStatusUpdate",
		"StatusUpdate",
		"StatusUpdate",
		"HennaInfo",
		"UserInfo class 2 level 40",
		"ShortCutInit",
		"SocialAction",
		"SkillCoolTime",
		"SystemMessage 1270",
		"ActionFailed",
	})
	w.openMenu(t)
	w.command(t, "Subclass 3")
	w.command(t, "Subclass 6 1")
	requireFrames(t, "replace", w.command(t, "Subclass 7 1 "+strconv.Itoa(phantomSummoner)), []string{
		"ActionFailed",
		"UserInfo class 2 level 40",
		"SkillList [294]",
		"EtcStatusUpdate",
		"HennaInfo",
		"UserInfo class 2 level 40",
		"ShortCutInit",
		"SocialAction",
		"SkillCoolTime",
		"SystemMessage 1269",
		"NpcHtmlMessage",
		"ActionFailed",
	})
}

// frameSubclassOptions make the Gladiator a noble hero leading a clan of
// siege level with a clan skill, on Repent Your Sins, and load every skill
// that brings with the servitor summon, a buff and a sword's passive.
func frameSubclassOptions(t *testing.T) []gameservertest.Option {
	t.Helper()
	defs := []modelskill.Definition{
		{ID: laterSkill, Level: 3},
		{ID: learnedSkill, Level: 1},
		{ID: sealOfRuler, Level: 1},
		{ID: buildHQ, Level: 1},
		modelskill.Definition{ID: clanVitality, Level: 1}.WithExtra(modelskill.Extra{MinPledgeClass: 2}),
		{ID: frameSwordSkill, Level: 1, Activation: modelskill.ActivationPassive},
		{
			ID: replayBuffID, Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetSelf, SkillType: "BUFF",
			Effects: []modelskill.EffectTemplate{{Name: "Buff", Count: 1, Time: 600, Icon: true, StackType: "SpeedUp", StackOrder: 1}},
		},
		modelskill.Definition{
			ID: siegeServitorSkillID, Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetSelf,
			SkillType: "SUMMON", StaticHitTime: true, StaticReuse: true,
		}.WithExtra(modelskill.Extra{NpcID: siegeServitorNPCID, SummonTotalLifeTime: 1_200_000}),
	}
	for _, ref := range append(modelskill.NobleSkills(), modelskill.HeroSkills()...) {
		defs = append(defs, modelskill.Definition{ID: ref.ID, Level: ref.Level})
	}
	db := sqltest.SharedDB(t)

	quests := subclassQuestOptions()
	templates := gameservertest.ItemTemplates().All()
	for _, id := range []int32{repentSkull, repentManacles} {
		templates = append(templates, &item.Template{
			ID: id, Name: "Quest Item " + strconv.Itoa(int(id)), Kind: item.KindEtcItem, Duration: -1,
			Stackable: true, Destroyable: true, EtcItem: &item.EtcItemDetail{},
		})
	}
	templates = append(templates, &item.Template{
		ID: frameSwordID, Name: "Frame Sword", Kind: item.KindWeapon, Slot: item.SlotRHand, Duration: -1, Destroyable: true,
		DefaultAction: item.ActionEquip, Weapon: &item.WeaponDetail{Type: item.WeaponSword, SoulshotCount: 1},
		AttachedSkills: []item.SkillRef{{ID: frameSwordSkill, Level: 1}},
	})
	return append(quests,
		gameservertest.WithItemTemplates(item.NewTable(templates)),
		gameservertest.WithSkills(skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), modelskill.NewTable(defs), gamesql.NewCharacterSkillStore(db))),
		gameservertest.WithNPCs(npc.NewTable([]*npc.Template{{
			ID: siegeServitorNPCID, TemplateID: siegeServitorNPCID, Type: "Servitor", Name: "Kat the Cat", Level: 20,
			HPMax: 500, MPMax: 100, AtkSpd: 300, RunSpeed: 120, WalkSpeed: 60, BaseAttackRange: 40,
			CollisionRadius: 8, CollisionHeight: 20, CorpseTime: 7,
		}})),
		gameservertest.WithSeed(func(chars *gamesql.CharacterStore, _ *gamesql.ItemStore) {
			ch, err := player.NewCharacter(frameWatcherID, gameservertest.ClassTemplate(), "player2", "Watcher", playerLevel, 0, 0, player.SexMale)
			if err != nil {
				t.Fatalf("seed Watcher: %v", err)
			}
			if err := chars.Create(context.Background(), ch); err != nil {
				t.Fatalf("seed Watcher: %v", err)
			}
		}),
		gameservertest.WithOlympiadSeed(seedStatements(t,
			`UPDATE characters SET nobless = 1 WHERE char_name = 'Talker'`,
			`INSERT INTO heroes (char_id, class_id, count, played, active) SELECT obj_Id, 88, 1, 1, 1 FROM characters WHERE char_name = 'Talker'`)),
		gameservertest.WithClanSeed(func(db *sql.DB) {
			seedStatements(t,
				fmt.Sprintf(`UPDATE characters SET clanid = %d, power_grade = 0 WHERE char_name = 'Talker'`, subclassClan),
				fmt.Sprintf(`INSERT INTO clan_data (clan_id, clan_name, clan_level, reputation_score, leader_id)
					SELECT %d, 'Masters', 5, 1000, obj_Id FROM characters WHERE char_name = 'Talker'`, subclassClan),
				fmt.Sprintf(`INSERT INTO clan_skills (clan_id, skill_id, skill_level) VALUES (%d, %d, 1)`, subclassClan, clanVitality),
			)(db)
		}),
	)
}

// TestSubclassFrameSequenceWithEverythingHeld pins every frame of an add, a
// change and a replace by a character holding all a class change takes away
// or gives back: a servitor, a cubic, an automatic soulshot, a worn sword's
// skill, a buff, the noble, hero, clan and siege skills, and Repent Your
// Sins. It pins what a player beside it is sent too.
func TestSubclassFrameSequenceWithEverythingHeld(t *testing.T) {
	var sword int32
	w := bootSubclassWorldWith(t, func(srv *gameservertest.Server, objID int32) {
		if err := srv.KnownSkills.SetKnownSkill(context.Background(), objID, 0, siegeServitorSkillID, 1); err != nil {
			t.Fatalf("seed known skill: %v", err)
		}
		exec(t, srv, `INSERT INTO character_skills_save (char_obj_id, skill_id, skill_level, effect_count, effect_cur_time, reuse_delay, systime, restore_type, class_index, buff_index) VALUES (?,?,?,?,?,?,?,?,?,?)`,
			objID, replayBuffID, 1, 1, 0, 0, 0, 0, 0, 1)
		seedQuests(t, srv, objID, questRow{repentYourSins, "<state>", "STARTED"}, questRow{repentYourSins, "<cond>", "2"})
		srv.GiveItem(t, objID, repentSkull, 3)
		srv.GiveItem(t, objID, autoShotID, 10)
		sword = srv.GiveItem(t, objID, frameSwordID, 1)
	}, frameSubclassOptions(t)...)
	watcher := w.srv.DialClient(t, "player2", 1)
	startInWorld(t, w.srv, watcher)
	w.c.Send(clientwire.UseItem(sword, false))
	drainFrames(t, w.c)

	// hold gives back what the last change took.
	hold := func() {
		t.Helper()
		w.onPlayerQueue(t, func(pc *player.Character) {
			pc.SetAutoSoulShot(autoShotID, true)
			pc.AddOrRefreshCubic(cubic.Grant{ID: cubic.Storm, Level: 1, Interval: time.Hour, Lifetime: time.Hour}, false)
		})
		drainFrames(t, w.c)
		drainFrames(t, watcher)
	}
	step := func(name, command string, want, seen []string) {
		t.Helper()
		requireFrames(t, name, w.command(t, command), want)
		requireFrames(t, name+", beside it,", drainFrames(t, watcher), seen)
	}

	w.command(t, "Subclass 1")
	summonServitor(t, w.srv, w.c, w.player)
	hold()
	step("add", "Subclass 4 "+strconv.Itoa(spellhowler), []string{
		"ActionFailed",
		"StopMove",
		"0xb1",
		"PetDelete",
		"DeleteObject",
		"SystemMessage 749",
		"AbnormalStatusUpdate",
		"UserInfo class 2 level 40",
		"UserInfo class 2 level 40",
		"SkillList [294]",
		"SkillList [294 325 326 327 1323 1324 1325 1326 1327]",
		"UserInfo class 2 level 40",
		"SkillList [294 325 326 327 1323 1324 1325 1326 1327]",
		"SkillList [246 247 294 325 326 327 370 1323 1324 1325 1326 1327 9102]",
		"AbnormalStatusUpdate",
		"EtcStatusUpdate",
		"QuestList",
		"SystemMessage 301",
		"StatusUpdate",
		"StatusUpdate",
		"HennaInfo",
		"UserInfo class 2 level 40",
		"Ex0x12",
		"SystemMessage 1434",
		"ShortCutInit",
		"SocialAction",
		"SkillCoolTime",
		"SystemMessage 1269",
		"NpcHtmlMessage",
		"ActionFailed",
	}, []string{
		"StopMove",
		"DeleteObject",
		"CharInfo",
		"RelationChanged",
		"CharInfo",
		"RelationChanged",
		"CharInfo",
		"RelationChanged",
		"SocialAction",
	})

	w.openMenu(t)
	w.command(t, "Subclass 2")
	hold()
	step("change", "Subclass 5 0", []string{
		"UserInfo class 2 level 40",
		"ActionFailed",
		"UserInfo class 2 level 75",
		"UserInfo class 2 level 75",
		"SkillList [1111 900001]",
		"SkillList [325 326 327 1111 1323 1324 1325 1326 1327 900001]",
		"UserInfo class 2 level 75",
		"SkillList [325 326 327 395 396 1111 1323 1324 1325 1326 1327 1374 1375 1376 900001]",
		"SkillList [246 247 325 326 327 370 395 396 1111 1323 1324 1325 1326 1327 1374 1375 1376 9102 900001]",
		"SystemMessage 110",
		"AbnormalStatusUpdate",
		"AbnormalStatusUpdate",
		"EtcStatusUpdate",
		"StatusUpdate",
		"StatusUpdate",
		"StatusUpdate",
		"HennaInfo",
		"UserInfo class 2 level 75",
		"Ex0x12",
		"SystemMessage 1434",
		"ShortCutInit",
		"SocialAction",
		"SkillCoolTime",
		"SystemMessage 1270",
		"ActionFailed",
	}, []string{
		"CharInfo",
		"RelationChanged",
		"CharInfo",
		"RelationChanged",
		"CharInfo",
		"RelationChanged",
		"CharInfo",
		"RelationChanged",
		"SocialAction",
	})

	w.openMenu(t)
	w.command(t, "Subclass 3")
	w.command(t, "Subclass 6 1")
	hold()
	step("replace", "Subclass 7 1 "+strconv.Itoa(phantomSummoner), []string{
		"ActionFailed",
		"SystemMessage 749",
		"AbnormalStatusUpdate",
		"UserInfo class 2 level 40",
		"UserInfo class 2 level 40",
		"SkillList [294]",
		"SkillList [294 325 326 327 1323 1324 1325 1326 1327]",
		"UserInfo class 2 level 40",
		"SkillList [294 325 326 327 1323 1324 1325 1326 1327]",
		"SkillList [246 247 294 325 326 327 370 1323 1324 1325 1326 1327 9102]",
		"AbnormalStatusUpdate",
		"EtcStatusUpdate",
		"StatusUpdate",
		"StatusUpdate",
		"HennaInfo",
		"UserInfo class 2 level 40",
		"Ex0x12",
		"SystemMessage 1434",
		"ShortCutInit",
		"SocialAction",
		"SkillCoolTime",
		"SystemMessage 1269",
		"NpcHtmlMessage",
		"ActionFailed",
	}, []string{
		"CharInfo",
		"RelationChanged",
		"CharInfo",
		"RelationChanged",
		"CharInfo",
		"RelationChanged",
		"SocialAction",
	})
}
