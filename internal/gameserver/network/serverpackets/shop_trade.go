package serverpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/commons"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeSellList is the wire opcode for the merchant sell-to-NPC item list.
	OpcodeSellList = opcode.GameServerSellList
	// OpcodeBuyList is the wire opcode for the merchant buy-from-NPC item list.
	OpcodeBuyList = opcode.GameServerBuyList
	// OpcodeTradeStart is the wire opcode for a newly opened direct-trade window.
	OpcodeTradeStart = opcode.GameServerTradeStart
	// OpcodeTradeOwnAdd is the wire opcode for adding an item on the sender side.
	OpcodeTradeOwnAdd = opcode.GameServerTradeOwnAdd
	// OpcodeTradeOtherAdd is the wire opcode for adding an item on the partner side.
	OpcodeTradeOtherAdd = opcode.GameServerTradeOtherAdd
	// OpcodeSendTradeDone is the wire opcode for final trade result.
	OpcodeSendTradeDone = opcode.GameServerSendTradeDone
	// OpcodeSendTradeRequest is the wire opcode for a pending direct-trade request.
	OpcodeSendTradeRequest = opcode.GameServerSendTradeRequest
	// OpcodeTradePressOwnOk is the wire opcode shown when the local player confirms.
	OpcodeTradePressOwnOk = opcode.GameServerTradePressOwnOk
	// OpcodeTradePressOtherOk is the wire opcode shown when the trade partner confirms.
	OpcodeTradePressOtherOk = opcode.GameServerTradePressOtherOk
	// OpcodeTradeItemUpdate is the wire opcode for refreshing trade-offer availability.
	OpcodeTradeItemUpdate = opcode.GameServerTradeItemUpdate
	// OpcodeTradeUpdate is the wire opcode for one trade-offer availability row.
	OpcodeTradeUpdate = opcode.GameServerTradeUpdate
)

// TradeItemSnapshot is one item row shown in direct-trade packets.
type TradeItemSnapshot struct {
	ObjectID     int32
	TemplateID   int32
	Count        int
	EnchantLevel int
}

// TradeItemUpdateEntry is one row in the trade item availability refresh.
type TradeItemUpdateEntry struct {
	Item           TradeItemSnapshot
	AvailableCount int
}

