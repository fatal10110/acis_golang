package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	previewItemSize = 12
	// shopPreviewHeader is the fixed field that opens a ShopPreviewList, the
	// bytes c0 13 00 00.
	shopPreviewHeader = 0x13c0
)

// PreviewItem is one item a merchant lets the player try on: its item id,
// subcategory, the low 16 bits of the body part it fits and the try-on price.
type PreviewItem struct {
	ItemID      int32
	SubCategory uint16
	Slot        uint16
	Price       int32
}

// EncodePreviewItem writes one ShopPreviewList row.
func EncodePreviewItem(w *wire.Writer, it PreviewItem) {
	w.WriteInt32(it.ItemID)
	w.WriteUint16(it.SubCategory)
	w.WriteUint16(it.Slot)
	w.WriteInt32(it.Price)
}

// ShopPreviewList is a merchant's try-on window: the player's adena, the list
// id and the items.
type ShopPreviewList struct {
	Money  int32
	ListID int32
	Items  []PreviewItem
}

// EncodeShopPreviewList writes a ShopPreviewList payload.
func EncodeShopPreviewList(w *wire.Writer, p ShopPreviewList) {
	EncodeShopPreviewListHead(w, p.Money, p.ListID, len(p.Items))
	for _, it := range p.Items {
		EncodePreviewItem(w, it)
	}
}

// EncodeShopPreviewListHead writes a ShopPreviewList up to its rows, which the
// sender then writes with EncodePreviewItem.
func EncodeShopPreviewListHead(w *wire.Writer, money, listID int32, rows int) {
	w.WriteUint8(opcode.GameServerShopPreviewList)
	w.WriteInt32(shopPreviewHeader)
	w.WriteInt32(money)
	w.WriteInt32(listID)
	w.WriteUint16(uint16(rows))
}

// DecodeShopPreviewList parses a ShopPreviewList payload.
func DecodeShopPreviewList(payload []byte) (ShopPreviewList, error) {
	r := newReader("ShopPreviewList", opcode.GameServerShopPreviewList, payload)
	r.fixed(shopPreviewHeader)
	p := ShopPreviewList{Money: r.ReadInt32(), ListID: r.ReadInt32()}
	p.Items = rows16(&r, previewItemSize, func() PreviewItem {
		return PreviewItem{ItemID: r.ReadInt32(), SubCategory: r.ReadUint16(), Slot: r.ReadUint16(), Price: r.ReadInt32()}
	})
	return decoded(&r, p)
}

// previewInfoOrder is the paperdoll position each ShopPreviewInfo field
// shows, in wire order.
var previewInfoOrder = [item.PaperdollSlots]int{2, 1, 3, 5, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 0}

// ShopPreviewInfo shows items tried on as worn: the item id at each paperdoll
// position, 0 for none.
type ShopPreviewInfo struct {
	Items [item.PaperdollSlots]int32
}

// EncodeShopPreviewInfo writes a ShopPreviewInfo payload.
func EncodeShopPreviewInfo(w *wire.Writer, p ShopPreviewInfo) {
	w.WriteUint8(opcode.GameServerShopPreviewInfo)
	w.WriteInt32(item.PaperdollSlots)
	for _, slot := range previewInfoOrder {
		w.WriteInt32(p.Items[slot])
	}
}

// DecodeShopPreviewInfo parses a ShopPreviewInfo payload.
func DecodeShopPreviewInfo(payload []byte) (ShopPreviewInfo, error) {
	r := newReader("ShopPreviewInfo", opcode.GameServerShopPreviewInfo, payload)
	r.fixed(item.PaperdollSlots)
	var p ShopPreviewInfo
	for _, slot := range previewInfoOrder {
		p.Items[slot] = r.ReadInt32()
	}
	return decoded(&r, p)
}
