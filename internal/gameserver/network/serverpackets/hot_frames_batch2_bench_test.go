package serverpackets

import "testing"

// The benchmarks release every frame, so they measure the pooled path a
// broadcast takes.

type benchGround struct{}

func (benchGround) ObjectID() int32           { return 268435500 }
func (benchGround) ItemID() int32             { return 57 }
func (benchGround) Count() int                { return 1000 }
func (benchGround) Stackable() bool           { return true }
func (benchGround) Position() (int, int, int) { return -84318, 244579, -3730 }

func BenchmarkFrameCreatureSay(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameCreatureSay(268435456, 0, "Fighter", "hello world")
		frame.Release()
	}
}

func BenchmarkFrameSystemMessageNumber(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameSystemMessageNumber(1, 25)
		frame.Release()
	}
}

func BenchmarkFrameSystemMessageParams(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameSystemMessageParams(1, TextParam("Fighter"), ItemNameParam(57), NumberParam(3))
		frame.Release()
	}
}

func BenchmarkFrameSystemMessageStringItemName(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameSystemMessageStringItemName(1, "Fighter", 57)
		frame.Release()
	}
}

func BenchmarkFrameRelationChanged(b *testing.B) {
	info := RelationChangedInfo{ObjectID: 268435456, Relation: 0x20, IsAutoAttackable: true, Karma: 5, PvPFlag: 1}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameRelationChanged(info)
		frame.Release()
	}
}

func BenchmarkFrameEtcStatusUpdate(b *testing.B) {
	status := EtcStatus{Charges: 2, WeightPenalty: 1, Blocked: true, DeathPenaltyLevel: 3}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameEtcStatusUpdate(status)
		frame.Release()
	}
}

func benchEffects() []AbnormalStatusEffect {
	return []AbnormalStatusEffect{
		{SkillID: 1204, Level: 2, DurationMillis: 1200000},
		{SkillID: 1068, Level: 3, DurationMillis: 600000},
		{SkillID: 1040, Level: 3, DurationMillis: -1},
		{SkillID: 11, Level: 1, DurationMillis: -1, Toggle: true},
	}
}

func BenchmarkFrameAbnormalStatusUpdate(b *testing.B) {
	effects := benchEffects()
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameAbnormalStatusUpdate(effects)
		frame.Release()
	}
}

func BenchmarkFramePartySpelled(b *testing.B) {
	effects := benchEffects()
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePartySpelled(PartySpelledPlayer, 268435456, effects)
		frame.Release()
	}
}

func BenchmarkFrameSkillList(b *testing.B) {
	skills := []SkillListEntry{{ID: 1204, Level: 2}, {ID: 1068, Level: 3}, {ID: 3, Level: 1, Passive: true}, {ID: 239, Level: 1, Disabled: true}}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameSkillList(skills)
		frame.Release()
	}
}

func BenchmarkFrameDropItem(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameDropItem(benchGround{}, 268435456)
		frame.Release()
	}
}

func BenchmarkFrameExUseSharedGroupItem(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameExUseSharedGroupItem(728, 1, 30000, 60000)
		frame.Release()
	}
}

func BenchmarkFrameExDuelUpdateUserInfo(b *testing.B) {
	user := DuelUserInfo{Name: "Fighter", ObjectID: 268435456, ClassID: 3, Level: 40, HP: 1200, MaxHP: 2000, MP: 300, MaxMP: 800, CP: 100, MaxCP: 500}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameExDuelUpdateUserInfo(user)
		frame.Release()
	}
}
