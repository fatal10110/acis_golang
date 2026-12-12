package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/multisell"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeMultiSellList is the wire opcode of MultiSellList, one page of a
// multisell window.
const OpcodeMultiSellList = opcode.GameServerMultiSellList

// FrameMultiSellList builds the page of list starting at entry index: the
// list id, the 1-based page number, whether it is the last page, the page
// size, then up to multisell.PageSize entries numbered from 1 across the
// whole list. An entry carries its stackable flag and its products and
// ingredients: item id (2 bytes), a product's body part, the item's type2
// (65535 for an item without a template), count and enchant level.
func FrameMultiSellList(list *multisell.List, index int) wire.Frame {
	size := len(list.Entries) - index
	finished := size <= multisell.PageSize
	if !finished {
		size = multisell.PageSize
	}
	w := newWriter()
	layout.EncodeMultiSellListHead(w, list.ID, int32(1+index/multisell.PageSize), finished, size)
	for i := index; i < index+size; i++ {
		e := list.Entries[i]
		layout.EncodeMultiSellEntryHead(w, int32(i+1), e.Stackable(), len(e.Products), len(e.Ingredients))
		for _, p := range e.Products {
			// A product without a template shows no body part and no type.
			row := layout.MultiSellProduct{ItemID: uint16(p.ItemID), SubCategory: 65535, Count: int32(p.Count), Enchant: uint16(p.EnchantLevel)}
			if tmpl := p.Template(); tmpl != nil {
				_, type2 := tmpl.Category()
				row.BodyPart, row.SubCategory = int32(tmpl.Slot), uint16(type2)
			}
			layout.EncodeMultiSellProduct(w, row)
		}
		for _, in := range e.Ingredients {
			row := layout.MultiSellIngredient{ItemID: uint16(in.ItemID), SubCategory: 65535, Count: int32(in.Count), Enchant: uint16(in.EnchantLevel)}
			if tmpl := in.Template(); tmpl != nil {
				_, type2 := tmpl.Category()
				row.SubCategory = uint16(type2)
			}
			layout.EncodeMultiSellIngredient(w, row)
		}
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
