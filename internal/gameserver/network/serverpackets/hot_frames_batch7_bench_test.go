package serverpackets

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The actor benchmarks use a character wearing a weapon, an attack of three
// hits and a pet inventory of 20 changes.

func benchEquipped() []*item.Instance {
	return []*item.Instance{{ObjectID: 268435456, TemplateID: benchTemplateID, Count: 1, Location: item.LocationPaperdoll, LocationData: rhandPaperdollIndex, ManaLeft: -1}}
}

func benchPacket(b *testing.B, build func() wire.Frame) {
	b.ReportAllocs()
	for b.Loop() {
		frame := build()
		frame.Release()
	}
}

func BenchmarkFrameUserInfo(b *testing.B) {
	s := UserInfoSnapshot{Player: playerinfo.User{Body: benchBody(), Level: 40}, Items: benchEquipped()}
	benchPacket(b, func() wire.Frame { return FrameUserInfo(s) })
}

func BenchmarkFrameCharInfo(b *testing.B) {
	s := CharInfoSnapshot{Player: playerinfo.Char{Body: benchBody()}, Items: benchEquipped()}
	benchPacket(b, func() wire.Frame { return FrameCharInfo(s) })
}

func BenchmarkFrameNPCInfo(b *testing.B) {
	s := NPCInfoSnapshot{ObjectID: 7, TemplateID: 20001, Attackable: true, X: 1, Y: 2, Z: 3, RunSpd: 120, WalkSpd: 80, Name: "Gremlin", Title: "Lv 1"}
	benchPacket(b, func() wire.Frame { return FrameNPCInfo(s) })
}

func BenchmarkFrameAttack(b *testing.B) {
	s := AttackSnapshot{AttackerID: 7, X: 1, Y: 2, Z: 3, Hits: []AttackHit{{TargetID: 8, Damage: 100}, {TargetID: 9, Damage: 50}, {TargetID: 10, Damage: 25}}}
	benchPacket(b, func() wire.Frame { return FrameAttack(s) })
}

func BenchmarkFramePetInventoryUpdate(b *testing.B) {
	updates := make([]itemcontainer.Update, 20)
	for i := range updates {
		updates[i] = itemcontainer.NewUpdate(benchInventory[i].Snapshot(), itemcontainer.UpdateModified)
	}
	benchFrame(b, func() (wire.Frame, error) { return FramePetInventoryUpdate(updates, benchTemplates) })
}

func benchBody() playerinfo.Body {
	return playerinfo.Body{ObjectID: 7, Name: "Fighter", Title: "Title", CubicIDs: []int{1, 3}}
}
