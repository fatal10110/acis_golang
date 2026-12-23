package gameservertest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// InventoryEntry is one InventoryUpdate entry: the change it reports and the
// attributes of the item as the entry names them.
type InventoryEntry struct {
	State        uint16
	ObjectID     int32
	CustomType1  uint16
	Enchant      uint16
	CustomType2  uint16
	Augmentation int32
}

// InventoryEntries are the InventoryUpdate entries for items of templateID
// among frames, in the order sent.
func InventoryEntries(tb testing.TB, frames [][]byte, templateID int32) []InventoryEntry {
	tb.Helper()
	var out []InventoryEntry
	for _, f := range frames {
		if f[0] != serverpackets.OpcodeInventoryUpdate {
			continue
		}
		r := wire.NewReader(f[1:])
		for range r.ReadUint16() {
			var e InventoryEntry
			e.State = r.ReadUint16()
			r.ReadUint16() // item category
			e.ObjectID = r.ReadInt32()
			id := r.ReadInt32()
			r.ReadInt32()  // count
			r.ReadUint16() // sub-category
			e.CustomType1 = r.ReadUint16()
			r.ReadUint16() // equipped
			r.ReadInt32()  // paperdoll slot
			e.Enchant = r.ReadUint16()
			e.CustomType2 = r.ReadUint16()
			e.Augmentation = r.ReadInt32()
			r.ReadInt32() // mana left
			if id == templateID {
				out = append(out, e)
			}
		}
		if err := r.Err(); err != nil {
			tb.Fatalf("read InventoryUpdate: %v", err)
		}
	}
	return out
}
