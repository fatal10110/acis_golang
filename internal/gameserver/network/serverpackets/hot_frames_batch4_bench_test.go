package serverpackets

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/location"
)

// The benchmarks release every frame, so they measure the pooled path.

var (
	benchDeck   = location.Location{X: 10, Y: -100, Z: -40}
	benchWater  = location.Location{X: -84318, Y: 244579, Z: -3730}
	benchObject = int32(268435456)
)

func BenchmarkFrameGetOnVehicle(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameGetOnVehicle(benchObject, 7, benchDeck)
		frame.Release()
	}
}

func BenchmarkFrameMoveToLocationInVehicle(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameMoveToLocationInVehicle(benchObject, 7, benchDeck, benchDeck)
		frame.Release()
	}
}

func BenchmarkFrameStopMoveInVehicle(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameStopMoveInVehicle(benchObject, 7, benchDeck, 32768)
		frame.Release()
	}
}

func BenchmarkFrameOnVehicleCheckLocation(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameOnVehicleCheckLocation(benchObject, benchWater, 32768)
		frame.Release()
	}
}

func BenchmarkFrameVehicleDeparture(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameVehicleDeparture(benchObject, 150, 800, benchWater)
		frame.Release()
	}
}

func BenchmarkFrameExFishingHpRegen(b *testing.B) {
	gauge := FishingHPRegen{Time: 20, HP: 900, Mode: 1, GoodUse: 1, Anim: 2, Penalty: 5, Deceptive: 1}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameExFishingHpRegen(benchObject, gauge)
		frame.Release()
	}
}

func BenchmarkFrameExOlympiadUserInfo(b *testing.B) {
	user := OlympiadUserInfo{Side: 1, ObjectID: benchObject, Name: "Fighter", ClassID: 88, HP: 900.25, MaxHP: 1200, CP: 80.5, MaxCP: 100}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameExOlympiadUserInfo(user)
		frame.Release()
	}
}

func BenchmarkFrameExOlympiadSpelledInfo(b *testing.B) {
	effects := make([]AbnormalStatusEffect, 20)
	for i := range effects {
		effects[i] = AbnormalStatusEffect{SkillID: int32(1040 + i), Level: 3, DurationMillis: 1_200_000}
	}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameExOlympiadSpelledInfo(benchObject, effects)
		frame.Release()
	}
}

func BenchmarkFrameFriendList(b *testing.B) {
	friends := make([]FriendListEntry, 30)
	for i := range friends {
		friends[i] = FriendListEntry{ObjectID: benchObject + int32(i), Name: "Fighter", Online: i%2 == 0}
	}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameFriendList(friends)
		frame.Release()
	}
}

func BenchmarkFrameQuestList(b *testing.B) {
	quests := make([]QuestListEntry, 25)
	for i := range quests {
		quests[i] = QuestListEntry{QuestID: int32(300 + i), Flags: 3}
	}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameQuestList(quests)
		frame.Release()
	}
}
