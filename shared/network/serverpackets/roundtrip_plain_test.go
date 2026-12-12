package serverpackets

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/network/wireconst"
)

func init() {
	// A raid record with no record is the record with no rows followed by
	// padding, so cut before the padding it is that record.
	openEnded["ExGetBossRecord"] = true

	roundTrips = append(roundTrips,
		trip("AskJoinAlly", AskJoinAlly{RequesterID: 5, AllyName: "Allies"}, EncodeAskJoinAlly, DecodeAskJoinAlly),
		trip("AllianceInfo", AllianceInfo{Name: "Allies", Total: 90, Online: 12, LeaderClan: "Wolves", LeaderName: "Fighter", Clans: []AllianceClan{{Name: "Wolves", Level: 5, LeaderName: "Fighter", Total: 40, Online: 7}, {}}}, EncodeAllianceInfo, DecodeAllianceInfo),
		trip("AllianceInfo", AllianceInfo{}, EncodeAllianceInfo, DecodeAllianceInfo),
		trip("CameraMode", CameraMode{Mode: wireconst.CameraModeFirstPerson}, EncodeCameraMode, DecodeCameraMode),
		trip("CharDeleteFail", CharDeleteFail{Reason: wireconst.CharDeleteFailReasonClanLeaderMayNotDelete}, EncodeCharDeleteFail, DecodeCharDeleteFail),
		bare("CharDeleteOk", EncodeCharDeleteOk, DecodeCharDeleteOk),
		trip("ClanHallDecoration", ClanHallDecoration{HallID: 22, RestoreHP: 1, RestoreMP: 2, RestoreExp: 3, Teleport: 4, Curtains: 5, SupportMagic: 6, Fixtures: 7, CreateItem: 255}, EncodeClanHallDecoration, DecodeClanHallDecoration),
		trip("ExCursedWeaponList", ExCursedWeaponList{ItemIDs: []int32{8190, 8689}}, EncodeExCursedWeaponList, DecodeExCursedWeaponList),
		trip("ExCursedWeaponList", ExCursedWeaponList{}, EncodeExCursedWeaponList, DecodeExCursedWeaponList),
		trip("ExCursedWeaponLocation", ExCursedWeaponLocation{Weapons: []CursedWeaponLocation{{ItemID: 8190, Active: true, Location: here}, {ItemID: 8689, Location: there}}}, EncodeExCursedWeaponLocation, DecodeExCursedWeaponLocation),
		trip("ExCursedWeaponLocation", ExCursedWeaponLocation{}, EncodeExCursedWeaponLocation, DecodeExCursedWeaponLocation),
		trip("Earthquake", Earthquake{At: here, Intensity: 14, Duration: 3, NPC: true}, EncodeEarthquake, DecodeEarthquake),
		trip("EventTrigger", EventTrigger{EventID: 21170100, Active: true}, EncodeEventTrigger, DecodeEventTrigger),
		trip("ExGetBossRecord", ExGetBossRecord{Rank: 2, Total: 700, HasRecord: true, Entries: []BossRecordEntry{{BossID: 25001, Points: 300}, {BossID: 25004, Points: 400}}}, EncodeExGetBossRecord, DecodeExGetBossRecord),
		trip("ExGetBossRecord", ExGetBossRecord{Rank: 2, Total: 700, HasRecord: true}, EncodeExGetBossRecord, DecodeExGetBossRecord),
		trip("ExGetBossRecord", ExGetBossRecord{}, EncodeExGetBossRecord, DecodeExGetBossRecord),
		trip("ExHeroList", ExHeroList{Heroes: []HeroListEntry{{Name: "Fighter", ClassID: 88, ClanName: "Wolves", ClanCrest: 4, AllyName: "Allies", AllyCrest: 9, Count: 2}, {}}}, EncodeExHeroList, DecodeExHeroList),
		bare("ExMailArrived", EncodeExMailArrived, DecodeExMailArrived),
		bare("ExShowQuestInfo", EncodeExShowQuestInfo, DecodeExShowQuestInfo),
		trip("ExRegenMax", ExRegenMax{Count: 15, Period: 1, HPRegen: 12.5}, EncodeExRegenMax, DecodeExRegenMax),
		trip("ExSendManorList", ExSendManorList{Names: []string{"gludio", "dion", ""}}, EncodeExSendManorList, DecodeExSendManorList),
		trip("ExSetCompassZoneCode", ExSetCompassZoneCode{Code: wireconst.CompassPeaceZone}, EncodeExSetCompassZoneCode, DecodeExSetCompassZoneCode),
		trip("ExColosseumFenceInfo", ExColosseumFenceInfo{ObjectID: 5, Type: 2, X: 1, Y: -2, Z: 3, SizeX: 100, SizeY: 200}, EncodeExColosseumFenceInfo, DecodeExColosseumFenceInfo),
		trip("RestartResponse", RestartResponse{OK: true}, EncodeRestartResponse, DecodeRestartResponse),
		trip("StartRotation", StartRotation{ObjectID: 5, Degree: 32768, Side: 1, Speed: 800}, EncodeStartRotation, DecodeStartRotation),
		trip("StopRotation", StopRotation{ObjectID: 5, Degree: 61441, Speed: 800}, EncodeStopRotation, DecodeStopRotation),
		trip("NewCharacterSuccess", NewCharacterSuccess{Classes: []CreationClass{{Race: 0, ClassID: 0, STR: 40, DEX: 30, CON: 43, INT: 21, WIT: 11, MEN: 25}, {Race: 4, ClassID: 53}}}, EncodeNewCharacterSuccess, DecodeNewCharacterSuccess),
		trip("NpcSay", NpcSay{ObjectID: 5, SayType: wireconst.SayTypeShout, TemplateID: 1030048, Text: "Hello"}, EncodeNpcSay, DecodeNpcSay),
		trip("PetStatusUpdate", PetStatusUpdate{SummonType: 2, ObjectID: 5, At: here, Title: "Owner", CurFed: 1, MaxFed: 2, CurHP: 3, MaxHP: 4, CurMP: 5, MaxMP: 6, Level: 20, Exp: 1 << 40, ExpForThisLevel: 1 << 39, ExpForNextLevel: 1 << 41}, EncodePetStatusUpdate, DecodePetStatusUpdate),
		trip("PetInfo", petInfo, EncodePetInfo, DecodePetInfo),
		bare("PetitionVote", EncodePetitionVote, DecodePetitionVote),
		trip("PlaySound", PlaySound{Type: wireconst.PlaySoundTypeMusic, File: "B03_D", BindToObject: true, ObjectID: 5, Location: here, Delay: 2}, EncodePlaySound, DecodePlaySound),
		trip("Ride", Ride{ObjectID: 5, Mounted: true, MountType: 1, TemplateID: 1012526}, EncodeRide, DecodeRide),
		trip("Ride", Ride{ObjectID: 5, TemplateID: 1000000}, EncodeRide, DecodeRide),
		trip("ExShowScreenMessage", ExShowScreenMessage{DurationMs: 5000, Text: "Welcome"}, EncodeExShowScreenMessage, DecodeExShowScreenMessage),
		trip("ShortCutInit", ShortCutInit{Shortcuts: []Shortcut{
			{Type: wireconst.ShortcutItem, Index: 0, ID: 268435456, CharacterType: 1, SharedReuseGroup: -1, RemainingSeconds: 3, ReuseSeconds: 30, AugmentationID: 42},
			{Type: wireconst.ShortcutSkill, Index: 13, ID: 1177, Level: 3, CharacterType: 1},
			{Type: wireconst.ShortcutAction, Index: -1, ID: 2, CharacterType: 1},
		}}, EncodeShortCutInit, DecodeShortCutInit),
		trip("ShortCutInit", ShortCutInit{}, EncodeShortCutInit, DecodeShortCutInit),
		trip("ShortCutRegister", ShortCutRegister{Shortcut: Shortcut{Type: wireconst.ShortcutMacro, Index: 119, ID: 1000, CharacterType: 1}}, EncodeShortCutRegister, DecodeShortCutRegister),
		trip("ShortCutDelete", ShortCutDelete{Index: 25}, EncodeShortCutDelete, DecodeShortCutDelete),
		trip("ExEnchantSkillList", ExEnchantSkillList{Skills: []EnchantSkillEntry{{ID: 1177, Level: 101, SPCost: 300000, XPCost: 1 << 33}}}, EncodeExEnchantSkillList, DecodeExEnchantSkillList),
		trip("ExEnchantSkillInfo", ExEnchantSkillInfo{ID: 1177, Level: 101, SPCost: 300000, XPCost: 1 << 33, Rate: 82, Requirements: []EnchantSkillRequirement{{Type: 4, ItemID: 6622, Count: 1}}}, EncodeExEnchantSkillInfo, DecodeExEnchantSkillInfo),
		bare("SunRise", EncodeSunRise, DecodeSunRise),
		bare("SunSet", EncodeSunSet, DecodeSunSet),
		trip("ExRedSky", ExRedSky{Duration: 10}, EncodeExRedSky, DecodeExRedSky),
		trip("SSQStatusFestival", SSQStatusFestival{Period: 1, Festivals: []SSQFestival{
			{MaxScore: 60, Dusk: SSQFestivalBest{Score: 40, Members: []string{"Fighter", ""}}},
			{MaxScore: 70, Dawn: SSQFestivalBest{Score: 50, Members: []string{"Other"}}},
		}}, EncodeSSQStatusFestival, DecodeSSQStatusFestival),
		trip("SSQStatusFestival", SSQStatusFestival{}, EncodeSSQStatusFestival, DecodeSSQStatusFestival),
		trip("SocialAction", SocialAction{ObjectID: 5, ActionID: 3}, EncodeSocialAction, DecodeSocialAction),
		trip("TitleUpdate", TitleUpdate{ObjectID: 5, Title: "Knight"}, EncodeTitleUpdate, DecodeTitleUpdate),
	)
}

