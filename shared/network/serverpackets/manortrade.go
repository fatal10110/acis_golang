package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The wire sizes of one row of each manor trade window.
const (
	seedOfferSize   = 22
	sellCropSize    = 39
	cropBuyerSize   = 13
	procureItemSize = 22
)

// SeedOffer is a seed a castle sells: its item id, how many are left and its
// price.
type SeedOffer struct {
	ID     int32
	Amount int32
	Price  int32
}

// EncodeSeedOffer writes one BuyListSeed row.
func EncodeSeedOffer(w *wire.Writer, s SeedOffer) {
	w.WriteUint16(4)
	w.WriteInt32(s.ID)
	w.WriteInt32(s.ID)
	w.WriteInt32(s.Amount)
	w.WriteUint16(4)
	w.WriteUint16(0)
	w.WriteInt32(s.Price)
}

// BuyListSeed is a castle's seed purchase window: the player's adena and the
// seeds on sale. With none, the packet ends before the row count.
type BuyListSeed struct {
	Money   int32
	ManorID int32
	Seeds   []SeedOffer
}

// EncodeBuyListSeed writes a BuyListSeed payload.
func EncodeBuyListSeed(w *wire.Writer, p BuyListSeed) {
	EncodeBuyListSeedHead(w, p.Money, p.ManorID, len(p.Seeds))
	for _, s := range p.Seeds {
		EncodeSeedOffer(w, s)
	}
}

// EncodeBuyListSeedHead writes a BuyListSeed up to its rows, which the sender
// then writes with EncodeSeedOffer. With no rows it writes no count.
func EncodeBuyListSeedHead(w *wire.Writer, money, manorID int32, rows int) {
	w.WriteUint8(opcode.GameServerBuyListSeed)
	w.WriteInt32(money)
	w.WriteInt32(manorID)
	if rows > 0 {
		w.WriteUint16(uint16(rows))
	}
}

// DecodeBuyListSeed parses a BuyListSeed payload.
func DecodeBuyListSeed(payload []byte) (BuyListSeed, error) {
	r := newReader("BuyListSeed", opcode.GameServerBuyListSeed, payload)
	p := BuyListSeed{Money: r.ReadInt32(), ManorID: r.ReadInt32()}
	if r.Err() == nil && r.Remaining() > 0 {
		p.Seeds = rows16(&r, seedOfferSize, r.seedOffer)
		if p.Seeds == nil {
			r.fail("a row count of 0 is never written")
		}
	}
	return decoded(&r, p)
}

func (r *reader) seedOffer() SeedOffer {
	r.fixed16(4)
	s := SeedOffer{ID: r.ReadInt32()}
	r.fixed(s.ID)
	s.Amount = r.ReadInt32()
	r.fixed16(4)
	r.fixed16(0)
	s.Price = r.ReadInt32()
	return s
}

// SellCrop is a crop the player holds, in the crop sale window: the item,
// the crop, its level and reward items, what the castle buys of it and the
// count held. Without Buying the castle buys none and Amount, Price and
// RewardType are 0.
type SellCrop struct {
	ObjectID   int32
	CropID     int32
	Level      int32
	Reward1    int32
	Reward2    int32
	Buying     bool
	Amount     int32
	Price      int32
	RewardType uint8
	Count      int32
}

// EncodeSellCrop writes one ExShowSellCropList row of castle manorID's
// window.
func EncodeSellCrop(w *wire.Writer, manorID int32, c SellCrop) {
	w.WriteInt32(c.ObjectID)
	w.WriteInt32(c.CropID)
	writeSeedRewards(w, ManorSeedRewards{Level: c.Level, Reward1: c.Reward1, Reward2: c.Reward2})
	if c.Buying {
		w.WriteInt32(manorID)
	} else {
		w.WriteInt32(-1)
	}
	w.WriteInt32(c.Amount)
	w.WriteInt32(c.Price)
	w.WriteUint8(c.RewardType)
	w.WriteInt32(c.Count)
}

func (r *reader) sellCrop(manorID int32) SellCrop {
	c := SellCrop{ObjectID: r.ReadInt32(), CropID: r.ReadInt32()}
	rewards := r.seedRewards()
	c.Level, c.Reward1, c.Reward2 = rewards.Level, rewards.Reward1, rewards.Reward2
	buyer := r.ReadInt32()
	c.Amount, c.Price, c.RewardType = r.ReadInt32(), r.ReadInt32(), r.ReadUint8()
	switch {
	case buyer == manorID:
		c.Buying = true
	case buyer != -1 || c.Amount != 0 || c.Price != 0 || c.RewardType != 0:
		r.fail("crop bought by manor %d in the window of manor %d", buyer, manorID)
	}
	c.Count = r.ReadInt32()
	return c
}

// ExShowSellCropList is the crop sale window at a castle's manor manager.
type ExShowSellCropList struct {
	ManorID int32
	Crops   []SellCrop
}

// EncodeExShowSellCropList writes an ExShowSellCropList payload.
func EncodeExShowSellCropList(w *wire.Writer, p ExShowSellCropList) {
	EncodeExShowSellCropListHead(w, p.ManorID, len(p.Crops))
	for _, c := range p.Crops {
		EncodeSellCrop(w, p.ManorID, c)
	}
}

