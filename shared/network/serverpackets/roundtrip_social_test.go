package serverpackets

import (
	"bytes"
	"testing"

	"github.com/fatal10110/acis_golang/shared/commons/utf16"
)

// openEnded names the packets that carry no row count.
var openEnded = map[string]bool{"PledgeReceiveWarList": true}

var (
	partyVitals = PartyMemberVitals{
		ObjectID: 268435456, Name: "Fighter", CP: 80, MaxCP: 100, HP: 900, MaxHP: 1200,
		MP: 300, MaxMP: 500, Level: 40, ClassID: 88,
	}
	pledgeMember = PledgeMember{Name: "Fighter", Level: 40, ClassID: 88, Sex: 1, Race: 2, OnlineObjectID: 268435456}
	rosterHeader = PledgeRosterHeader{
		PledgeName: "Clan", LeaderName: "Leader", CrestID: 1, Level: 5, CastleID: 2, ClanHallID: 3,
		Rank: 4, Reputation: -6, Dissolving: true, AllyID: 7, AllyName: "Ally", AllyCrestID: 8, AtWar: true,
	}
	partyRoom  = PartyRoom{ID: 3, Title: "room", Location: 2, MinLevel: 20, MaxLevel: 40, Members: 2, MaxMembers: 9, LeaderName: "Leader"}
	roomMember = PartyRoomMember{ObjectID: 5, Name: "Fighter", ClassID: 88, Level: 40, Location: 2, Status: 1}
)

