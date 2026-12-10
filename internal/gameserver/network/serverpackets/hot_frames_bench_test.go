package serverpackets

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/location"
)

// The benchmarks release every frame, so they measure the pooled path a
// broadcast takes.

func BenchmarkFrameMoveToLocation(b *testing.B) {
	destination := location.Location{X: -84318, Y: 244579, Z: -3730}
	origin := location.Location{X: -84218, Y: 244479, Z: -3730}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameMoveToLocation(268435456, destination, origin)
		frame.Release()
	}
}

func BenchmarkFrameStatusUpdate(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameStatusUpdate(268435456, []StatusAttribute{
			{Type: StatusCurrentHP, Value: 1200},
			{Type: StatusMaxHP, Value: 2000},
			{Type: StatusCurrentMP, Value: 300},
			{Type: StatusMaxMP, Value: 800},
		})
		frame.Release()
	}
}

func BenchmarkFrameMagicSkillUse(b *testing.B) {
	caster := SkillCastObject{ObjectID: 268435456, Location: location.Location{X: -84318, Y: 244579, Z: -3730}}
	target := SkillCastObject{ObjectID: 268435457, Location: location.Location{X: -84218, Y: 244479, Z: -3730}}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameMagicSkillUse(caster, target, 1177, 3, 4000, 6000, true)
		frame.Release()
	}
}

func BenchmarkFrameCharSelectInfo(b *testing.B) {
	slots := []CharacterSlot{{Name: "Fighter", ObjectID: 1, LastAccess: 1}, {Name: "Mystic", ObjectID: 2, LastAccess: 2}}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameCharSelectInfo("account", 7, slots, -1)
		frame.Release()
	}
}