var petInfo = PetInfo{
	SummonType: 2, ObjectID: 5, TemplateID: 1012077, At: here, Heading: 32768,
	MAtkSpd: 333, PAtkSpd: 278, RunSpd: 160, WalkSpd: 80,
	MoveMultiplier: 1.1, AtkSpdMultiplier: 1.2, CollisionRadius: 13, CollisionHeight: 12.5,
	Weapon: 6660, Armor: 6648, InCombat: true, AlikeDead: true,
	Name: "Wolfie", Title: "Owner", PvpFlag: 1, Karma: 2,
	CurFed: 3, MaxFed: 4, CurHP: 5, MaxHP: 6, CurMP: 7, MaxMP: 8, SP: 9, Level: 20,
	Exp: 1 << 34, ExpForThisLevel: 1 << 33, ExpForNextLevel: 1 << 35,
	TotalWeight: 10, WeightLimit: 11, PAtk: 12, PDef: 13, MAtk: 14, MDef: 15,
	Accuracy: 16, EvasionRate: 17, CriticalHit: 18, MoveSpeed: 19, AbnormalEffect: 20,
	Mountable: true, MoveType: 1, Team: 2, SoulShotsPerHit: 21, SpiritShotsPerHit: 22,
}

// The layouts that hang on a state or repeat a value refuse what their
// encoders never write.
func TestPlainDecodersRefuseWhatTheEncodersNeverWrite(t *testing.T) {
	// changed returns a copy of payload with the byte at from the end
	// replaced by another.
	changed := func(payload []byte, fromEnd int) []byte {
		p := append([]byte(nil), payload...)
		p[len(p)-fromEnd]++
		return p
	}
	for _, tc := range []struct {
		name    string
		payload []byte
		decode  func([]byte) error
	}{
		{
			name:    "StopRotation trailing byte",
			payload: changed(encoded(EncodeStopRotation, StopRotation{Degree: 7}), 1),
			decode:  func(p []byte) error { _, err := DecodeStopRotation(p); return err },
		},
		{
			name: "PetInfo second attack speed",
			// The tail after MAtkSpd is 17 bytes.
			payload: changed(encoded(EncodePetInfo, petInfo), 4+2+1+2+1+4+4+4),
			decode:  func(p []byte) error { _, err := DecodePetInfo(p); return err },
		},
		{
			name:    "ExGetBossRecord padding",
			payload: changed(encoded(EncodeExGetBossRecord, ExGetBossRecord{}), 4),
			decode:  func(p []byte) error { _, err := DecodeExGetBossRecord(p); return err },
		},
		{
			name:    "ExCursedWeaponLocation second zero",
			payload: changed(encoded(EncodeExCursedWeaponLocation, ExCursedWeaponLocation{}), 4),
			decode:  func(p []byte) error { _, err := DecodeExCursedWeaponLocation(p); return err },
		},
		{
			name:    "ExSendManorList id",
			payload: changed(encoded(EncodeExSendManorList, ExSendManorList{Names: []string{""}}), 6),
			decode:  func(p []byte) error { _, err := DecodeExSendManorList(p); return err },
		},
		{
			name:    "ShortCutDelete padding",
			payload: changed(encoded(EncodeShortCutDelete, ShortCutDelete{}), 4),
			decode:  func(p []byte) error { _, err := DecodeShortCutDelete(p); return err },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.decode(tc.payload); err == nil {
				t.Errorf("decoded % x, want an error", tc.payload)
			}
		})
	}
}
