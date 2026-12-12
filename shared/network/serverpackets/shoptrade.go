package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The wire size of one merchant list row and of one direct-trade refresh row.
const (
	shopItemSize    = tradeItemSize + 4
	tradeChangeSize = 2 + tradeItemSize
)

// ShopItem is one row of a merchant window: an item and its price.
type ShopItem struct {
	TradeItem
	Price int32
}

// EncodeShopItem writes one merchant window row.
func EncodeShopItem(w *wire.Writer, it ShopItem) {
	EncodeTradeItem(w, it.TradeItem)
	w.WriteInt32(it.Price)
}

func (r *reader) shopItem() ShopItem {
	return ShopItem{TradeItem: r.tradeItem(), Price: r.ReadInt32()}
}

// BuyList is a merchant's buy window: the player's adena, the list id, how
// many products the list offers and a row per product still in stock. Count
// includes the sold-out products, which have no row, so the rows run to the
// end of the packet.
type BuyList struct {
	Money  int32
	ListID int32
	Count  uint16
	Items  []ShopItem
}

// EncodeBuyList writes a BuyList payload.
func EncodeBuyList(w *wire.Writer, p BuyList) {
	offset := EncodeBuyListHead(w, p.Money, p.ListID)
	w.PatchUint16(offset, p.Count)
	for _, it := range p.Items {
		EncodeShopItem(w, it)
	}
}

// EncodeBuyListHead writes a BuyList up to its rows and returns the offset of
// its product count, which the sender patches with PatchUint16 once it has
// written the rows with EncodeShopItem.
func EncodeBuyListHead(w *wire.Writer, money, listID int32) int {
	w.WriteUint8(opcode.GameServerBuyList)
	w.WriteInt32(money)
	w.WriteInt32(listID)
	return rowCount16(w)
}

// DecodeBuyList parses a BuyList payload.
func DecodeBuyList(payload []byte) (BuyList, error) {
	r := newReader("BuyList", opcode.GameServerBuyList, payload)
	p := BuyList{Money: r.ReadInt32(), ListID: r.ReadInt32(), Count: r.ReadUint16()}
	if n := r.Remaining() / shopItemSize; r.Err() == nil && n > 0 {
		if n > int(p.Count) {
			r.fail("%d rows for %d products", n, p.Count)
		} else {
			p.Items = make([]ShopItem, n)
			for i := range p.Items {
				p.Items[i] = r.shopItem()
			}
		}
	}
	return decoded(&r, p)
}

// SellList is a merchant's sell window: the player's adena and the items it
// can sell, each at its price.
type SellList struct {
	Money int32
	Items []ShopItem
}

// EncodeSellList writes a SellList payload.
func EncodeSellList(w *wire.Writer, p SellList) {
	offset := EncodeSellListHead(w, p.Money)
	w.PatchUint16(offset, uint16(len(p.Items)))
	for _, it := range p.Items {
		EncodeShopItem(w, it)
	}
}

// EncodeSellListHead writes a SellList up to its rows and returns the offset
// of the row count, which the sender patches with PatchUint16 once it has
// written the rows with EncodeShopItem.
func EncodeSellListHead(w *wire.Writer, money int32) int {
	w.WriteUint8(opcode.GameServerSellList)
	w.WriteInt32(money)
	w.WriteInt32(0)
	return rowCount16(w)
}

// DecodeSellList parses a SellList payload.
func DecodeSellList(payload []byte) (SellList, error) {
	r := newReader("SellList", opcode.GameServerSellList, payload)
	p := SellList{Money: r.ReadInt32()}
	r.fixed(0)
	p.Items = rows16(&r, shopItemSize, r.shopItem)
	return decoded(&r, p)
}

// SendTradeRequest asks the player to accept a direct trade with SenderID.
type SendTradeRequest struct {
	SenderID int32
}

