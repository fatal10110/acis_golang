package serverpackets

import (
	"bytes"
	"testing"

	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
)

var siegeClan = SiegeClan{ClanID: 9, Name: "Clan", LeaderName: "Leader", CrestID: 4, AllyID: 8, AllyName: "Ally", AllyCrestID: -3}

var effects = []EffectIcon{{SkillID: 1204, Level: 2, Seconds: 1200}, {SkillID: 1040, Level: 65535, Seconds: -1}}

func init() {
	roundTrips = append(roundTrips,
		trip("CreatureSay", CreatureSay{ObjectID: 5, SayType: 2, Name: "Fighter", Text: "hello \U0001f600"}, EncodeCreatureSay, DecodeCreatureSay),
		trip("CreatureSay", CreatureSay{}, EncodeCreatureSay, DecodeCreatureSay),
		trip("SystemMessage", SystemMessage{ID: 34}, EncodeSystemMessage, DecodeSystemMessage),
		trip("SystemMessage", SystemMessage{ID: 1, Params: []SystemMessageParam{
			{Type: wireconst.SystemMessageParamText, Text: "Fighter"},
			{Type: wireconst.SystemMessageParamNumber, Value: -25},
			{Type: wireconst.SystemMessageParamItemName, Value: 57},
			{Type: wireconst.SystemMessageParamSkillName, Value: 1177, Level: 3},
			{Type: wireconst.SystemMessageParamItemNumber, Value: 1 << 30},
			{Type: wireconst.SystemMessageParamZoneName, X: -84318, Y: 244579, Z: -3730},
			{Type: wireconst.SystemMessageParamText},
		}}, EncodeSystemMessage, DecodeSystemMessage),

		trip("SkillList", SkillList{}, EncodeSkillList, DecodeSkillList),
		trip("SkillList", SkillList{Skills: []SkillListEntry{{ID: 1204, Level: 2}, {ID: 3, Level: 1, Passive: true}, {ID: 239, Level: -1, Disabled: true}}}, EncodeSkillList, DecodeSkillList),
		trip("SkillCoolTime", SkillCoolTime{}, EncodeSkillCoolTime, DecodeSkillCoolTime),
		trip("SkillCoolTime", SkillCoolTime{Entries: []SkillCoolTimeEntry{{SkillID: 1, Level: 2, ReuseSeconds: 30, RemainingSeconds: 12}, {}}}, EncodeSkillCoolTime, DecodeSkillCoolTime),
		trip("AcquireSkillList", AcquireSkillList{}, EncodeAcquireSkillList, DecodeAcquireSkillList),
		trip("AcquireSkillList", AcquireSkillList{Type: wireconst.AcquireSkillTypeClan, Skills: []AcquireSkillListEntry{{ID: 1, Level: 2, Cost: 3, Unknown: 4}, {}}}, EncodeAcquireSkillList, DecodeAcquireSkillList),
		trip("AcquireSkillInfo", AcquireSkillInfo{ID: 1, Level: 2, SPCost: 300, Mode: 1}, EncodeAcquireSkillInfo, DecodeAcquireSkillInfo),
		trip("AcquireSkillInfo", AcquireSkillInfo{ID: 1, Level: 2, SPCost: 300, Mode: 1, Requirements: []SkillRequirement{{Type: 99, ItemID: 57, Count: 5, Unknown: 1}}}, EncodeAcquireSkillInfo, DecodeAcquireSkillInfo),
		bare("AcquireSkillDone", EncodeAcquireSkillDone, DecodeAcquireSkillDone),

		trip("RelationChanged", RelationChanged{ObjectID: 5, Relation: 0x20, IsAutoAttackable: true, Karma: -5, PvPFlag: 1}, EncodeRelationChanged, DecodeRelationChanged),
		trip("EtcStatusUpdate", EtcStatusUpdate{Charges: 2, WeightPenalty: 3, Blocked: true, GradePenalty: true, DeathPenaltyLevel: 4}, EncodeEtcStatusUpdate, DecodeEtcStatusUpdate),
		trip("EtcStatusUpdate", EtcStatusUpdate{DangerArea: true, CharmOfCourage: true}, EncodeEtcStatusUpdate, DecodeEtcStatusUpdate),
		trip("AbnormalStatusUpdate", AbnormalStatusUpdate{}, EncodeAbnormalStatusUpdate, DecodeAbnormalStatusUpdate),
		trip("AbnormalStatusUpdate", AbnormalStatusUpdate{Effects: effects}, EncodeAbnormalStatusUpdate, DecodeAbnormalStatusUpdate),
		trip("ShortBuffStatusUpdate", ShortBuffStatusUpdate{SkillID: 1204, Level: 2, Duration: 20}, EncodeShortBuffStatusUpdate, DecodeShortBuffStatusUpdate),
		trip("PartySpelled", PartySpelled{Kind: wireconst.PartySpelledPet, ObjectID: 5}, EncodePartySpelled, DecodePartySpelled),
		trip("PartySpelled", PartySpelled{Kind: wireconst.PartySpelledServitor, ObjectID: 5, Effects: effects}, EncodePartySpelled, DecodePartySpelled),

		trip("ChooseInventoryItem", ChooseInventoryItem{ItemID: 729}, EncodeChooseInventoryItem, DecodeChooseInventoryItem),
		trip("EnchantResult", EnchantResult{Result: wireconst.EnchantResultBrokenNoCrystals}, EncodeEnchantResult, DecodeEnchantResult),
		trip("SpawnItem", SpawnItem{ObjectID: 5, ItemID: 57, At: here, Stackable: true, Count: 1000}, EncodeSpawnItem, DecodeSpawnItem),
		trip("SpawnItem", SpawnItem{ObjectID: 5, ItemID: 57, At: there}, EncodeSpawnItem, DecodeSpawnItem),
		trip("DropItem", DropItem{DropperID: 6, ObjectID: 5, ItemID: 57, At: here, Stackable: true, Count: 1000}, EncodeDropItem, DecodeDropItem),
		trip("GetItem", GetItem{PickerID: 6, ObjectID: 5, At: there}, EncodeGetItem, DecodeGetItem),

		trip("ExAutoSoulShot", ExAutoSoulShot{ItemID: 1463, Enabled: true}, EncodeExAutoSoulShot, DecodeExAutoSoulShot),
		trip("ExAutoSoulShot", ExAutoSoulShot{ItemID: -1}, EncodeExAutoSoulShot, DecodeExAutoSoulShot),
		trip("ExUseSharedGroupItem", ExUseSharedGroupItem{ItemID: 728, GroupID: 1, RemainingSeconds: 30, TotalSeconds: 60}, EncodeExUseSharedGroupItem, DecodeExUseSharedGroupItem),
		trip("ExDuelAskStart", ExDuelAskStart{Requester: "Fighter", Party: true}, EncodeExDuelAskStart, DecodeExDuelAskStart),
		trip("ExDuelReady", ExDuelReady{Party: true}, EncodeExDuelReady, DecodeExDuelReady),
		trip("ExDuelReady", ExDuelReady{}, EncodeExDuelReady, DecodeExDuelReady),
		trip("ExDuelStart", ExDuelStart{Party: true}, EncodeExDuelStart, DecodeExDuelStart),
		trip("ExDuelEnd", ExDuelEnd{Party: true}, EncodeExDuelEnd, DecodeExDuelEnd),
		trip("ExDuelUpdateUserInfo", ExDuelUpdateUserInfo{Name: "Fighter", ObjectID: 5, ClassID: 3, Level: 40, HP: 1, MaxHP: 2, MP: 3, MaxMP: 4, CP: 5, MaxCP: -6}, EncodeExDuelUpdateUserInfo, DecodeExDuelUpdateUserInfo),
		trip("ExMultiPartyCommandChannelInfo", ExMultiPartyCommandChannelInfo{LeaderName: "Leader", Members: 9}, EncodeExMultiPartyCommandChannelInfo, DecodeExMultiPartyCommandChannelInfo),
		trip("ExMultiPartyCommandChannelInfo", ExMultiPartyCommandChannelInfo{LeaderName: "Leader", Members: 9, Parties: []ChannelParty{{LeaderName: "A", LeaderID: 5, Members: 4}, {}}}, EncodeExMultiPartyCommandChannelInfo, DecodeExMultiPartyCommandChannelInfo),

		trip("SiegeInfo", SiegeInfo{CastleID: 5, IsLord: true, OwnerID: 7, OwnerName: "Owner", LeaderName: "Leader", AllyID: 3, AllyName: "Ally", Now: 1700000000, SiegeDate: 1700003600}, EncodeSiegeInfo, DecodeSiegeInfo),
		trip("SiegeInfo", SiegeInfo{OwnerName: "NPC"}, EncodeSiegeInfo, DecodeSiegeInfo),
		trip("SiegeAttackerList", SiegeAttackerList{ID: 5}, EncodeSiegeAttackerList, DecodeSiegeAttackerList),
		trip("SiegeAttackerList", SiegeAttackerList{ID: 5, Attackers: []SiegeClan{siegeClan, {}}}, EncodeSiegeAttackerList, DecodeSiegeAttackerList),
		trip("SiegeDefenderList", SiegeDefenderList{ID: 5}, EncodeSiegeDefenderList, DecodeSiegeDefenderList),
		trip("SiegeDefenderList", SiegeDefenderList{ID: 5, Defenders: []SiegeDefender{{SiegeClan: siegeClan, Side: wireconst.SiegeDefenderOwner}, {}}}, EncodeSiegeDefenderList, DecodeSiegeDefenderList),
	)
}

