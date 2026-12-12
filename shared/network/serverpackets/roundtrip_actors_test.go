package serverpackets

import (
	"math"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// oddIDsEquipable stands for the item table a warehouse view is read with.
func oddIDsEquipable(itemID int32) bool { return itemID%2 != 0 }

func decodeWarehouseView(payload []byte) (GMViewWarehouseWithdrawList, error) {
	return DecodeGMViewWarehouseWithdrawList(payload, oddIDsEquipable)
}

var userInfoSample = UserInfo{
	At: here, Heading: 1, ObjectID: 2, Name: "Fighter", Race: 1, Sex: 1, VisibleClassID: 92, Level: 40, Exp: 1 << 40,
	STR: 3, DEX: 4, CON: 5, INT: 6, WIT: 7, MEN: 8,
	MaxHP: 9, CurHP: 10, MaxMP: 11, CurMP: 12, SP: 13, CurrentWeight: 14, WeightLimit: 15,
	PaperdollObjectIDs:    [CharSelectPaperdollSlots]int32{0: 1, 7: 268435456, 14: 268435456, 16: 9},
	PaperdollTemplateIDs:  [CharSelectPaperdollSlots]int32{0: 10, 7: 2369, 14: 2369, 16: 90},
	RightHandAugmentation: 16, LeftHandAugmentation: -17,
	PAtk: 18, PAtkSpd: 19, PDef: 20, Evasion: 21, Accuracy: 22, CriticalRate: 23, MAtk: 24, MAtkSpd: 25, MDef: 26,
	PvPFlag: 27, Karma: 28, RunSpd: 29, WalkSpd: 30, SwimSpd: 31, FlyRunSpd: 29, FlyWalkSpd: 30,
	MoveMultiplier: 1.1, AtkSpdMultiplier: 1.2, CollisionRadius: 9.5, CollisionHeight: 23.25,
	HairStyle: 1, HairColor: 2, Face: 3, IsGM: true, Title: "Title",
	ClanID: 32, ClanCrestID: 33, AllyID: 34, AllyCrestID: 35,
	Relation:  wireconst.UserInfoRelationClanLeader,
	MountType: 2, OperateType: 1, CanCrystallize: true, PKKills: 36, PvPKills: 37,
	CubicIDs: []int{1, 3}, PartyRoom: true, AbnormalEffect: 38, ClanPrivileges: 39,
	RecommendationsLeft: 40, RecommendationsHave: 41, MountNPCID: 1012526, InventoryLimit: 80,
	ClassID: 93, MaxCP: 42, CurCP: 43, EnchantEffect: 127, Team: wireconst.TeamBlue, ClanCrestLargeID: 44,
	Noble: true, Hero: true, Fishing: true, Bait: there,
	NameColor: 45, Running: true, PledgeClass: 46, PledgeType: 47, TitleColor: 48, CursedWeaponStage: 49,
}

var charInfoSample = CharInfo{
	At: here, BoatObjectID: 1, ObjectID: 2, Name: "Fighter", Race: 1, Sex: 1, VisibleClassID: 92,
	PaperdollTemplateIDs:  [CharInfoPaperdollSlots]int32{0: 1, 1: 2369, 9: 2369, 11: 90},
	RightHandAugmentation: 3, LeftHandAugmentation: 4,
	PvPFlag: 5, Karma: 6, MAtkSpd: 7, PAtkSpd: 8, RunSpd: 9, WalkSpd: 10, SwimSpd: 11, FlyRunSpd: 9, FlyWalkSpd: 10,
	MoveMultiplier: 1.1, AtkSpdMultiplier: 1.2, CollisionRadius: 9.5, CollisionHeight: 23.25,
	HairStyle: 1, HairColor: 2, Face: 3, Title: "Invisible", ClanID: 12, ClanCrestID: 13, AllyID: 14, AllyCrestID: 15,
	Standing: true, Running: true, InCombat: true, AlikeDead: true, Hidden: true, MountType: 1, OperateType: 2,
	CubicIDs: []int{2}, PartyRoom: true, AbnormalEffect: 16, RecommendationsLeft: 9, RecommendationsHave: 200,
	ClassID: 93, MaxCP: 17, CurCP: 18, EnchantEffect: 4, Team: 2, ClanCrestLargeID: 19,
	Noble: true, Hero: true, Fishing: true, Bait: there, NameColor: 20, Heading: 21,
	PledgeClass: 22, PledgeType: -1, TitleColor: 23, CursedWeaponStage: 24,
}

var npcInfoSample = NPCInfo{
	ObjectID: 1, TemplateID: 1020001, Attackable: true, At: here, Heading: 2, MAtkSpd: 3, PAtkSpd: 4,
	RunSpd: 120, WalkSpd: 60, SwimRunSpd: 50, SwimWalkSpd: 40,
	MoveMultiplier: 1.1, AtkSpdMultiplier: 1.2, CollisionRadius: 8.5, CollisionHeight: 24,
	RightHand: 5, Chest: 6, LeftHand: 7, Running: true, InCombat: true, AlikeDead: true, SummonAnimation: 2,
	Name: "Gremlin", Title: "Lv 1", Summon: true, PvPFlag: 1, Karma: 2, AbnormalEffect: 3,
	ClanID: 4, ClanCrestID: 5, AllyID: 6, AllyCrestID: 7, MoveType: 1, Team: 2, EnchantEffect: 8, Flying: true,
}

var gmViewCharacterSample = GMViewCharacterInfo{
	At: here, Heading: 1, ObjectID: 2, Name: "Fighter", Race: 1, Sex: 1, ClassID: 93, Level: 40, Exp: 1 << 40,
	STR: 3, DEX: 4, CON: 5, INT: 6, WIT: 7, MEN: 8,
	MaxHP: 9, CurHP: 10, MaxMP: 11, CurMP: 12, SP: 13, CurrentWeight: 14, WeightLimit: 15,
	PaperdollObjectIDs:   [CharSelectPaperdollSlots]int32{7: 268435456, 14: 268435456},
	PaperdollTemplateIDs: [CharSelectPaperdollSlots]int32{7: 2369, 14: 2369},
	PAtk:                 18, PAtkSpd: 19, PDef: 20, Evasion: 21, Accuracy: 22, CriticalRate: 23, MAtk: 24, MAtkSpd: 25, MDef: 26,
	PvPFlag: 27, Karma: 28, RunSpd: 29, WalkSpd: 30, SwimSpd: 31, FlyRunSpd: 29, FlyWalkSpd: 30,
	MoveMultiplier: 1.1, AtkSpdMultiplier: 1.2, CollisionRadius: 9.5, CollisionHeight: 23.25,
	HairStyle: 1, HairColor: 2, Face: 3, IsGM: true, Title: "Title", ClanID: 32, ClanCrestID: 33, AllyID: 34,
	MountType: 2, OperateType: 1, CanCrystallize: true, PKKills: 36, PvPKills: 37,
	RecommendationsLeft: 40, RecommendationsHave: 41, MaxCP: 42, CurCP: 43, Running: true,
	PledgeClass: 46, Noble: true, Hero: true, NameColor: 47, TitleColor: 48,
}

var warehouseViewSample = GMViewWarehouseWithdrawList{Name: "Bo", Adena: 5000, Items: []GMViewWarehouseItem{
	{Category: 0, ObjectID: 1, ItemID: 2369, Count: 1, Equipable: true, BodyPart: 128, Enchant: 3, SoulshotCount: 2, SpiritshotCount: 1, Augmentation: -65000},
	{Category: 4, ObjectID: 2, ItemID: 58, Count: 100, SubCategory: 5, CustomType1: 1},
}}

func monRaceSample(code1 int32) MonRaceInfo {
	p := MonRaceInfo{Code1: code1, Code2: 15322}
	for i := range p.Runners {
		p.Runners[i] = MonRaceRunner{ObjectID: int32(i + 1), NPCID: 1031003, CollisionHeight: 20, CollisionRadius: 10}
		if code1 == 0 {
			p.Runners[i].Speeds[0], p.Runners[i].Speeds[MonRaceSegments-1] = 90, uint8(i)
		}
	}
	return p
}

var (
	primitivePoint = PrimitivePoint{Name: "a", Color: 0xff8001, NameColored: true, X: 1, Y: -2, Z: 3}
	primitiveLine  = PrimitiveLine{PrimitivePoint: PrimitivePoint{Color: 0xffffff}, X2: 4, Y2: 5, Z2: -6}
)

var actorRoundTrips = []roundTrip{
	trip("UserInfo", UserInfo{}, byValue(EncodeUserInfo), DecodeUserInfo),
	trip("UserInfo", userInfoSample, byValue(EncodeUserInfo), DecodeUserInfo),
	trip("CharInfo", CharInfo{}, byValue(EncodeCharInfo), DecodeCharInfo),
	trip("CharInfo", charInfoSample, byValue(EncodeCharInfo), DecodeCharInfo),
	trip("CharSelected", CharSelected{}, EncodeCharSelected, DecodeCharSelected),
	trip("CharSelected", CharSelected{
		Name: "Fighter", ObjectID: 1, Title: "T", SessionID: -7, ClanID: 12, Sex: 1, Race: 2, ClassID: 3, At: here,
		CurHP: 80.5, CurMP: 30.25, SP: 500, Exp: 1 << 40, Level: 40, Karma: 5, PKKills: 6,
		INT: 7, STR: 8, CON: 9, MEN: 10, DEX: 11, WIT: 12, GameTime: 1439,
	}, EncodeCharSelected, DecodeCharSelected),
	trip("NPCInfo", NPCInfo{}, byValue(EncodeNPCInfo), DecodeNPCInfo),
	trip("NPCInfo", npcInfoSample, byValue(EncodeNPCInfo), DecodeNPCInfo),
	trip("ServerObjectInfo", ServerObjectInfo{ObjectID: 1, TemplateID: 1031001, Name: "Door", At: here}, EncodeServerObjectInfo, DecodeServerObjectInfo),
	trip("ServerObjectInfo", ServerObjectInfo{ObjectID: 1, TemplateID: 1031001, Attackable: true, At: there, Heading: 2, CollisionRadius: 5, CollisionHeight: 6, CurHP: 7, MaxHP: 8}, EncodeServerObjectInfo, DecodeServerObjectInfo),
	trip("Attack", Attack{}, EncodeAttack, DecodeAttack),
	trip("Attack", Attack{AttackerID: 1, At: here, Hits: []AttackHit{{TargetID: 2, Damage: 100, Flags: wireconst.AttackHitMiss}}}, EncodeAttack, DecodeAttack),
	trip("Attack", Attack{AttackerID: 1, At: there, Hits: []AttackHit{{TargetID: 2, Damage: 100}, {TargetID: 3, Damage: -1, Flags: wireconst.AttackHitCritical}}}, EncodeAttack, DecodeAttack),
	trip("FlyToLocation", FlyToLocation{ObjectID: 1, Destination: there, Origin: here, Flight: skill.Flight(3)}, EncodeFlyToLocation, DecodeFlyToLocation),
	trip("PetStatusShow", PetStatusShow{SummonType: 2}, EncodePetStatusShow, DecodePetStatusShow),
	trip("PetDelete", PetDelete{SummonType: 2, ObjectID: 5}, EncodePetDelete, DecodePetDelete),
	trip("SetSummonRemainTime", SetSummonRemainTime{Total: 100, Remaining: 40}, EncodeSetSummonRemainTime, DecodeSetSummonRemainTime),
	trip("PetItemList", PetItemList{}, EncodePetItemList, DecodePetItemList),
	trip("PetItemList", PetItemList{Items: []ItemInfo{{Category: 1, ObjectID: 2, ItemID: 3, Count: 4, SubCategory: 5, CustomType1: 6, Equipped: true, BodyPart: 7, Enchant: 8, CustomType2: 9}, {}}}, EncodePetItemList, DecodePetItemList),
	trip("PetInventoryUpdate", PetInventoryUpdate{}, EncodePetInventoryUpdate, DecodePetInventoryUpdate),
	trip("PetInventoryUpdate", PetInventoryUpdate{Changes: []PetItemChange{{State: 1, ItemInfo: ItemInfo{ObjectID: 2, Equipped: true}}, {State: 3}}}, EncodePetInventoryUpdate, DecodePetInventoryUpdate),
	trip("GMViewCharacterInfo", GMViewCharacterInfo{}, EncodeGMViewCharacterInfo, DecodeGMViewCharacterInfo),
	trip("GMViewCharacterInfo", gmViewCharacterSample, EncodeGMViewCharacterInfo, DecodeGMViewCharacterInfo),
	trip("GMViewSkillInfo", GMViewSkillInfo{Name: "Bo"}, EncodeGMViewSkillInfo, DecodeGMViewSkillInfo),
	trip("GMViewSkillInfo", GMViewSkillInfo{Name: "Bo", Skills: []SkillListEntry{{ID: 1204, Level: 2}, {ID: 3, Level: 1, Passive: true}, {ID: 239, Level: -1, Disabled: true}}}, EncodeGMViewSkillInfo, DecodeGMViewSkillInfo),
	trip("GMViewQuestList", GMViewQuestList{Name: "Bo"}, EncodeGMViewQuestList, DecodeGMViewQuestList),
	trip("GMViewQuestList", GMViewQuestList{Name: "Bo", Quests: []QuestListEntry{{QuestID: 1, Flags: -1}}}, EncodeGMViewQuestList, DecodeGMViewQuestList),
	trip("GMViewWarehouseWithdrawList", GMViewWarehouseWithdrawList{Name: "Bo"}, EncodeGMViewWarehouseWithdrawList, decodeWarehouseView),
	trip("GMViewWarehouseWithdrawList", warehouseViewSample, EncodeGMViewWarehouseWithdrawList, decodeWarehouseView),
	trip("DoorInfo", DoorInfo{ObjectID: 1, DoorID: 2, ShowHP: true, Closed: true, MaxHP: 3, HP: 4}, EncodeDoorInfo, DecodeDoorInfo),
	trip("DoorStatusUpdate", DoorStatusUpdate{ObjectID: 1, Closed: true, Damage: 6, ShowHP: true, DoorID: 2, MaxHP: 3, HP: 4}, EncodeDoorStatusUpdate, DecodeDoorStatusUpdate),
	trip("StaticObjectInfo", StaticObjectInfo{StaticObjectID: 1, ObjectID: 2}, EncodeStaticObjectInfo, DecodeStaticObjectInfo),
	trip("ChairSit", ChairSit{PlayerID: 1, StaticObjectID: 2}, EncodeChairSit, DecodeChairSit),
	trip("ShowTownMap", ShowTownMap{Texture: "town_map.Gludio_T_Map", X: -1, Y: 2}, EncodeShowTownMap, DecodeShowTownMap),
	trip("MonRaceInfo", monRaceSample(0), EncodeMonRaceInfo, DecodeMonRaceInfo),
	trip("MonRaceInfo", monRaceSample(8), EncodeMonRaceInfo, DecodeMonRaceInfo),
	trip("SpecialCamera", SpecialCamera{ObjectID: 1, Distance: 2, Yaw: 3, Pitch: 4, Time: 5, Duration: 6, Turn: 7, Rise: 8, Widescreen: 1, Unknown: -1}, EncodeSpecialCamera, DecodeSpecialCamera),
	bare("ExPlayScene", EncodeExPlayScene, DecodeExPlayScene),
	trip("SSQInfo", SSQInfo{Sky: wireconst.SSQSkyDawn}, EncodeSSQInfo, DecodeSSQInfo),
	trip("SSQStatus", SSQStatus{Page: wireconst.SSQPageRecord, Period: 1, Record: SSQRecordPage{
		Cycle: 2, PeriodMessage: 3, UntilMessage: 4, PlayerCabal: 1, PlayerSeal: 2, PlayerStones: 5, PlayerAncientAdena: 6,
		Dusk: SSQCabalScore{StoneProportion: 7, FestivalScore: 8, TotalScore: 9, Percent: 40},
		Dawn: SSQCabalScore{StoneProportion: 10, FestivalScore: 11, TotalScore: 12, Percent: 60},
	}}, EncodeSSQStatus, DecodeSSQStatus),
	trip("SSQStatus", SSQStatus{Page: wireconst.SSQPageSeals, Period: 3, Seals: []SSQSeal{{Seal: 1, Owner: 2, DuskPercent: 10, DawnPercent: 90}}}, EncodeSSQStatus, DecodeSSQStatus),
	trip("SSQStatus", SSQStatus{Page: wireconst.SSQPagePrediction, Period: 1, Winner: 2, Predictions: []SSQPrediction{{Owner: 1, Predicted: 2, Message: 1289}, {}}}, EncodeSSQStatus, DecodeSSQStatus),
	trip("SSQStatus", SSQStatus{Page: 5, Period: 2}, EncodeSSQStatus, DecodeSSQStatus),
	trip("ExServerPrimitive", ExServerPrimitive{Name: "d", At: here}, EncodeExServerPrimitive, DecodeExServerPrimitive),
	trip("ExServerPrimitive", ExServerPrimitive{Name: "d", At: here, Points: []PrimitivePoint{primitivePoint, {}}, Lines: []PrimitiveLine{primitiveLine}}, EncodeExServerPrimitive, DecodeExServerPrimitive),
}

func init() {
	roundTrips = append(roundTrips, actorRoundTrips...)
	// An Attack with hits cut to its opcode is the attack with none.
	openEnded["Attack"] = true
}

// TestActorDecodersRefuseWhatNoEncoderWrites changes one field of a payload
// at a time to a value its encoder never writes.
func TestActorDecodersRefuseWhatNoEncoderWrites(t *testing.T) {
	// flip changes the byte at offset from the end of payload.
	flip := func(payload []byte, fromEnd int) []byte {
		out := slices.Clone(payload)
		out[len(out)-fromEnd] ^= 0x40
		return out
	}
	set := func(payload []byte, at int, b byte) []byte {
		out := slices.Clone(payload)
		out[at] = b
		return out
	}
	userInfo := encoded(byValue(EncodeUserInfo), UserInfo{})
	// An empty name leaves every offset up to the paperdoll fixed.
	const userBonusSlots = 1 + 5*4 + 2 + 4*4 + 8 + 13*4
	charSelected := encoded(EncodeCharSelected, CharSelected{})
	npc := encoded(byValue(EncodeNPCInfo), NPCInfo{})
	object := encoded(EncodeServerObjectInfo, ServerObjectInfo{})
	door := encoded(EncodeDoorInfo, DoorInfo{})
	race := encoded(EncodeMonRaceInfo, monRaceSample(8))
	seals := encoded(EncodeSSQStatus, SSQStatus{Page: wireconst.SSQPageSeals})
	prediction := encoded(EncodeSSQStatus, SSQStatus{Page: wireconst.SSQPagePrediction, Predictions: []SSQPrediction{{}}})
	pointLast := encoded(EncodeExServerPrimitive, ExServerPrimitive{Lines: []PrimitiveLine{{}}})
	// A line row followed by a point row: the order no drawing is written in.
	pointLast = append(pointLast, encoded(EncodeExServerPrimitive, ExServerPrimitive{Points: []PrimitivePoint{{}}})[1+2+2+5*4+4:]...)
	pointLast[1+2+2+5*4] = 2

	decode := decoders()
	for _, c := range []struct {
		name, packet string
		payload      []byte
	}{
		{"UserInfo bonus slots", "UserInfo", set(userInfo, userBonusSlots, 41)},
		{"UserInfo trailing byte", "UserInfo", append(slices.Clone(userInfo), 0)},
		{"CharSelected repeated class", "CharSelected", flip(charSelected, 20)},
		{"NPCInfo repeated height", "NPCInfo", flip(npc, 9)},
		{"ServerObjectInfo fixed one", "ServerObjectInfo", flip(object, 8)},
		{"DoorInfo fixed zero", "DoorInfo", flip(door, 1)},
		{"MonRaceInfo speed outside code 0", "MonRaceInfo", flip(race, 5)},
		{"SSQStatus retain percent", "SSQStatus", set(seals, 3, 11)},
		{"SSQStatus prediction filler", "SSQStatus", flip(prediction, 1)},
		{"ExServerPrimitive point after line", "ExServerPrimitive", pointLast},
		{"Attack cut after the attacker", "Attack", []byte{opcode.GameServerAttack, 1, 0, 0, 0}},
	} {
		if got, err := decode[c.packet].decode(c.payload); err == nil {
			t.Errorf("%s: % x decoded to %+v, want an error", c.name, c.payload, got)
		}
	}
}

// TestRepeatedBodySizeIsComparedByBits: a size that is not a number still
// reads back, though it does not equal itself.
func TestRepeatedBodySizeIsComparedByBits(t *testing.T) {
	payload := encoded(byValue(EncodeNPCInfo), NPCInfo{CollisionRadius: math.NaN(), CollisionHeight: math.NaN()})
	if _, err := DecodeNPCInfo(payload); err != nil {
		t.Fatal(err)
	}
}

// byValue adapts an encoder that takes its packet by pointer, as those of
// the large packets built for every viewer do.
func byValue[T any](encode func(*wire.Writer, *T)) func(*wire.Writer, T) {
	return func(w *wire.Writer, p T) { encode(w, &p) }
}
