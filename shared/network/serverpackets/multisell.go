package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/multisell"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The wire sizes of an entry with no products or ingredients, of one product
// and of one ingredient.
const (
	multiSellEntryMinSize   = 17
	multiSellProductSize    = 22
	multiSellIngredientSize = 18
)

// MultiSellProduct is one item an exchange gives: its item id, body part,
// subcategory (65535 for an item without a template), count and enchant
// level.
type MultiSellProduct struct {
	ItemID      uint16
	BodyPart    int32
	SubCategory uint16
	Count       int32
	Enchant     uint16
}

// EncodeMultiSellProduct writes one product of an entry.
func EncodeMultiSellProduct(w *wire.Writer, p MultiSellProduct) {
	w.WriteUint16(p.ItemID)
	w.WriteInt32(p.BodyPart)
	w.WriteUint16(p.SubCategory)
	w.WriteInt32(p.Count)
	w.WriteUint16(p.Enchant)
	w.WriteInt32(0)
	w.WriteInt32(0)
}

// MultiSellIngredient is one item an exchange takes.
type MultiSellIngredient struct {
	ItemID      uint16
	SubCategory uint16
	Count       int32
	Enchant     uint16
}

// EncodeMultiSellIngredient writes one ingredient of an entry.
func EncodeMultiSellIngredient(w *wire.Writer, in MultiSellIngredient) {
	w.WriteUint16(in.ItemID)
	w.WriteUint16(in.SubCategory)
	w.WriteInt32(in.Count)
	w.WriteUint16(in.Enchant)
	w.WriteInt32(0)
	w.WriteInt32(0)
}

// MultiSellEntry is one exchange of a multisell list, numbered from 1 across
// the whole list.
type MultiSellEntry struct {
	Number      int32
	Stackable   bool
	Products    []MultiSellProduct
	Ingredients []MultiSellIngredient
}

// EncodeMultiSellEntryHead writes an entry up to its rows: the sender then
// writes its products with EncodeMultiSellProduct and its ingredients with
// EncodeMultiSellIngredient.
func EncodeMultiSellEntryHead(w *wire.Writer, number int32, stackable bool, products, ingredients int) {
	w.WriteInt32(number)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteUint8(wire.BoolByte(stackable))
	w.WriteUint16(uint16(products))
	w.WriteUint16(uint16(ingredients))
}

// MultiSellList is one page of a multisell window: the list id, the 1-based
// page number, whether it is the last page and its entries.
type MultiSellList struct {
	ListID  int32
	Page    int32
	Last    bool
	Entries []MultiSellEntry
}

// EncodeMultiSellList writes a MultiSellList payload.
func EncodeMultiSellList(w *wire.Writer, p MultiSellList) {
	EncodeMultiSellListHead(w, p.ListID, p.Page, p.Last, len(p.Entries))
	for _, e := range p.Entries {
		EncodeMultiSellEntryHead(w, e.Number, e.Stackable, len(e.Products), len(e.Ingredients))
		for _, product := range e.Products {
			EncodeMultiSellProduct(w, product)
		}
		for _, in := range e.Ingredients {
			EncodeMultiSellIngredient(w, in)
		}
	}
}

// EncodeMultiSellListHead writes a MultiSellList up to its entries, which the
// sender then writes each with EncodeMultiSellEntryHead and its rows.
func EncodeMultiSellListHead(w *wire.Writer, listID, page int32, last bool, entries int) {
	w.WriteUint8(opcode.GameServerMultiSellList)
	w.WriteInt32(listID)
	w.WriteInt32(page)
	w.WriteInt32(wire.BoolInt32(last))
	w.WriteInt32(multisell.PageSize)
	w.WriteInt32(int32(entries))
}

// DecodeMultiSellList parses a MultiSellList payload.
func DecodeMultiSellList(payload []byte) (MultiSellList, error) {
	r := newReader("MultiSellList", opcode.GameServerMultiSellList, payload)
	p := MultiSellList{ListID: r.ReadInt32(), Page: r.ReadInt32(), Last: r.flag()}
	r.fixed(multisell.PageSize)
	p.Entries = rows(&r, multiSellEntryMinSize, r.multiSellEntry)
	return decoded(&r, p)
}

func (r *reader) multiSellEntry() MultiSellEntry {
	e := MultiSellEntry{Number: r.ReadInt32()}
	r.fixed(0)
	r.fixed(0)
	e.Stackable = r.byteFlag()
	products, ingredients := int(r.ReadUint16()), int(r.ReadUint16())
	if r.Err() != nil {
		return e
	}
	if products*multiSellProductSize+ingredients*multiSellIngredientSize > r.Remaining() {
		r.fail("%d products and %d ingredients do not fit the %d bytes left", products, ingredients, r.Remaining())
		return e
	}
	if products > 0 {
		e.Products = make([]MultiSellProduct, products)
		for i := range e.Products {
			p := MultiSellProduct{ItemID: r.ReadUint16(), BodyPart: r.ReadInt32(), SubCategory: r.ReadUint16(), Count: r.ReadInt32(), Enchant: r.ReadUint16()}
			r.fixed(0)
			r.fixed(0)
			e.Products[i] = p
		}
	}
	if ingredients > 0 {
		e.Ingredients = make([]MultiSellIngredient, ingredients)
		for i := range e.Ingredients {
			in := MultiSellIngredient{ItemID: r.ReadUint16(), SubCategory: r.ReadUint16(), Count: r.ReadInt32(), Enchant: r.ReadUint16()}
			r.fixed(0)
			r.fixed(0)
			e.Ingredients[i] = in
		}
	}
	return e
}
