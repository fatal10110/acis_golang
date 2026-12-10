package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	tradeRequestSize       = 4
	addTradeItemSize       = 3 * 4
	tradeDoneSize          = 4
	answerTradeRequestSize = 4
	shortcutRegSize        = 4 * 4
	shortcutDelSize        = 4
	shopBuyRowSize         = 2 * 4
	shopSellRowSize        = 3 * 4
	shopHeaderSize         = 2 * 4
)

// TradeRequest asks another player to open a direct trade.
type TradeRequest struct {
	ObjectID int32
}

// DecodeTradeRequest parses a raw TradeRequest payload (opcode byte
// included).
func DecodeTradeRequest(payload []byte) (TradeRequest, error) {
	r := newReader(payload)
	if r.Remaining() < tradeRequestSize {
		return TradeRequest{}, fmt.Errorf("clientpackets: TradeRequest: need %d bytes, got %d: %w", tradeRequestSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := TradeRequest{ObjectID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return TradeRequest{}, fmt.Errorf("clientpackets: TradeRequest: %w", err)
	}
	return req, nil
}

// EncodeTradeRequest writes the payload DecodeTradeRequest parses.
func EncodeTradeRequest(w *wire.Writer, req TradeRequest) {
	w.WriteUint8(OpcodeTradeRequest)
	w.WriteInt32(req.ObjectID)
}

// AddTradeItem adds one inventory item stack to the active direct-trade
// offer.
type AddTradeItem struct {
	TradeID  int32
	ObjectID int32
	Count    int32
}

// DecodeAddTradeItem parses a raw AddTradeItem payload (opcode byte
// included).
func DecodeAddTradeItem(payload []byte) (AddTradeItem, error) {
	r := newReader(payload)
	if r.Remaining() < addTradeItemSize {
		return AddTradeItem{}, fmt.Errorf("clientpackets: AddTradeItem: need %d bytes, got %d: %w", addTradeItemSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := AddTradeItem{
		TradeID:  r.ReadInt32(),
		ObjectID: r.ReadInt32(),
		Count:    r.ReadInt32(),
	}
	if err := r.Err(); err != nil {
		return AddTradeItem{}, fmt.Errorf("clientpackets: AddTradeItem: %w", err)
	}
	return req, nil
}

// EncodeAddTradeItem writes the payload DecodeAddTradeItem parses.
func EncodeAddTradeItem(w *wire.Writer, req AddTradeItem) {
	w.WriteUint8(OpcodeAddTradeItem)
	writeInt32s(w, req.TradeID, req.ObjectID, req.Count)
}

// TradeDone confirms or cancels the active direct trade.
type TradeDone struct {
	Response int32
}

// DecodeTradeDone parses a raw TradeDone payload (opcode byte included).
func DecodeTradeDone(payload []byte) (TradeDone, error) {
	r := newReader(payload)
	if r.Remaining() < tradeDoneSize {
		return TradeDone{}, fmt.Errorf("clientpackets: TradeDone: need %d bytes, got %d: %w", tradeDoneSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := TradeDone{Response: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return TradeDone{}, fmt.Errorf("clientpackets: TradeDone: %w", err)
	}
	return req, nil
}

// EncodeTradeDone writes the payload DecodeTradeDone parses.
func EncodeTradeDone(w *wire.Writer, req TradeDone) {
	w.WriteUint8(OpcodeTradeDone)
	w.WriteInt32(req.Response)
}

// AnswerTradeRequest accepts or rejects a pending direct-trade request.
type AnswerTradeRequest struct {
	Response int32
}

// DecodeAnswerTradeRequest parses a raw AnswerTradeRequest payload (opcode
// byte included).
func DecodeAnswerTradeRequest(payload []byte) (AnswerTradeRequest, error) {
	r := newReader(payload)
	if r.Remaining() < answerTradeRequestSize {
		return AnswerTradeRequest{}, fmt.Errorf("clientpackets: AnswerTradeRequest: need %d bytes, got %d: %w", answerTradeRequestSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := AnswerTradeRequest{Response: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return AnswerTradeRequest{}, fmt.Errorf("clientpackets: AnswerTradeRequest: %w", err)
	}
	return req, nil
}

// EncodeAnswerTradeRequest writes the payload
// DecodeAnswerTradeRequest parses.
func EncodeAnswerTradeRequest(w *wire.Writer, req AnswerTradeRequest) {
	w.WriteUint8(OpcodeAnswerTradeRequest)
	w.WriteInt32(req.Response)
}

// RequestShortCutReg adds or replaces one client shortcut bar entry.
type RequestShortCutReg struct {
	Type          int32
	Slot          int32
	Page          int32
	ID            int32
	CharacterType int32
}

// DecodeRequestShortCutReg parses a raw RequestShortCutReg payload (opcode
// byte included).
func DecodeRequestShortCutReg(payload []byte) (RequestShortCutReg, error) {
	r := newReader(payload)
	if r.Remaining() < shortcutRegSize {
		return RequestShortCutReg{}, fmt.Errorf("clientpackets: RequestShortCutReg: need %d bytes, got %d: %w", shortcutRegSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestShortCutReg{
		Type: r.ReadInt32(),
	}
	slot := r.ReadInt32()
	req.ID = r.ReadInt32()
	req.CharacterType = r.ReadInt32()
	req.Slot = slot % 12
	req.Page = slot / 12
	if err := r.Err(); err != nil {
		return RequestShortCutReg{}, fmt.Errorf("clientpackets: RequestShortCutReg: %w", err)
	}
	return req, nil
}

// EncodeRequestShortCutReg writes the payload
// DecodeRequestShortCutReg parses.
func EncodeRequestShortCutReg(w *wire.Writer, req RequestShortCutReg) {
	w.WriteUint8(OpcodeRequestShortCutReg)
	writeInt32s(w, req.Type, req.Page*12+req.Slot, req.ID, req.CharacterType)
}

// RequestShortCutDel removes one client shortcut bar entry.
type RequestShortCutDel struct {
	Slot int32
	Page int32
}

// DecodeRequestShortCutDel parses a raw RequestShortCutDel payload (opcode
// byte included).
func DecodeRequestShortCutDel(payload []byte) (RequestShortCutDel, error) {
	r := newReader(payload)
	if r.Remaining() < shortcutDelSize {
		return RequestShortCutDel{}, fmt.Errorf("clientpackets: RequestShortCutDel: need %d bytes, got %d: %w", shortcutDelSize, r.Remaining(), wire.ErrShortPacket)
	}
	slot := r.ReadInt32()
	req := RequestShortCutDel{Slot: slot % 12, Page: slot / 12}
	if err := r.Err(); err != nil {
		return RequestShortCutDel{}, fmt.Errorf("clientpackets: RequestShortCutDel: %w", err)
	}
	return req, nil
}

// EncodeRequestShortCutDel writes the payload
// DecodeRequestShortCutDel parses.
func EncodeRequestShortCutDel(w *wire.Writer, req RequestShortCutDel) {
	w.WriteUint8(OpcodeRequestShortCutDel)
	w.WriteInt32(req.Page*12 + req.Slot)
}

// BuyItemRequest is one requested item/count row in RequestBuyItem.
type BuyItemRequest struct {
	ItemID int32
	Count  int32
}

// RequestBuyItem asks the current merchant context to sell the requested
// item rows from a buylist.
type RequestBuyItem struct {
	ListID int32
	Items  []BuyItemRequest
}

// DecodeRequestBuyItem parses a raw RequestBuyItem payload (opcode byte
// included) of at most maxItems rows (player.InventorySlots.MaxItemInPacket).
func DecodeRequestBuyItem(payload []byte, maxItems int) (RequestBuyItem, error) {
	r := newReader(payload)
	if r.Remaining() < shopHeaderSize {
		return RequestBuyItem{}, fmt.Errorf("clientpackets: RequestBuyItem: need at least %d bytes, got %d: %w", shopHeaderSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestBuyItem{ListID: r.ReadInt32()}
	count := r.ReadInt32()
	if err := validateShopRows("RequestBuyItem", count, maxItems, shopBuyRowSize, r.Remaining()); err != nil {
		return RequestBuyItem{}, discarded(err)
	}
	req.Items = make([]BuyItemRequest, count)
	for i := range req.Items {
		row := BuyItemRequest{ItemID: r.ReadInt32(), Count: r.ReadInt32()}
		if row.ItemID < 1 || row.Count < 1 {
			return RequestBuyItem{}, discarded(fmt.Errorf("clientpackets: RequestBuyItem: invalid row item=%d count=%d", row.ItemID, row.Count))
		}
		req.Items[i] = row
	}
	if err := r.Err(); err != nil {
		return RequestBuyItem{}, fmt.Errorf("clientpackets: RequestBuyItem: %w", err)
	}
	return req, nil
}

// EncodeRequestBuyItem writes the payload DecodeRequestBuyItem parses.
func EncodeRequestBuyItem(w *wire.Writer, req RequestBuyItem) {
	w.WriteUint8(OpcodeRequestBuyItem)
	w.WriteInt32(req.ListID)
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		writeInt32s(w, row.ItemID, row.Count)
	}
}

// maxPreviewItems is the most items one RequestPreviewItem may try on.
const maxPreviewItems = 100

// RequestPreviewItem asks the targeted merchant to show Items of buylist
// ListID worn for a while.
type RequestPreviewItem struct {
	ListID int32
	Items  []int32
}

// DecodeRequestPreviewItem parses a raw RequestPreviewItem payload (opcode
// byte included). A negative item count reads as none; one over
// maxPreviewItems is discarded without reading the rows.
func DecodeRequestPreviewItem(payload []byte) (RequestPreviewItem, error) {
	r := newReader(payload)
	if r.Remaining() < 3*4 {
		return RequestPreviewItem{}, fmt.Errorf("clientpackets: RequestPreviewItem: need at least %d bytes, got %d: %w", 3*4, r.Remaining(), wire.ErrShortPacket)
	}
	r.ReadInt32() // unknown
	req := RequestPreviewItem{ListID: r.ReadInt32()}
	count := max(r.ReadInt32(), 0)
	if count > maxPreviewItems {
		return RequestPreviewItem{}, discarded(fmt.Errorf("clientpackets: RequestPreviewItem: item count %d exceeds max %d", count, maxPreviewItems))
	}
	if r.Remaining() < int(count)*4 {
		return RequestPreviewItem{}, fmt.Errorf("clientpackets: RequestPreviewItem: %d items need %d bytes, got %d: %w", count, count*4, r.Remaining(), wire.ErrShortPacket)
	}
	req.Items = make([]int32, count)
	for i := range req.Items {
		req.Items[i] = r.ReadInt32()
	}
	if err := r.Err(); err != nil {
		return RequestPreviewItem{}, fmt.Errorf("clientpackets: RequestPreviewItem: %w", err)
	}
	return req, nil
}

// EncodeRequestPreviewItem writes the payload
// DecodeRequestPreviewItem parses.
// The leading field, which the decoder drops, is written as zero.
func EncodeRequestPreviewItem(w *wire.Writer, req RequestPreviewItem) {
	w.WriteUint8(OpcodeRequestPreviewItem)
	writeInt32s(w, 0, req.ListID, int32(len(req.Items)))
	writeInt32s(w, req.Items...)
}

// SellItemRequest is one requested object/template/count row in
// RequestSellItem.
type SellItemRequest struct {
	ObjectID int32
	ItemID   int32
	Count    int32
}

// RequestSellItem asks the current merchant context to buy the requested
// inventory rows from the player.
type RequestSellItem struct {
	ListID int32
	Items  []SellItemRequest
}

// DecodeRequestSellItem parses a raw RequestSellItem payload (opcode byte
// included) of at most maxItems rows (player.InventorySlots.MaxItemInPacket).
func DecodeRequestSellItem(payload []byte, maxItems int) (RequestSellItem, error) {
	r := newReader(payload)
	if r.Remaining() < shopHeaderSize {
		return RequestSellItem{}, fmt.Errorf("clientpackets: RequestSellItem: need at least %d bytes, got %d: %w", shopHeaderSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestSellItem{ListID: r.ReadInt32()}
	count := r.ReadInt32()
	if err := validateShopRows("RequestSellItem", count, maxItems, shopSellRowSize, r.Remaining()); err != nil {
		return RequestSellItem{}, discarded(err)
	}
	req.Items = make([]SellItemRequest, count)
	for i := range req.Items {
		row := SellItemRequest{
			ObjectID: r.ReadInt32(),
			ItemID:   r.ReadInt32(),
			Count:    r.ReadInt32(),
		}
		if row.ObjectID < 1 || row.ItemID < 1 || row.Count < 1 {
			return RequestSellItem{}, discarded(fmt.Errorf("clientpackets: RequestSellItem: invalid row object=%d item=%d count=%d", row.ObjectID, row.ItemID, row.Count))
		}
		req.Items[i] = row
	}
	if err := r.Err(); err != nil {
		return RequestSellItem{}, fmt.Errorf("clientpackets: RequestSellItem: %w", err)
	}
	return req, nil
}

// EncodeRequestSellItem writes the payload DecodeRequestSellItem parses.
func EncodeRequestSellItem(w *wire.Writer, req RequestSellItem) {
	w.WriteUint8(OpcodeRequestSellItem)
	w.WriteInt32(req.ListID)
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		writeInt32s(w, row.ObjectID, row.ItemID, row.Count)
	}
}

func validateShopRows(name string, count int32, maxItems, rowSize, remaining int) error {
	if count <= 0 {
		return fmt.Errorf("clientpackets: %s: invalid item count %d", name, count)
	}
	// A buy or sell list longer than the per-packet item cap is refused.
	if int(count) > maxItems {
		return fmt.Errorf("clientpackets: %s: item count %d exceeds max %d", name, count, maxItems)
	}
	// A row-count/remaining-length mismatch (count * row size differs from
	// the bytes left) is a silent decode refusal, not a buffer underflow: it
	// never counts toward the underflow threshold, so this stays unwrapped.
	if int64(count)*int64(rowSize) != int64(remaining) {
		return fmt.Errorf("clientpackets: %s: %d item rows need %d bytes, got %d", name, count, int64(count)*int64(rowSize), remaining)
	}
	return nil
}
