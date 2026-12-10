package serverpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/buylist"
	"github.com/fatal10110/acis_golang/shared/commons"
	"github.com/fatal10110/acis_golang/shared/model/item"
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
	w := newFrameWriter(OpcodeBuyList)
	if err := writeBuyList(w, list, count, currentMoney, taxRate, siegeGuardsPriceRate, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeBuyList(w *wire.Writer, list buylist.List, count func(buylist.Product) int, currentMoney int, taxRate, siegeGuardsPriceRate float64, templates *item.Table) error {
	w.WriteInt32(int32(currentMoney))
	w.WriteInt32(int32(list.ID))
	countOffset, err := reserveUint16Count(w, len(list.Products))
	if err != nil {
		return err
	}
	counted := 0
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
		writeShopItem(w, tmpl, product.ItemID, product.ItemID, max(stock, 0), 0, 0, 0, commons.TruncInt32Sat(price))
	}
	w.PatchUint16(countOffset, uint16(counted))
	return nil
}

// FrameSellList builds the SellList packet for items the player can offer
// to a merchant. An item whose template templates no longer holds (one a
// reload removed) is left out.
func FrameSellList(currentMoney int, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newFrameWriter(OpcodeSellList)
	if err := writeSellList(w, currentMoney, items, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeSellList(w *wire.Writer, currentMoney int, items []*item.Instance, templates *item.Table) error {
	w.WriteInt32(int32(currentMoney))
	w.WriteInt32(0)
	countOffset, err := reserveUint16Count(w, len(items))
	if err != nil {
		return err
	}
	var written int
	for _, inst := range items {
		st := inst.Snapshot()
		tmpl, ok := templates.Get(st.TemplateID)
		if !ok {
			continue
		}
		writeShopItem(w, tmpl, st.ObjectID, st.TemplateID, st.Count, st.EnchantLevel, st.CustomType1, st.CustomType2, tmpl.ReferencePrice/2)
		written++
	}
	w.PatchUint16(countOffset, uint16(written))
	return nil
}

// FrameSendTradeRequest builds the packet asking the receiver to accept a
// direct-trade request from senderID.
func FrameSendTradeRequest(senderID int32) wire.Frame {
	w := newFrameWriter(OpcodeSendTradeRequest)
	w.WriteInt32(senderID)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSendTradeDone builds the final direct-trade result packet.
func FrameSendTradeDone(success bool) wire.Frame {
	w := newFrameWriter(OpcodeSendTradeDone)
	w.WriteInt32(boolInt32(success))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTradePressOwnOk builds the packet marking the local player's trade
// confirmation.
func FrameTradePressOwnOk() wire.Frame {
	w := newFrameWriter(OpcodeTradePressOwnOk)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTradePressOtherOk builds the packet marking the trade partner's
// confirmation.
func FrameTradePressOtherOk() wire.Frame {
	w := newFrameWriter(OpcodeTradePressOtherOk)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTradeStart builds the initial direct-trade item list. An item whose
// template templates no longer holds (one a reload removed) is left out.
func FrameTradeStart(partnerID int32, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newFrameWriter(OpcodeTradeStart)
	if err := writeTradeStart(w, partnerID, items, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeTradeStart(w *wire.Writer, partnerID int32, items []*item.Instance, templates *item.Table) error {
	available := availableTradeStartItems(items, templates)
	w.WriteInt32(partnerID)
	count, err := wire.Uint16Count(len(available))
	if err != nil {
		return err
	}
	w.WriteUint16(count)
	for _, row := range available {
		inst := row.inst
		tmpl := row.tmpl
		st := inst.Snapshot()
		writeTradeItem(w, tmpl, st.ObjectID, st.TemplateID, st.Count, st.EnchantLevel, st.CustomType1, st.CustomType2)
	}
	return nil
}

// FrameTradeOwnAdd builds the direct-trade row for an item the local player
// added.
func FrameTradeOwnAdd(it TradeItemSnapshot, quantity int, templates *item.Table) (wire.Frame, error) {
	return frameTradeAdd(OpcodeTradeOwnAdd, it, quantity, templates)
}

// FrameTradeOtherAdd builds the direct-trade row for an item the trade
// partner added.
func FrameTradeOtherAdd(it TradeItemSnapshot, quantity int, templates *item.Table) (wire.Frame, error) {
	return frameTradeAdd(OpcodeTradeOtherAdd, it, quantity, templates)
}

// FrameTradeUpdate builds a one-row direct-trade availability update.
func FrameTradeUpdate(it TradeItemSnapshot, quantity int, templates *item.Table) (wire.Frame, error) {
	w := newFrameWriter(OpcodeTradeUpdate)
	tmpl, ok := templates.Get(it.TemplateID)
	if !ok {
		releaseFrameWriter(w)
		return wire.Frame{}, fmt.Errorf("serverpackets: TradeUpdate: no template loaded for item template %d", it.TemplateID)
	}
	w.WriteUint16(1)
	w.WriteUint16(tradeUpdateMode(tmpl, quantity))
	writeTradeItem(w, tmpl, it.ObjectID, it.TemplateID, quantity, it.EnchantLevel, 0, 0)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FrameTradeItemUpdate builds the full direct-trade availability refresh.
// An entry whose template templates no longer holds (one a reload removed)
// is left out.
func FrameTradeItemUpdate(entries []TradeItemUpdateEntry, templates *item.Table) (wire.Frame, error) {
	w := newFrameWriter(OpcodeTradeItemUpdate)
	if err := writeTradeItemUpdate(w, entries, templates); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeTradeItemUpdate(w *wire.Writer, entries []TradeItemUpdateEntry, templates *item.Table) error {
	countOffset, err := reserveUint16Count(w, len(entries))
	if err != nil {
		return err
	}
	var written int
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
		mode := uint16(2)
		if stackable {
			mode = 3
		}
		w.WriteUint16(mode)
		writeTradeItem(w, tmpl, entry.Item.ObjectID, entry.Item.TemplateID, available, entry.Item.EnchantLevel, 0, 0)
	}
	w.PatchUint16(countOffset, uint16(written))
	return nil
}

func frameTradeAdd(opcode byte, it TradeItemSnapshot, quantity int, templates *item.Table) (wire.Frame, error) {
	w := newFrameWriter(opcode)
	tmpl, ok := templates.Get(it.TemplateID)
	if !ok {
		releaseFrameWriter(w)
		return wire.Frame{}, fmt.Errorf("serverpackets: TradeAdd: no template loaded for item template %d", it.TemplateID)
	}
	w.WriteUint16(1)
	writeTradeItem(w, tmpl, it.ObjectID, it.TemplateID, quantity, it.EnchantLevel, 0, 0)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func tradeUpdateMode(tmpl *item.Template, quantity int) uint16 {
	if quantity > 0 && tmpl.Stackable {
		return 3
	}
	return 2
}

func writeShopItem(w *wire.Writer, tmpl *item.Template, objectID, templateID int32, count, enchant, custom1, custom2 int, price int32) {
	category, subCategory := tmpl.Category()
	w.WriteUint16(uint16(category))
	w.WriteInt32(objectID)
	w.WriteInt32(templateID)
	w.WriteInt32(int32(count))
	w.WriteUint16(uint16(subCategory))
	w.WriteUint16(uint16(custom1))
	w.WriteInt32(int32(tmpl.Slot))
	w.WriteUint16(uint16(enchant))
	w.WriteUint16(uint16(custom2))
	w.WriteUint16(0)
	w.WriteInt32(price)
}

func writeTradeItem(w *wire.Writer, tmpl *item.Template, objectID, templateID int32, count, enchant, custom1, custom2 int) {
	category, subCategory := tmpl.Category()
	w.WriteUint16(uint16(category))
	w.WriteInt32(objectID)
	w.WriteInt32(templateID)
	w.WriteInt32(int32(count))
	w.WriteUint16(uint16(subCategory))
	w.WriteUint16(uint16(custom1))
	w.WriteInt32(int32(tmpl.Slot))
	w.WriteUint16(uint16(enchant))
	w.WriteUint16(uint16(custom2))
	w.WriteUint16(0)
}

type tradeStartItem struct {
	inst *item.Instance
	tmpl *item.Template
}

func availableTradeStartItems(items []*item.Instance, templates *item.Table) []tradeStartItem {
	out := make([]tradeStartItem, 0, len(items))
	for _, inst := range items {
		if inst == nil {
			continue
		}
		st := inst.Snapshot()
		if st.Location != item.LocationInventory {
			continue
		}
		tmpl, ok := templates.Get(st.TemplateID)
		if !ok || !inst.Tradable(tmpl) || inst.QuestItem(tmpl) {
			continue
		}
		out = append(out, tradeStartItem{inst: inst, tmpl: tmpl})
	}
	return out
}