// TestExtendedDecodersCheckTheSubOpcode: an extended packet under another
// sub-opcode is not the packet.
func TestExtendedDecodersCheckTheSubOpcode(t *testing.T) {
	var seen int
	for _, rt := range roundTrips {
		if rt.payload[0] != opcode.GameServerExtended {
			continue
		}
		seen++
		other := bytes.Clone(rt.payload)
		other[1]++
		if _, err := rt.decode(other); err == nil {
			t.Errorf("%s decoded under sub-opcode %#02x", rt.packet, other[1])
		}
	}
	if seen == 0 {
		t.Fatal("no extended packet among the round trips")
	}
}

// TestBatchDecodersRefuseWhatNoEncoderWrites changes one field of a payload
// to a value its encoder never puts there.
func TestBatchDecodersRefuseWhatNoEncoderWrites(t *testing.T) {
	skills := encoded(EncodeSkillList, SkillList{Skills: []SkillListEntry{{ID: 1}}})
	acquire := encoded(EncodeAcquireSkillList, AcquireSkillList{Skills: []AcquireSkillListEntry{{ID: 1, Level: 2}}})
	spawn := encoded(EncodeSpawnItem, SpawnItem{})
	drop := encoded(EncodeDropItem, DropItem{})
	attackers := encoded(EncodeSiegeAttackerList, SiegeAttackerList{Attackers: []SiegeClan{{}}})
	defenders := encoded(EncodeSiegeDefenderList, SiegeDefenderList{Defenders: []SiegeDefender{{}}})
	info := encoded(EncodeSiegeInfo, SiegeInfo{})
	channel := encoded(EncodeExMultiPartyCommandChannelInfo, ExMultiPartyCommandChannelInfo{})
	relation := encoded(EncodeRelationChanged, RelationChanged{})
	etc := encoded(EncodeEtcStatusUpdate, EtcStatusUpdate{})
	auto := encoded(EncodeExAutoSoulShot, ExAutoSoulShot{})
	duel := encoded(EncodeExDuelEnd, ExDuelEnd{})
	abnormal := encoded(EncodeAbnormalStatusUpdate, AbnormalStatusUpdate{})
	spelled := encoded(EncodePartySpelled, PartySpelled{})
	say := encoded(EncodeCreatureSay, CreatureSay{})

	set := func(payload []byte, offset int, value ...byte) []byte {
		out := bytes.Clone(payload)
		copy(out[offset:], value)
		return out
	}
	negative := []byte{0xff, 0xff, 0xff, 0xff}
	huge := []byte{0xff, 0xff, 0xff, 0x7f}
	for _, tc := range []struct {
		name    string
		packet  string
		payload []byte
	}{
		{"SkillList passive flag", "SkillList", set(skills, 5, 2)},
		{"SkillList disabled byte flag", "SkillList", set(skills, 17, 2)},
		{"SkillList negative count", "SkillList", set(skills, 1, negative...)},
		{"SkillList huge count", "SkillList", set(skills, 1, huge...)},
		{"AcquireSkillList repeated level", "AcquireSkillList", set(acquire, 17, 3)},
		{"AcquireSkillList huge count", "AcquireSkillList", set(acquire, 5, huge...)},
		{"SpawnItem flag", "SpawnItem", set(spawn, 21, 2)},
		{"SpawnItem trailing field", "SpawnItem", set(spawn, 29, 1)},
		{"DropItem trailing field", "DropItem", set(drop, 33, 0)},
		{"SiegeAttackerList fixed field", "SiegeAttackerList", set(attackers, 5, 1)},
		{"SiegeAttackerList repeated count", "SiegeAttackerList", set(attackers, 21, 0)},
		{"SiegeAttackerList huge count", "SiegeAttackerList", set(attackers, 17, huge...)},
		{"SiegeAttackerList row fixed field", "SiegeAttackerList", set(attackers, 37, 1)},
		{"SiegeAttackerList row filler text", "SiegeAttackerList", set(attackers, 47, 'x', 0)},
		{"SiegeDefenderList huge count", "SiegeDefenderList", set(defenders, 17, huge...)},
		{"SiegeInfo flag", "SiegeInfo", set(info, 5, 2)},
		{"SiegeInfo trailing field", "SiegeInfo", set(info, len(info)-4, 1)},
		{"ExMultiPartyCommandChannelInfo fixed field", "ExMultiPartyCommandChannelInfo", set(channel, 5, 1)},
		{"ExMultiPartyCommandChannelInfo negative count", "ExMultiPartyCommandChannelInfo", set(channel, 13, negative...)},
		{"ExMultiPartyCommandChannelInfo huge count", "ExMultiPartyCommandChannelInfo", set(channel, 13, huge...)},
		{"RelationChanged flag", "RelationChanged", set(relation, 9, 2)},
		{"EtcStatusUpdate flag", "EtcStatusUpdate", set(etc, 9, 2)},
		{"ExAutoSoulShot flag", "ExAutoSoulShot", set(auto, 7, 2)},
		{"ExDuelEnd flag", "ExDuelEnd", set(duel, 3, 2)},
		{"AbnormalStatusUpdate huge count", "AbnormalStatusUpdate", set(abnormal, 1, 0xff, 0xff)},
		{"PartySpelled huge count", "PartySpelled", set(spelled, 9, huge...)},
		{"PartySpelled negative count", "PartySpelled", set(spelled, 9, negative...)},
		{"CreatureSay unterminated text", "CreatureSay", say[:len(say)-2]},
	} {
		if _, err := decoders()[tc.packet].decode(tc.payload); err == nil {
			t.Errorf("%s: % x decoded", tc.name, tc.payload)
		}
	}
}

