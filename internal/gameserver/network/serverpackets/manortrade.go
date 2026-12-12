package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/manor"
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Opcodes of the manor manager's trade windows.
const (
	OpcodeBuyListSeed             = opcode.GameServerBuyListSeed
	OpcodeSellListProcure         = opcode.GameServerSellListProcure
	OpcodeExShowSellCropList      = opcode.GameServerExShowSellCropList
	OpcodeExShowProcureCropDetail = opcode.GameServerExShowProcureCropDetail
)

// FrameBuyListSeed is the seed purchase window of castle manorID: each seed
// it sells with seeds left, at its price, for a player holding money adena.
// A castle selling none writes no row count.
func FrameBuyListSeed(money, manorID int32, seeds []ManorListing) wire.Frame {
	w := newWriter()
	layout.EncodeBuyListSeedHead(w, money, manorID, len(seeds))
	for _, s := range seeds {
		layout.EncodeSeedOffer(w, layout.SeedOffer{ID: s.ID, Amount: s.Amount, Price: s.Price})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// ManorHeldCrop is a crop the player holds, shown in the crop sale window:
// the item, how many it holds, the crop's seed, and what the castle buys of
// it, nil when it buys none.
type ManorHeldCrop struct {
	ObjectID, CropID, Count int32
	Seed                    manor.Seed
	Procure                 *ManorListing
}

// FrameExShowSellCropList is the crop sale window at castle manorID's manor
// manager: each crop the player holds with its seed's level and reward
// items, then what the castle buys of it, or nothing (manor -1), and the
// count held.
func FrameExShowSellCropList(manorID int32, crops []ManorHeldCrop) wire.Frame {
	w := newWriter()
	layout.EncodeExShowSellCropListHead(w, manorID, len(crops))
	for _, c := range crops {
		row := layout.SellCrop{
			ObjectID: c.ObjectID, CropID: c.CropID, Level: int32(c.Seed.Level),
			Reward1: int32(c.Seed.Reward1), Reward2: int32(c.Seed.Reward2), Count: c.Count,
		}
		if p := c.Procure; p != nil {
			row.Buying, row.Amount, row.Price, row.RewardType = true, p.Amount, p.Price, byte(p.Reward)
		}
		layout.EncodeSellCrop(w, manorID, row)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// ManorCastleProcure is what castle CastleID buys of a crop: Amount still
// wanted at Price, paid with reward type Reward.
type ManorCastleProcure struct {
	CastleID, Amount, Price, Reward int32
}

// FrameExShowProcureCropDetail is the crop sale detail window of cropID:
// each castle still buying it, with how many it wants, its price and
// reward type.
func FrameExShowProcureCropDetail(cropID int32, castles []ManorCastleProcure) wire.Frame {
	w := newWriter()
	layout.EncodeExShowProcureCropDetailHead(w, cropID, len(castles))
	for _, c := range castles {
		layout.EncodeCropBuyer(w, layout.CropBuyer{CastleID: c.CastleID, Amount: c.Amount, Price: c.Price, RewardType: byte(c.Reward)})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// ProcureSale is a held item a castle buys: the item and how many the
// castle still wants.
type ProcureSale struct {
	Item   *item.Instance
	Amount int32
}

// FrameSellListProcure is the procure window: each held crop a castle
// still buys, with how many it wants, for a player holding money adena. A
// crop whose template templates no longer holds (one a reload removed) is
// left out. No window the server opens sends it.
func FrameSellListProcure(money int32, rows []ProcureSale, templates *item.Table) (wire.Frame, error) {
	if _, err := wire.Uint16Count(len(rows)); err != nil {
		return wire.Frame{}, err
	}
	w := newWriter()
	countOffset := layout.EncodeSellListProcureHead(w, money)
	var written int
	for _, r := range rows {
		st := r.Item.Snapshot()
		tmpl, ok := templates.Get(st.TemplateID)
		if !ok {
			continue
		}
		written++
		category, subCategory := tmpl.Category()
		layout.EncodeProcureItem(w, layout.ProcureItem{
			Category: uint16(category), ObjectID: st.ObjectID, ItemID: st.TemplateID,
			Amount: r.Amount, SubCategory: uint16(subCategory),
		})
	}
	w.PatchUint16(countOffset, uint16(written))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}