// EncodeExShowSellCropListHead writes an ExShowSellCropList up to its rows,
// which the sender then writes with EncodeSellCrop.
func EncodeExShowSellCropListHead(w *wire.Writer, manorID int32, rows int) {
	writeExtended(w, opcode.GameServerExShowSellCropList)
	w.WriteInt32(manorID)
	w.WriteInt32(int32(rows))
}

// DecodeExShowSellCropList parses an ExShowSellCropList payload.
func DecodeExShowSellCropList(payload []byte) (ExShowSellCropList, error) {
	r := newExtendedReader("ExShowSellCropList", opcode.GameServerExShowSellCropList, payload)
	p := ExShowSellCropList{ManorID: r.ReadInt32()}
	p.Crops = rows(&r, sellCropSize, func() SellCrop { return r.sellCrop(p.ManorID) })
	return decoded(&r, p)
}

// CropBuyer is what one castle buys of a crop: how many it wants, its price
// and reward type.
type CropBuyer struct {
	CastleID   int32
	Amount     int32
	Price      int32
	RewardType uint8
}

// EncodeCropBuyer writes one ExShowProcureCropDetail row.
func EncodeCropBuyer(w *wire.Writer, c CropBuyer) {
	w.WriteInt32(c.CastleID)
	w.WriteInt32(c.Amount)
	w.WriteInt32(c.Price)
	w.WriteUint8(c.RewardType)
}

// ExShowProcureCropDetail lists the castles still buying a crop.
type ExShowProcureCropDetail struct {
	CropID  int32
	Castles []CropBuyer
}

// EncodeExShowProcureCropDetail writes an ExShowProcureCropDetail payload.
func EncodeExShowProcureCropDetail(w *wire.Writer, p ExShowProcureCropDetail) {
	EncodeExShowProcureCropDetailHead(w, p.CropID, len(p.Castles))
	for _, c := range p.Castles {
		EncodeCropBuyer(w, c)
	}
}

// EncodeExShowProcureCropDetailHead writes an ExShowProcureCropDetail up to
// its rows, which the sender then writes with EncodeCropBuyer.
func EncodeExShowProcureCropDetailHead(w *wire.Writer, cropID int32, rows int) {
	writeExtended(w, opcode.GameServerExShowProcureCropDetail)
	w.WriteInt32(cropID)
	w.WriteInt32(int32(rows))
}

// DecodeExShowProcureCropDetail parses an ExShowProcureCropDetail payload.
func DecodeExShowProcureCropDetail(payload []byte) (ExShowProcureCropDetail, error) {
	r := newExtendedReader("ExShowProcureCropDetail", opcode.GameServerExShowProcureCropDetail, payload)
	p := ExShowProcureCropDetail{CropID: r.ReadInt32()}
	p.Castles = rows(&r, cropBuyerSize, func() CropBuyer {
		return CropBuyer{CastleID: r.ReadInt32(), Amount: r.ReadInt32(), Price: r.ReadInt32(), RewardType: r.ReadUint8()}
	})
	return decoded(&r, p)
}

// ProcureItem is a held item a castle buys: its category, object and item
// ids, how many the castle wants and its subcategory.
type ProcureItem struct {
	Category    uint16
	ObjectID    int32
	ItemID      int32
	Amount      int32
	SubCategory uint16
}

// EncodeProcureItem writes one SellListProcure row.
func EncodeProcureItem(w *wire.Writer, it ProcureItem) {
	w.WriteUint16(it.Category)
	w.WriteInt32(it.ObjectID)
	w.WriteInt32(it.ItemID)
	w.WriteInt32(it.Amount)
	w.WriteUint16(it.SubCategory)
	w.WriteUint16(0)
	w.WriteInt32(0)
}

// SellListProcure is the procure window: the player's adena and the crops a
// castle buys.
type SellListProcure struct {
	Money int32
	Items []ProcureItem
}

// EncodeSellListProcure writes a SellListProcure payload.
func EncodeSellListProcure(w *wire.Writer, p SellListProcure) {
	offset := EncodeSellListProcureHead(w, p.Money)
	w.PatchUint16(offset, uint16(len(p.Items)))
	for _, it := range p.Items {
		EncodeProcureItem(w, it)
	}
}

// EncodeSellListProcureHead writes a SellListProcure up to its rows and
// returns the offset of the row count, which the sender patches with
// PatchUint16 once it has written the rows with EncodeProcureItem.
func EncodeSellListProcureHead(w *wire.Writer, money int32) int {
	w.WriteUint8(opcode.GameServerSellListProcure)
	w.WriteInt32(money)
	w.WriteInt32(0)
	return rowCount16(w)
}

// DecodeSellListProcure parses a SellListProcure payload.
func DecodeSellListProcure(payload []byte) (SellListProcure, error) {
	r := newReader("SellListProcure", opcode.GameServerSellListProcure, payload)
	p := SellListProcure{Money: r.ReadInt32()}
	r.fixed(0)
	p.Items = rows16(&r, procureItemSize, func() ProcureItem {
		it := ProcureItem{Category: r.ReadUint16(), ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), Amount: r.ReadInt32(), SubCategory: r.ReadUint16()}
		r.fixed16(0)
		r.fixed(0)
		return it
	})
	return decoded(&r, p)
}