// FrameBuyList builds the BuyList packet for a merchant buylist. count
// gives each product's current stock; a limited product at 0 is left out,
// though the header still counts it. A product whose template templates no
// longer holds (one a reload removed) is left out of both. Each price
// carries taxRate, and a siege guard ticket's also siegeGuardsPriceRate
// (RateSiegeGuardsPrice).
func FrameBuyList(list buylist.List, count func(buylist.Product) int, currentMoney int, taxRate, siegeGuardsPriceRate float64, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	if err := writeBuyList(w, list, count, currentMoney, taxRate, siegeGuardsPriceRate, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeBuyList(w *wire.Writer, list buylist.List, count func(buylist.Product) int, currentMoney int, taxRate, siegeGuardsPriceRate float64, templates *item.Table) error {
	if _, err := wire.Uint16Count(len(list.Products)); err != nil {
		return err
	}
	countOffset := layout.EncodeBuyListHead(w, int32(currentMoney), int32(list.ID))
	counted := 0
	var row layout.ShopItem
	for _, product := range list.Products {
		stock := count(product)
		if stock <= 0 && product.LimitedStock() {
			counted++ // sold out: counted, not written
			continue
		}
		tmpl, ok := templates.Get(product.ItemID)
		if !ok {
			continue
		}
		counted++
		price := float64(product.Price) * (1 + taxRate)
		if product.SiegeGuardTicket() {
			price = float64(product.Price) * siegeGuardsPriceRate * (1 + taxRate)
		}
		fillTradeItem(&row.TradeItem, tmpl, product.ItemID, product.ItemID, max(stock, 0), 0, 0, 0)
		row.Price = commons.TruncInt32Sat(price)
		layout.EncodeShopItem(w, &row)
	}
	w.PatchUint16(countOffset, uint16(counted))
	return nil
}

// FrameSellList builds the SellList packet for items the player can offer
// to a merchant. An item whose template templates no longer holds (one a
// reload removed) is left out.
func FrameSellList(currentMoney int, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	if err := writeSellList(w, currentMoney, items, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeSellList(w *wire.Writer, currentMoney int, items []*item.Instance, templates *item.Table) error {
	if _, err := wire.Uint16Count(len(items)); err != nil {
		return err
	}
	countOffset := layout.EncodeSellListHead(w, int32(currentMoney))
	var written int
	var row layout.ShopItem
	for _, inst := range items {
		st := inst.Snapshot()
		tmpl, ok := templates.Get(st.TemplateID)
		if !ok {
			continue
		}
		fillTradeItem(&row.TradeItem, tmpl, st.ObjectID, st.TemplateID, st.Count, st.EnchantLevel, st.CustomType1, st.CustomType2)
		row.Price = tmpl.ReferencePrice / 2
		layout.EncodeShopItem(w, &row)
		written++
	}
	w.PatchUint16(countOffset, uint16(written))
	return nil
}

// FrameSendTradeRequest builds the packet asking the receiver to accept a
// direct-trade request from senderID.
func FrameSendTradeRequest(senderID int32) wire.Frame {
	w := newWriter()
	layout.EncodeSendTradeRequest(w, layout.SendTradeRequest{SenderID: senderID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSendTradeDone builds the final direct-trade result packet.
func FrameSendTradeDone(success bool) wire.Frame {
	w := newWriter()
	layout.EncodeSendTradeDone(w, layout.SendTradeDone{Success: success})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTradePressOwnOk builds the packet marking the local player's trade
// confirmation.
func FrameTradePressOwnOk() wire.Frame {
	w := newWriter()
	layout.EncodeTradePressOwnOk(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTradePressOtherOk builds the packet marking the trade partner's
// confirmation.
func FrameTradePressOtherOk() wire.Frame {
	w := newWriter()
	layout.EncodeTradePressOtherOk(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTradeStart builds the initial direct-trade item list. An item whose
// template templates no longer holds (one a reload removed) is left out.
func FrameTradeStart(partnerID int32, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	if err := writeTradeStart(w, partnerID, items, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeTradeStart(w *wire.Writer, partnerID int32, items []*item.Instance, templates *item.Table) error {
	known := knownTradeStartItems(items, templates)
	count, err := wire.Uint16Count(len(known))
	if err != nil {
		return err
	}
	layout.EncodeTradeStartHead(w, partnerID, int(count))
	var row layout.TradeItem
	for _, offer := range known {
		st := offer.inst.Snapshot()
		fillTradeItem(&row, offer.tmpl, st.ObjectID, st.TemplateID, st.Count, st.EnchantLevel, st.CustomType1, st.CustomType2)
		layout.EncodeTradeItem(w, &row)
	}
	return nil
}

// FrameTradeOwnAdd builds the direct-trade row for an item the local player
// added.
func FrameTradeOwnAdd(it TradeItemSnapshot, quantity int, templates *item.Table) (wire.Frame, error) {
	row, err := addedTradeItem(it, quantity, templates)
	if err != nil {
		return wire.Frame{}, err
	}
	w := newWriter()
	layout.EncodeTradeOwnAdd(w, layout.TradeOwnAdd{Item: row})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FrameTradeOtherAdd builds the direct-trade row for an item the trade
// partner added.
func FrameTradeOtherAdd(it TradeItemSnapshot, quantity int, templates *item.Table) (wire.Frame, error) {
	row, err := addedTradeItem(it, quantity, templates)
	if err != nil {
		return wire.Frame{}, err
	}
	w := newWriter()
	layout.EncodeTradeOtherAdd(w, layout.TradeOtherAdd{Item: row})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FrameTradeUpdate builds a one-row direct-trade availability update.
func FrameTradeUpdate(it TradeItemSnapshot, quantity int, templates *item.Table) (wire.Frame, error) {
	tmpl, ok := templates.Get(it.TemplateID)
	if !ok {
		return wire.Frame{}, fmt.Errorf("serverpackets: TradeUpdate: no template loaded for item template %d", it.TemplateID)
	}
	w := newWriter()
	change := layout.TradeChange{Mode: tradeUpdateMode(tmpl, quantity)}
	fillTradeItem(&change.Item, tmpl, it.ObjectID, it.TemplateID, quantity, it.EnchantLevel, 0, 0)
	layout.EncodeTradeItemUpdate(w, layout.TradeItemUpdate{Changes: []layout.TradeChange{change}})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FrameTradeItemUpdate builds the full direct-trade availability refresh.
// An entry whose template templates no longer holds (one a reload removed)
// is left out.
func FrameTradeItemUpdate(entries []TradeItemUpdateEntry, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	if err := writeTradeItemUpdate(w, entries, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeTradeItemUpdate(w *wire.Writer, entries []TradeItemUpdateEntry, templates *item.Table) error {
	if _, err := wire.Uint16Count(len(entries)); err != nil {
		return err
	}
	countOffset := layout.EncodeTradeItemUpdateHead(w)
	var written int
	var change layout.TradeChange
	for _, entry := range entries {
		tmpl, ok := templates.Get(entry.Item.TemplateID)
		if !ok {
			continue
		}
		written++
		available := entry.AvailableCount
		stackable := tmpl.Stackable
		if available == 0 {
			available = 1
			stackable = false
		}
		change.Mode = 2
		if stackable {
			change.Mode = 3
		}
		fillTradeItem(&change.Item, tmpl, entry.Item.ObjectID, entry.Item.TemplateID, available, entry.Item.EnchantLevel, 0, 0)
		layout.EncodeTradeChange(w, &change)
	}
	w.PatchUint16(countOffset, uint16(written))
	return nil
}

// addedTradeItem is the row of an item added to a trade window.
func addedTradeItem(it TradeItemSnapshot, quantity int, templates *item.Table) (layout.TradeItem, error) {
	tmpl, ok := templates.Get(it.TemplateID)
	if !ok {
		return layout.TradeItem{}, fmt.Errorf("serverpackets: TradeAdd: no template loaded for item template %d", it.TemplateID)
	}
	var row layout.TradeItem
	fillTradeItem(&row, tmpl, it.ObjectID, it.TemplateID, quantity, it.EnchantLevel, 0, 0)
	return row, nil
}

func tradeUpdateMode(tmpl *item.Template, quantity int) uint16 {
	if quantity > 0 && tmpl.Stackable {
		return 3
	}
	return 2
}

// fillTradeItem sets every field of row, an item of the trade, shop and
// warehouse windows.
func fillTradeItem(row *layout.TradeItem, tmpl *item.Template, objectID, templateID int32, count, enchant, custom1, custom2 int) {
	category, subCategory := tmpl.Category()
	row.Category = uint16(category)
	row.ObjectID = objectID
	row.ItemID = templateID
	row.Count = int32(count)
	row.SubCategory = uint16(subCategory)
	row.CustomType1 = uint16(custom1)
	row.BodyPart = int32(tmpl.Slot)
	row.Enchant = uint16(enchant)
	row.CustomType2 = uint16(custom2)
}

type tradeStartItem struct {
	inst *item.Instance
	tmpl *item.Template
}

// knownTradeStartItems pairs each of items with its template, leaving out one
// templates does not hold. Which items may be offered is the caller's choice.
func knownTradeStartItems(items []*item.Instance, templates *item.Table) []tradeStartItem {
	out := make([]tradeStartItem, 0, len(items))
	for _, inst := range items {
		if inst == nil {
			continue
		}
		tmpl, ok := templates.Get(inst.Snapshot().TemplateID)
		if !ok {
			continue
		}
		out = append(out, tradeStartItem{inst: inst, tmpl: tmpl})
	}
	return out
}