// The smallest list rows bound how many a payload can claim to hold.
func TestBatchRowMinSizes(t *testing.T) {
	for _, tc := range []struct {
		name       string
		empty, one []byte
		min        int
	}{
		{"SkillListEntry", encoded(EncodeSkillList, SkillList{}), encoded(EncodeSkillList, SkillList{Skills: []SkillListEntry{{}}}), skillListRowSize},
		{"SiegeClan attacker", encoded(EncodeSiegeAttackerList, SiegeAttackerList{}), encoded(EncodeSiegeAttackerList, SiegeAttackerList{Attackers: []SiegeClan{{}}}), siegeAttackerMinSize},
		{"SiegeClan defender", encoded(EncodeSiegeDefenderList, SiegeDefenderList{}), encoded(EncodeSiegeDefenderList, SiegeDefenderList{Defenders: []SiegeDefender{{}}}), siegeDefenderMinSize},
		{"ChannelParty", encoded(EncodeExMultiPartyCommandChannelInfo, ExMultiPartyCommandChannelInfo{}), encoded(EncodeExMultiPartyCommandChannelInfo, ExMultiPartyCommandChannelInfo{Parties: []ChannelParty{{}}}), channelPartyMinSize},
		{"EffectIcon", encoded(EncodePartySpelled, PartySpelled{}), encoded(EncodePartySpelled, PartySpelled{Effects: []EffectIcon{{}}}), effectIconSize},
		{"SystemMessageParam", encoded(EncodeSystemMessage, SystemMessage{}), encoded(EncodeSystemMessage, SystemMessage{Params: []SystemMessageParam{{}}}), systemMessageParamMinSize},
	} {
		if got := len(tc.one) - len(tc.empty); got != tc.min {
			t.Errorf("%s: an empty row takes %d bytes, the decoder assumes %d", tc.name, got, tc.min)
		}
	}
}