// EncodeSendTradeRequest writes a SendTradeRequest payload.
func EncodeSendTradeRequest(w *wire.Writer, p SendTradeRequest) {
	encodeObjectID(w, opcode.GameServerSendTradeRequest, p.SenderID)
}

// DecodeSendTradeRequest parses a SendTradeRequest payload.
func DecodeSendTradeRequest(payload []byte) (SendTradeRequest, error) {
	id, err := decodeObjectID("SendTradeRequest", opcode.GameServerSendTradeRequest, payload)
	return SendTradeRequest{SenderID: id}, err
}

// SendTradeDone closes the trade window with its result.
type SendTradeDone struct {
	Success bool
}

// EncodeSendTradeDone writes a SendTradeDone payload.
func EncodeSendTradeDone(w *wire.Writer, p SendTradeDone) {
	w.WriteUint8(opcode.GameServerSendTradeDone)
	w.WriteInt32(wire.BoolInt32(p.Success))
}

// DecodeSendTradeDone parses a SendTradeDone payload.
func DecodeSendTradeDone(payload []byte) (SendTradeDone, error) {
	r := newReader("SendTradeDone", opcode.GameServerSendTradeDone, payload)
	return decoded(&r, SendTradeDone{Success: r.flag()})
}

// EncodeTradePressOwnOk writes a TradePressOwnOk payload, which marks the
// player's own trade confirmation.
func EncodeTradePressOwnOk(w *wire.Writer) { w.WriteUint8(opcode.GameServerTradePressOwnOk) }

// DecodeTradePressOwnOk parses a TradePressOwnOk payload.
func DecodeTradePressOwnOk(payload []byte) error {
	return decodeBare("TradePressOwnOk", opcode.GameServerTradePressOwnOk, payload)
}

// EncodeTradePressOtherOk writes a TradePressOtherOk payload, which marks the
// trade partner's confirmation.
func EncodeTradePressOtherOk(w *wire.Writer) { w.WriteUint8(opcode.GameServerTradePressOtherOk) }

// DecodeTradePressOtherOk parses a TradePressOtherOk payload.
func DecodeTradePressOtherOk(payload []byte) error {
	return decodeBare("TradePressOtherOk", opcode.GameServerTradePressOtherOk, payload)
}

// TradeStart opens the direct-trade window with PartnerID and the items the
// player can offer.
type TradeStart struct {
	PartnerID int32
	Items     []TradeItem
}

// EncodeTradeStart writes a TradeStart payload.
func EncodeTradeStart(w *wire.Writer, p TradeStart) {
	EncodeTradeStartHead(w, p.PartnerID, len(p.Items))
	for _, it := range p.Items {
		EncodeTradeItem(w, it)
	}
}

// EncodeTradeStartHead writes a TradeStart up to its rows, which the sender
// then writes with EncodeTradeItem.
func EncodeTradeStartHead(w *wire.Writer, partnerID int32, rows int) {
	w.WriteUint8(opcode.GameServerTradeStart)
	w.WriteInt32(partnerID)
	w.WriteUint16(uint16(rows))
}

// DecodeTradeStart parses a TradeStart payload.
func DecodeTradeStart(payload []byte) (TradeStart, error) {
	r := newReader("TradeStart", opcode.GameServerTradeStart, payload)
	p := TradeStart{PartnerID: r.ReadInt32()}
	p.Items = rows16(&r, tradeItemSize, r.tradeItem)
	return decoded(&r, p)
}

// TradeOwnAdd adds an item to the player's side of the trade window.
type TradeOwnAdd struct {
	Item TradeItem
}

// EncodeTradeOwnAdd writes a TradeOwnAdd payload.
func EncodeTradeOwnAdd(w *wire.Writer, p TradeOwnAdd) {
	encodeTradeAdd(w, opcode.GameServerTradeOwnAdd, p.Item)
}

