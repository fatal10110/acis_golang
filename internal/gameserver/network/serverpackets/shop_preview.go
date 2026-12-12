package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/buylist"
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeShopPreviewList is the wire opcode for a merchant's try-on
	// window.
	OpcodeShopPreviewList = opcode.GameServerShopPreviewList
	// OpcodeShopPreviewInfo is the wire opcode showing items tried on.
	OpcodeShopPreviewInfo = opcode.GameServerShopPreviewInfo
)

// FrameShopPreviewList builds the try-on window of list: every equipable
// product of a grade within expertise (the Expertise skill level), each
// priced wearPrice (WearPrice). A product whose template templates no longer
// holds (one a reload removed) is left out.
func FrameShopPreviewList(list buylist.List, currentMoney, expertise, wearPrice int, templates *item.Table) (wire.Frame, error) {
	shown := make([]*item.Template, 0, len(list.Products))
	for _, p := range list.Products {
		tmpl, ok := templates.Get(p.ItemID)
		if !ok {
			continue
		}
		if int(tmpl.Crystal) <= expertise && tmpl.Equipable() {
			shown = append(shown, tmpl)
		}
	}
	n, err := wire.Uint16Count(len(shown))
	if err != nil {
		return wire.Frame{}, err
	}
	w := newWriter()
	layout.EncodeShopPreviewListHead(w, int32(currentMoney), int32(list.ID), int(n))
	for _, tmpl := range shown {
		category, subCategory := tmpl.Category()
		// The slot is a 16-bit field: the higher slot bits do not fit.
		slot := uint16(tmpl.Slot)
		if category == item.CategoryMoneyOrEtcItem {
			slot = 0
		}
		layout.EncodePreviewItem(w, layout.PreviewItem{ItemID: tmpl.ID, SubCategory: uint16(subCategory), Slot: slot, Price: int32(wearPrice)})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FrameShopPreviewInfo builds the packet showing the items of items, the
// item id tried on at each paperdoll position, worn.
func FrameShopPreviewInfo(items [item.PaperdollSlots]int32) wire.Frame {
	w := newWriter()
	layout.EncodeShopPreviewInfo(w, layout.ShopPreviewInfo{Items: items})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
