package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeGMViewItemList is the wire opcode for a game master's view of an
// inventory.
const OpcodeGMViewItemList = opcode.GameServerGMViewItemList

// FrameGMViewItemList builds a game master's view of the inventory owner
// carries: owner's name and slot limit, then every item in items, worn ones
// marked equipped, in ItemList's item layout. An item whose template
// templates no longer holds (one a reload removed) is left out. On error no
// frame is returned and nothing needs releasing.
func FrameGMViewItemList(owner string, limit int, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	if err := writeGMViewItemList(w, owner, limit, items, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeGMViewItemList(w *wire.Writer, owner string, limit int, items []*item.Instance, templates *item.Table) error {
	if _, err := wire.Uint16Count(len(items)); err != nil {
		return err
	}
	countOffset := layout.EncodeGMViewItemListHead(w, owner, int32(limit))
	var listed int
	var row layout.ItemRow
	for _, raw := range items {
		it := raw.Snapshot()
		tmpl, ok := templates.Get(it.TemplateID)
		if !ok {
			continue
		}
		listed++
		worn := it.Location == item.LocationPaperdoll || it.Location == item.LocationPetEquip
		fillItemRow(&row, raw, &it, tmpl, worn)
		layout.EncodeItemRow(w, &row)
	}
	w.PatchUint16(countOffset, uint16(listed))
	return nil
}