// DecodeTradeOwnAdd parses a TradeOwnAdd payload.
func DecodeTradeOwnAdd(payload []byte) (TradeOwnAdd, error) {
	r := newReader("TradeOwnAdd", opcode.GameServerTradeOwnAdd, payload)
	r.fixed16(1)
	return decoded(&r, TradeOwnAdd{Item: r.tradeItem()})
}

// TradeOtherAdd adds an item to the partner's side of the trade window.
type TradeOtherAdd struct {
	Item TradeItem
}

// EncodeTradeOtherAdd writes a TradeOtherAdd payload.
func EncodeTradeOtherAdd(w *wire.Writer, p TradeOtherAdd) {
	encodeTradeAdd(w, opcode.GameServerTradeOtherAdd, p.Item)
}

// DecodeTradeOtherAdd parses a TradeOtherAdd payload.
func DecodeTradeOtherAdd(payload []byte) (TradeOtherAdd, error) {
	r := newReader("TradeOtherAdd", opcode.GameServerTradeOtherAdd, payload)
	r.fixed16(1)
	return decoded(&r, TradeOtherAdd{Item: r.tradeItem()})
}

func encodeTradeAdd(w *wire.Writer, op byte, it TradeItem) {
	w.WriteUint8(op)
	w.WriteUint16(1) // one row
	EncodeTradeItem(w, it)
}

// TradeUpdate changes how many of one item the player can still offer. Mode
// tells the client how to apply the row.
type TradeUpdate struct {
	Mode uint16
	Item TradeItem
}

// EncodeTradeUpdate writes a TradeUpdate payload.
func EncodeTradeUpdate(w *wire.Writer, p TradeUpdate) {
	w.WriteUint8(opcode.GameServerTradeUpdate)
	w.WriteUint16(1) // one row
	w.WriteUint16(p.Mode)
	EncodeTradeItem(w, p.Item)
}

// DecodeTradeUpdate parses a TradeUpdate payload.
func DecodeTradeUpdate(payload []byte) (TradeUpdate, error) {
	r := newReader("TradeUpdate", opcode.GameServerTradeUpdate, payload)
	r.fixed16(1)
	return decoded(&r, TradeUpdate{Mode: r.ReadUint16(), Item: r.tradeItem()})
}

// TradeChange is one row of a TradeItemUpdate.
type TradeChange struct {
	Mode uint16
	Item TradeItem
}

// EncodeTradeChange writes one TradeItemUpdate row.
func EncodeTradeChange(w *wire.Writer, c TradeChange) {
	w.WriteUint16(c.Mode)
	EncodeTradeItem(w, c.Item)
}

// TradeItemUpdate refreshes how many of each offered item the player can
// still offer.
type TradeItemUpdate struct {
	Changes []TradeChange
}

// EncodeTradeItemUpdate writes a TradeItemUpdate payload.
func EncodeTradeItemUpdate(w *wire.Writer, p TradeItemUpdate) {
	offset := EncodeTradeItemUpdateHead(w)
	w.PatchUint16(offset, uint16(len(p.Changes)))
	for _, c := range p.Changes {
		EncodeTradeChange(w, c)
	}
}

// EncodeTradeItemUpdateHead writes a TradeItemUpdate up to its rows and
// returns the offset of the row count, which the sender patches with
// PatchUint16 once it has written the rows with EncodeTradeChange.
func EncodeTradeItemUpdateHead(w *wire.Writer) int {
	w.WriteUint8(opcode.GameServerTradeItemUpdate)
	return rowCount16(w)
}

// DecodeTradeItemUpdate parses a TradeItemUpdate payload.
func DecodeTradeItemUpdate(payload []byte) (TradeItemUpdate, error) {
	r := newReader("TradeItemUpdate", opcode.GameServerTradeItemUpdate, payload)
	return decoded(&r, TradeItemUpdate{Changes: rows16(&r, tradeChangeSize, func() TradeChange {
		return TradeChange{Mode: r.ReadUint16(), Item: r.tradeItem()}
	})})
}