func init() {
	roundTrips = append(roundTrips,
		trip("AskJoinParty", AskJoinParty{Requester: "Fighter", Loot: 2}, EncodeAskJoinParty, DecodeAskJoinParty),
		trip("JoinParty", JoinParty{Response: 1}, EncodeJoinParty, DecodeJoinParty),
		trip("PartySmallWindowAll", PartySmallWindowAll{LeaderID: 5, Loot: 1, Members: []PartyWindowMember{{PartyMemberVitals: partyVitals, Race: 2}, {}}}, EncodePartySmallWindowAll, DecodePartySmallWindowAll),
		trip("PartySmallWindowAdd", PartySmallWindowAdd{LeaderID: 5, Loot: 1, Member: partyVitals}, EncodePartySmallWindowAdd, DecodePartySmallWindowAdd),
		trip("PartySmallWindowDelete", PartySmallWindowDelete{ObjectID: 5, Name: "Fighter"}, EncodePartySmallWindowDelete, DecodePartySmallWindowDelete),
		bare("PartySmallWindowDeleteAll", EncodePartySmallWindowDeleteAll, DecodePartySmallWindowDeleteAll),
		trip("PartySmallWindowUpdate", PartySmallWindowUpdate{Member: partyVitals}, EncodePartySmallWindowUpdate, DecodePartySmallWindowUpdate),
		trip("PartyMemberPosition", PartyMemberPosition{Members: []PartyMemberAt{{ObjectID: 5, X: -84318, Y: 244579, Z: -3730}, {ObjectID: 6}}}, EncodePartyMemberPosition, DecodePartyMemberPosition),
		trip("ExAskJoinMPCC", ExAskJoinMPCC{Requester: "Fighter"}, EncodeExAskJoinMPCC, DecodeExAskJoinMPCC),
		bare("ExOpenMPCC", EncodeExOpenMPCC, DecodeExOpenMPCC),
		bare("ExCloseMPCC", EncodeExCloseMPCC, DecodeExCloseMPCC),
		trip("ExMPCCPartyInfoUpdate", ExMPCCPartyInfoUpdate{LeaderName: "Leader", LeaderID: 5, Members: 9, Added: true}, EncodeExMPCCPartyInfoUpdate, DecodeExMPCCPartyInfoUpdate),
		trip("ExMPCCShowPartyMemberInfo", ExMPCCShowPartyMemberInfo{Members: []PartyChannelMember{{Name: "Fighter", ObjectID: 5, ClassID: 88}}}, EncodeExMPCCShowPartyMemberInfo, DecodeExMPCCShowPartyMemberInfo),

		trip("PledgeShowInfoUpdate", PledgeShowInfoUpdate{ClanID: 9, CrestID: 1, Level: 5, CastleID: 2, ClanHallID: 3, Rank: 4, Reputation: -6, Dissolving: true, AllyID: 7, AllyName: "Ally", AllyCrestID: 8, AtWar: true}, EncodePledgeShowInfoUpdate, DecodePledgeShowInfoUpdate),
		trip("PledgeShowMemberListDelete", PledgeShowMemberListDelete{Name: "Fighter"}, EncodePledgeShowMemberListDelete, DecodePledgeShowMemberListDelete),
		bare("PledgeShowMemberListDeleteAll", EncodePledgeShowMemberListDeleteAll, DecodePledgeShowMemberListDeleteAll),
		trip("PledgeInfo", PledgeInfo{ClanID: 9, Name: "Clan", AllyName: "Ally"}, EncodePledgeInfo, DecodePledgeInfo),
		trip("PledgeStatusChanged", PledgeStatusChanged{LeaderID: 5, ClanID: 9, CrestID: 1, AllyID: 7, AllyCrestID: 8}, EncodePledgeStatusChanged, DecodePledgeStatusChanged),
		trip("AskJoinPledge", AskJoinPledge{RequesterID: 5, PledgeName: "Clan"}, EncodeAskJoinPledge, DecodeAskJoinPledge),
		trip("JoinPledge", JoinPledge{ClanID: 9}, EncodeJoinPledge, DecodeJoinPledge),
		trip("ManagePledgePower", ManagePledgePower{Rank: 2, Action: 1, Privs: 0x7ffffe}, EncodeManagePledgePower, DecodeManagePledgePower),
		trip("PledgePowerGradeList", PledgePowerGradeList{Counts: [PledgePowerGrades]int32{1, 2, 3, 4, 5, 6, 7, 8, 9}}, EncodePledgePowerGradeList, DecodePledgePowerGradeList),
		trip("PledgeReceivePowerInfo", PledgeReceivePowerInfo{PowerGrade: 2, Name: "Fighter", Privs: 6}, EncodePledgeReceivePowerInfo, DecodePledgeReceivePowerInfo),
		trip("PledgeReceiveMemberInfo", PledgeReceiveMemberInfo{PledgeType: 100, Name: "Fighter", Title: "title", PowerGrade: 3, PledgeName: "Guard", Mentor: "Mentor"}, EncodePledgeReceiveMemberInfo, DecodePledgeReceiveMemberInfo),
		trip("PledgeShowMemberListAll", PledgeShowMemberListAll{ClanID: 9, PledgeType: 100, PledgeRosterHeader: rosterHeader, Members: []PledgeRosterRow{{PledgeMember: pledgeMember, HasSponsor: true}, {}}}, EncodePledgeShowMemberListAll, DecodePledgeShowMemberListAll),
		trip("PledgeShowMemberListAll", PledgeShowMemberListAll{ClanID: 9}, EncodePledgeShowMemberListAll, DecodePledgeShowMemberListAll),
		trip("PledgeShowMemberListAdd", PledgeShowMemberListAdd{PledgeMember: pledgeMember, PledgeType: -1}, EncodePledgeShowMemberListAdd, DecodePledgeShowMemberListAdd),
		trip("PledgeShowMemberListUpdate", PledgeShowMemberListUpdate{PledgeMember: pledgeMember, PledgeType: 100, HasSponsor: true}, EncodePledgeShowMemberListUpdate, DecodePledgeShowMemberListUpdate),
		trip("GMViewPledgeInfo", GMViewPledgeInfo{Player: "Target", ClanID: 9, PledgeRosterHeader: rosterHeader, Members: []PledgeRosterRow{{PledgeMember: pledgeMember, HasSponsor: true}}}, EncodeGMViewPledgeInfo, DecodeGMViewPledgeInfo),
		trip("PledgeReceiveWarList", PledgeReceiveWarList{Tab: 1, Page: 1, Count: 1, Clans: []string{"One", "Two"}}, EncodePledgeReceiveWarList, DecodePledgeReceiveWarList),
		trip("PledgeReceiveSubPledgeCreated", PledgeReceiveSubPledgeCreated{PledgeType: 100, Name: "Guard", LeaderName: "Captain"}, EncodePledgeReceiveSubPledgeCreated, DecodePledgeReceiveSubPledgeCreated),
		trip("PledgeCrest", PledgeCrest{CrestID: 1, Data: []byte{1, 2, 3}}, EncodePledgeCrest, DecodePledgeCrest),
		trip("AllyCrest", AllyCrest{CrestID: 1}, EncodeAllyCrest, DecodeAllyCrest),
		trip("ExPledgeCrestLarge", ExPledgeCrestLarge{CrestID: 1, Data: []byte{4, 5}}, EncodeExPledgeCrestLarge, DecodeExPledgeCrestLarge),
		trip("PledgeSkillList", PledgeSkillList{Skills: []PledgeSkill{{ID: 370, Level: 3}}}, EncodePledgeSkillList, DecodePledgeSkillList),
		trip("PledgeSkillListAdd", PledgeSkillListAdd{ID: 370, Level: 3}, EncodePledgeSkillListAdd, DecodePledgeSkillListAdd),

		trip("NpcHtmlMessage", NpcHtmlMessage{ObjectID: 5, HTML: "<html>\U0001F600</html>", ItemID: 57}, EncodeNpcHtmlMessage, DecodeNpcHtmlMessage),
		trip("PartyMatchList", PartyMatchList{Rooms: []PartyRoom{partyRoom, {}}}, EncodePartyMatchList, DecodePartyMatchList),
		trip("PartyMatchDetail", PartyMatchDetail{ID: 3, MaxMembers: 9, MinLevel: 20, MaxLevel: 40, Loot: 1, Location: 2, Title: "room"}, EncodePartyMatchDetail, DecodePartyMatchDetail),
		trip("ExPartyRoomMember", ExPartyRoomMember{Mode: 1, Members: []PartyRoomMember{roomMember, {}}}, EncodeExPartyRoomMember, DecodeExPartyRoomMember),
		trip("ExManagePartyRoomMember", ExManagePartyRoomMember{Mode: 2, Member: roomMember}, EncodeExManagePartyRoomMember, DecodeExManagePartyRoomMember),
		bare("ExClosePartyRoom", EncodeExClosePartyRoom, DecodeExClosePartyRoom),
		trip("ExAskJoinPartyRoom", ExAskJoinPartyRoom{Requester: "Fighter"}, EncodeExAskJoinPartyRoom, DecodeExAskJoinPartyRoom),
		trip("ExListPartyMatchingWaitingRoom", ExListPartyMatchingWaitingRoom{Mode: 1, Players: []WaitingPlayer{{Name: "Fighter", ClassID: 88, Level: 40}}}, EncodeExListPartyMatchingWaitingRoom, DecodeExListPartyMatchingWaitingRoom),
		// The second part of a page cut inside a surrogate pair.
		trip("ShowBoard", ShowBoard{Content: []uint16{'1', '0', '2', '\b', 0xde00, 'a'}}, EncodeShowBoard, DecodeShowBoard),
	)
}

