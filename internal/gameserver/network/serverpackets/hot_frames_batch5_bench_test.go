package serverpackets

import "testing"

// The benchmarks release every frame, so they measure the pooled path.

var benchPet = PetInfoSnapshot{
	SummonType: 2, ObjectID: 268435456, TemplateID: 12077, X: -84318, Y: 244579, Z: -3730,
	PAtkSpd: 278, MAtkSpd: 333, RunSpd: 160, WalkSpd: 80, MoveMultiplier: 1.1, AtkSpdMultiplier: 1,
	CollisionRadius: 13, CollisionHeight: 12, Name: "Wolfie", Title: "Owner",
	CurFed: 300, MaxFed: 420, CurHP: 500, MaxHP: 600, CurMP: 100, MaxMP: 120, Level: 20,
	Exp: 1 << 34, ExpForThisLevel: 1 << 33, ExpForNextLevel: 1 << 35,
}

func BenchmarkFramePetInfo(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePetInfo(benchPet)
		frame.Release()
	}
}

func BenchmarkFramePetStatusUpdate(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePetStatusUpdate(benchPet)
		frame.Release()
	}
}

func BenchmarkFrameSocialAction(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameSocialAction(benchObject, 3)
		frame.Release()
	}
}

func BenchmarkFrameNpcSay(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameNpcSay(benchObject, 30048, SayTypeAll, "Welcome to the village.")
		frame.Release()
	}
}

func BenchmarkFramePlaySound(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FramePlaySound("ItemSound.quest_accept")
		frame.Release()
	}
}

func BenchmarkFrameShortCutRegister(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameShortCutRegister(Shortcut{Type: ShortcutSkill, Slot: 2, Page: 1, ID: 1177, Level: 3, CharacterType: 1})
		frame.Release()
	}
}

func BenchmarkFrameShortCutInit(b *testing.B) {
	bar := []Shortcut{
		{Type: ShortcutItem, Slot: 0, ID: 268435456, CharacterType: 1, SharedReuseGroup: -1},
		{Type: ShortcutSkill, Slot: 1, ID: 1177, Level: 3, CharacterType: 1},
		{Type: ShortcutAction, Slot: 2, ID: 2, CharacterType: 1},
		{Type: ShortcutMacro, Slot: 3, Page: 1, ID: 1000, CharacterType: 1},
	}
	b.ReportAllocs()
	for b.Loop() {
		frame := FrameShortCutInit(bar)
		frame.Release()
	}
}
