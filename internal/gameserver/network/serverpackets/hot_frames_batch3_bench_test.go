package serverpackets

import (
	"strings"
	"testing"
)

// The benchmarks release every frame, so they measure the pooled path.

func benchPartyMember(id int32) PartyMember {
	return PartyMember{ObjectID: id, Name: "Fighter", CP: 80.5, MaxCP: 100, HP: 900.25, MaxHP: 1200, MP: 300, MaxMP: 500, Level: 40, ClassID: 88, Race: 1}
}

func benchPartyMembers(n int) []PartyMember {
	members := make([]PartyMember, n)
	for i := range members {
		members[i] = benchPartyMember(268435456 + int32(i))
	}
	return members
}

func BenchmarkFramePartySmallWindowUpdate(b *testing.B) {
	member := benchPartyMember(268435456)
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePartySmallWindowUpdate(member)
		frame.Release()
	}
}

func BenchmarkFramePartySmallWindowAll(b *testing.B) {
	others := benchPartyMembers(8)
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePartySmallWindowAll(268435456, 1, others)
		frame.Release()
	}
}

func BenchmarkFramePartyMemberPosition(b *testing.B) {
	members := make([]PartyMemberAt, 9)
	for i := range members {
		members[i] = PartyMemberAt{ObjectID: 268435456 + int32(i), X: -84318, Y: 244579, Z: -3730}
	}
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePartyMemberPosition(members)
		frame.Release()
	}
}

func BenchmarkFrameNpcHtmlMessage(b *testing.B) {
	html := "<html><body>" + strings.Repeat("Hello, adventurer.<br>", 40) + "</body></html>"
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameNpcHtmlMessage(268435456, html, 0)
		frame.Release()
	}
}

func BenchmarkFramesShowBoardPage(b *testing.B) {
	html := strings.Repeat("<tr><td>board row</td></tr>", 200)
	b.ReportAllocs()
	for b.Loop() {
		for _, frame := range FramesShowBoardPage(html) {
			frame.Release()
		}
	}
}

func BenchmarkFramePledgeShowMemberListAll(b *testing.B) {
	list := PledgeMemberList{ClanID: 1, PledgeName: "Clan", LeaderName: "Leader", AllyName: "Ally"}
	for i := range 40 {
		list.Members = append(list.Members, PledgeMemberListMember{Name: "Fighter", Level: 40, ClassID: 88, OnlineObjectID: int32(i)})
	}
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePledgeShowMemberListAll(list)
		frame.Release()
	}
}

func BenchmarkFramePledgeSkillList(b *testing.B) {
	skills := make([]SkillListEntry, 24)
	for i := range skills {
		skills[i] = SkillListEntry{ID: 370 + int32(i), Level: 1, Passive: true}
	}
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePledgeSkillList(skills)
		frame.Release()
	}
}