func TestShowBoardTextWritesTheSamePayload(t *testing.T) {
	const content = "101\b<html>\U0001F600</html>"
	units := encoded(EncodeShowBoard, ShowBoard{Content: utf16.Units(content)})
	if text := encoded(EncodeShowBoardText, content); !bytes.Equal(text, units) {
		t.Fatalf("EncodeShowBoardText = % x, want % x", text, units)
	}
}

// TestSocialDecodersRefuseWhatNoEncoderWrites changes one field of a payload
// to a value its encoder never puts there.
func TestSocialDecodersRefuseWhatNoEncoderWrites(t *testing.T) {
	// Payloads with empty strings, so every offset is fixed.
	all := encoded(EncodePartySmallWindowAll, PartySmallWindowAll{Members: []PartyWindowMember{{}}})
	add := encoded(EncodePartySmallWindowAdd, PartySmallWindowAdd{})
	position := encoded(EncodePartyMemberPosition, PartyMemberPosition{})
	channel := encoded(EncodeExMPCCShowPartyMemberInfo, ExMPCCShowPartyMemberInfo{})
	update := encoded(EncodeExMPCCPartyInfoUpdate, ExMPCCPartyInfoUpdate{})
	info := encoded(EncodePledgeShowInfoUpdate, PledgeShowInfoUpdate{})
	status := encoded(EncodePledgeStatusChanged, PledgeStatusChanged{})
	grades := encoded(EncodePledgePowerGradeList, PledgePowerGradeList{})
	roster := encoded(EncodePledgeShowMemberListAll, PledgeShowMemberListAll{Members: []PledgeRosterRow{{}}})
	gm := encoded(EncodeGMViewPledgeInfo, GMViewPledgeInfo{})
	war := encoded(EncodePledgeReceiveWarList, PledgeReceiveWarList{Tab: 1, Page: 2, Clans: []string{""}})
	sub := encoded(EncodePledgeReceiveSubPledgeCreated, PledgeReceiveSubPledgeCreated{})
	crest := encoded(EncodePledgeCrest, PledgeCrest{Data: []byte{1}})
	large := encoded(EncodeExPledgeCrestLarge, ExPledgeCrestLarge{})
	skills := encoded(EncodePledgeSkillList, PledgeSkillList{})
	matches := encoded(EncodePartyMatchList, PartyMatchList{Rooms: []PartyRoom{{}}})
	members := encoded(EncodeExPartyRoomMember, ExPartyRoomMember{})
	waiting := encoded(EncodeExListPartyMatchingWaitingRoom, ExListPartyMatchingWaitingRoom{})
	board := encoded(EncodeShowBoard, ShowBoard{})

	set := func(payload []byte, offset int, value ...byte) []byte {
		out := bytes.Clone(payload)
		copy(out[offset:], value)
		return out
	}
	huge := []byte{0xff, 0xff, 0xff, 0x7f}
	for _, tc := range []struct {
		name    string
		packet  string
		payload []byte
	}{
		{"party window huge count", "PartySmallWindowAll", set(all, 9, huge...)},
		{"party window row fixed field", "PartySmallWindowAll", set(all, len(all)-8, 1)},
		{"party add first fixed field", "PartySmallWindowAdd", set(add, len(add)-8, 1)},
		{"party add second fixed field", "PartySmallWindowAdd", set(add, len(add)-4, 1)},
		{"positions huge count", "PartyMemberPosition", set(position, 1, huge...)},
		{"channel members huge count", "ExMPCCShowPartyMemberInfo", set(channel, 3, huge...)},
		{"channel update flag", "ExMPCCPartyInfoUpdate", set(update, len(update)-4, 2)},
		{"clan header dissolving", "PledgeShowInfoUpdate", set(info, 29, 1)},
		{"clan header fixed field", "PledgeShowInfoUpdate", set(info, 33, 1)},
		{"clan status fixed field", "PledgeStatusChanged", set(status, len(status)-4, 1)},
		{"grade count", "PledgePowerGradeList", set(grades, 3, 8)},
		{"grade rank", "PledgePowerGradeList", set(grades, 7, 2)},
		{"roster flag", "PledgeShowMemberListAll", set(roster, 1, 1)},
		{"roster dissolving", "PledgeShowMemberListAll", set(roster, 41, 1)},
		{"roster huge count", "PledgeShowMemberListAll", set(roster, len(roster)-30, huge...)},
		{"roster row flag", "PledgeShowMemberListAll", set(roster, len(roster)-4, 2)},
		{"gm view fixed field", "GMViewPledgeInfo", set(gm, 7, 1)},
		{"war row tab", "PledgeReceiveWarList", set(war, len(war)-8, 2)},
		{"war row page", "PledgeReceiveWarList", set(war, len(war)-4, 1)},
		{"sub-unit fixed field", "PledgeReceiveSubPledgeCreated", set(sub, 3, 0)},
		{"crest length past the payload", "PledgeCrest", set(crest, 5, 2)},
		{"crest huge length", "PledgeCrest", set(crest, 5, huge...)},
		{"large crest fixed field", "ExPledgeCrestLarge", set(large, 3, 1)},
		{"skills huge count", "PledgeSkillList", set(skills, 3, huge...)},
		{"room list flag", "PartyMatchList", set(matches, 1, 0)},
		{"room list huge count", "PartyMatchList", set(matches, 5, huge...)},
		{"room members huge count", "ExPartyRoomMember", set(members, 7, huge...)},
		{"waiting list huge count", "ExListPartyMatchingWaitingRoom", set(waiting, 7, huge...)},
		{"board fixed byte", "ShowBoard", set(board, 1, 0)},
		{"board tab link", "ShowBoard", set(board, 2, 'x')},
	} {
		if _, err := decoders()[tc.packet].decode(tc.payload); err == nil {
			t.Errorf("%s: % x decoded", tc.name, tc.payload)
		}
	}
}

// The smallest list rows bound how many a payload can claim to hold.
func TestSocialRowMinSizes(t *testing.T) {
	for _, tc := range []struct {
		name       string
		empty, one []byte
		min        int
	}{
		{"PartyWindowMember", encoded(EncodePartySmallWindowAll, PartySmallWindowAll{}), encoded(EncodePartySmallWindowAll, PartySmallWindowAll{Members: []PartyWindowMember{{}}}), partyWindowMemberMinSize},
		{"PartyMemberAt", encoded(EncodePartyMemberPosition, PartyMemberPosition{}), encoded(EncodePartyMemberPosition, PartyMemberPosition{Members: []PartyMemberAt{{}}}), partyMemberAtSize},
		{"PartyChannelMember", encoded(EncodeExMPCCShowPartyMemberInfo, ExMPCCShowPartyMemberInfo{}), encoded(EncodeExMPCCShowPartyMemberInfo, ExMPCCShowPartyMemberInfo{Members: []PartyChannelMember{{}}}), partyChannelMemberMinSize},
		{"PledgeRosterRow", encoded(EncodePledgeShowMemberListAll, PledgeShowMemberListAll{}), encoded(EncodePledgeShowMemberListAll, PledgeShowMemberListAll{Members: []PledgeRosterRow{{}}}), pledgeRosterRowMinSize},
		{"PledgeSkill", encoded(EncodePledgeSkillList, PledgeSkillList{}), encoded(EncodePledgeSkillList, PledgeSkillList{Skills: []PledgeSkill{{}}}), pledgeSkillSize},
		{"PartyRoom", encoded(EncodePartyMatchList, PartyMatchList{}), encoded(EncodePartyMatchList, PartyMatchList{Rooms: []PartyRoom{{}}}), partyRoomMinSize},
		{"PartyRoomMember", encoded(EncodeExPartyRoomMember, ExPartyRoomMember{}), encoded(EncodeExPartyRoomMember, ExPartyRoomMember{Members: []PartyRoomMember{{}}}), partyRoomMemberMinSize},
		{"WaitingPlayer", encoded(EncodeExListPartyMatchingWaitingRoom, ExListPartyMatchingWaitingRoom{}), encoded(EncodeExListPartyMatchingWaitingRoom, ExListPartyMatchingWaitingRoom{Players: []WaitingPlayer{{}}}), waitingPlayerMinSize},
	} {
		if got := len(tc.one) - len(tc.empty); got != tc.min {
			t.Errorf("%s: an empty row takes %d bytes, the decoder assumes %d", tc.name, got, tc.min)
		}
	}
}
