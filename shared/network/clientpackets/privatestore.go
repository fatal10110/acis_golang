package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Private store and workshop opcodes.
const (
	OpcodeRequestPrivateStoreManageSell = opcode.GameClientRequestPrivateStoreManageSell
	OpcodeSetPrivateStoreListSell       = opcode.GameClientSetPrivateStoreListSell
	OpcodeRequestPrivateStoreQuitSell   = opcode.GameClientRequestPrivateStoreQuitSell
	OpcodeSetPrivateStoreMsgSell        = opcode.GameClientSetPrivateStoreMsgSell
	OpcodeRequestPrivateStoreBuy        = opcode.GameClientRequestPrivateStoreBuy
	OpcodeRequestPrivateStoreManageBuy  = opcode.GameClientRequestPrivateStoreManageBuy
	OpcodeSetPrivateStoreListBuy        = opcode.GameClientSetPrivateStoreListBuy
	OpcodeRequestPrivateStoreQuitBuy    = opcode.GameClientRequestPrivateStoreQuitBuy
	OpcodeSetPrivateStoreMsgBuy         = opcode.GameClientSetPrivateStoreMsgBuy
	OpcodeRequestPrivateStoreSell       = opcode.GameClientRequestPrivateStoreSell
	OpcodeRequestRecipeShopMessageSet   = opcode.GameClientRequestRecipeShopMessageSet
	OpcodeRequestRecipeShopListSet      = opcode.GameClientRequestRecipeShopListSet
	OpcodeRequestRecipeShopManageQuit   = opcode.GameClientRequestRecipeShopManageQuit
	OpcodeRequestRecipeShopMakeInfo     = opcode.GameClientRequestRecipeShopMakeInfo
	OpcodeRequestRecipeShopMakeItem     = opcode.GameClientRequestRecipeShopMakeItem
	OpcodeRequestRecipeShopManagePrev   = opcode.GameClientRequestRecipeShopManagePrev
)

const (
	storeSellRowSize        = 3 * 4
	storeBuyRowSize         = 4 + 2 + 2 + 4 + 4
	storePurchaseRowSize    = 3 * 4
	storeSaleRowSize        = 4 + 4 + 2 + 2 + 4 + 4
	recipeShopRowSize       = 2 * 4
	recipeShopMakeInfoSize  = 2 * 4
	recipeShopMakeItemSize  = 3 * 4
	privateStoreHeaderSize  = 4
	privateStoreDealHeader  = 2 * 4
	setPrivateStoreSellHead = 2 * 4
)

// StoreSellRow is one row of SetPrivateStoreListSell.
type StoreSellRow struct {
	ObjectID int32
	Count    int32
	Price    int32
}

// SetPrivateStoreListSell lists items for sale. Items is nil when the
// packet's row count is out of range or disagrees with its length.
type SetPrivateStoreListSell struct {
	Packaged bool
	Items    []StoreSellRow
}

// DecodeSetPrivateStoreListSell parses a raw SetPrivateStoreListSell
// payload (opcode byte included) of at most maxItems rows
// (player.InventorySlots.MaxItemInPacket).
func DecodeSetPrivateStoreListSell(payload []byte, maxItems int) (SetPrivateStoreListSell, error) {
	r := newReader(payload)
	if r.Remaining() < setPrivateStoreSellHead {
		return SetPrivateStoreListSell{}, fmt.Errorf("clientpackets: SetPrivateStoreListSell: need %d bytes, got %d: %w", setPrivateStoreSellHead, r.Remaining(), wire.ErrShortPacket)
	}
	req := SetPrivateStoreListSell{Packaged: r.ReadInt32() == 1}
	count := r.ReadInt32()
	if !storeRowsFit(count, 1, maxItems, storeSellRowSize, r.Remaining()) {
		return req, nil
	}
	req.Items = make([]StoreSellRow, count)
	for i := range req.Items {
		req.Items[i] = StoreSellRow{ObjectID: r.ReadInt32(), Count: r.ReadInt32(), Price: r.ReadInt32()}
	}
	if err := r.Err(); err != nil {
		return SetPrivateStoreListSell{}, fmt.Errorf("clientpackets: SetPrivateStoreListSell: %w", err)
	}
	return req, nil
}

// EncodeSetPrivateStoreListSell writes the payload
// DecodeSetPrivateStoreListSell parses.
func EncodeSetPrivateStoreListSell(w *wire.Writer, req SetPrivateStoreListSell) {
	w.WriteUint8(OpcodeSetPrivateStoreListSell)
	w.WriteInt32(wire.BoolInt32(req.Packaged))
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		writeInt32s(w, row.ObjectID, row.Count, row.Price)
	}
}

// StoreBuyRow is one row of SetPrivateStoreListBuy.
type StoreBuyRow struct {
	ItemID  int32
	Enchant int
	Count   int32
	Price   int32
}

// SetPrivateStoreListBuy lists items to buy. Items is nil when the packet's
// row count is out of range or disagrees with its length.
type SetPrivateStoreListBuy struct {
	Items []StoreBuyRow
}

// DecodeSetPrivateStoreListBuy parses a raw SetPrivateStoreListBuy payload
// (opcode byte included) of at most maxItems rows.
func DecodeSetPrivateStoreListBuy(payload []byte, maxItems int) (SetPrivateStoreListBuy, error) {
	r := newReader(payload)
	if r.Remaining() < privateStoreHeaderSize {
		return SetPrivateStoreListBuy{}, fmt.Errorf("clientpackets: SetPrivateStoreListBuy: need %d bytes, got %d: %w", privateStoreHeaderSize, r.Remaining(), wire.ErrShortPacket)
	}
	count := r.ReadInt32()
	var req SetPrivateStoreListBuy
	if !storeRowsFit(count, 1, maxItems, storeBuyRowSize, r.Remaining()) {
		return req, nil
	}
	req.Items = make([]StoreBuyRow, count)
	for i := range req.Items {
		row := StoreBuyRow{ItemID: r.ReadInt32(), Enchant: int(r.ReadUint16())}
		r.ReadUint16()
		row.Count = r.ReadInt32()
		row.Price = r.ReadInt32()
		req.Items[i] = row
	}
	if err := r.Err(); err != nil {
		return SetPrivateStoreListBuy{}, fmt.Errorf("clientpackets: SetPrivateStoreListBuy: %w", err)
	}
	return req, nil
}

// EncodeSetPrivateStoreListBuy writes the payload
// DecodeSetPrivateStoreListBuy parses.
func EncodeSetPrivateStoreListBuy(w *wire.Writer, req SetPrivateStoreListBuy) {
	w.WriteUint8(OpcodeSetPrivateStoreListBuy)
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		w.WriteInt32(row.ItemID)
		w.WriteUint16(uint16(row.Enchant))
		w.WriteUint16(0)
		writeInt32s(w, row.Count, row.Price)
	}
}

// StorePurchaseRow is one row of RequestPrivateStoreBuy.
type StorePurchaseRow struct {
	ObjectID int32
	Count    int32
	Price    int32
}

// RequestPrivateStoreBuy buys from StoreID's sell store. Items is nil when
// the row count is out of range or disagrees with the packet's length, or a
// row names an object id or count below 1 or a negative price.
type RequestPrivateStoreBuy struct {
	StoreID int32
	Items   []StorePurchaseRow
}

// DecodeRequestPrivateStoreBuy parses a raw RequestPrivateStoreBuy payload
// (opcode byte included) of at most maxItems rows.
func DecodeRequestPrivateStoreBuy(payload []byte, maxItems int) (RequestPrivateStoreBuy, error) {
	r := newReader(payload)
	if r.Remaining() < privateStoreDealHeader {
		return RequestPrivateStoreBuy{}, fmt.Errorf("clientpackets: RequestPrivateStoreBuy: need %d bytes, got %d: %w", privateStoreDealHeader, r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestPrivateStoreBuy{StoreID: r.ReadInt32()}
	count := r.ReadInt32()
	if !storeRowsFit(count, 1, maxItems, storePurchaseRowSize, r.Remaining()) {
		return req, nil
	}
	items := make([]StorePurchaseRow, count)
	valid := true
	for i := range items {
		row := StorePurchaseRow{ObjectID: r.ReadInt32(), Count: r.ReadInt32(), Price: r.ReadInt32()}
		if row.ObjectID < 1 || row.Count < 1 || row.Price < 0 {
			valid = false
			break
		}
		items[i] = row
	}
	if err := r.Err(); err != nil {
		return RequestPrivateStoreBuy{}, fmt.Errorf("clientpackets: RequestPrivateStoreBuy: %w", err)
	}
	if valid {
		req.Items = items
	}
	return req, nil
}

// EncodeRequestPrivateStoreBuy writes the payload
// DecodeRequestPrivateStoreBuy parses.
func EncodeRequestPrivateStoreBuy(w *wire.Writer, req RequestPrivateStoreBuy) {
	w.WriteUint8(OpcodeRequestPrivateStoreBuy)
	w.WriteInt32(req.StoreID)
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		writeInt32s(w, row.ObjectID, row.Count, row.Price)
	}
}

// StoreSaleRow is one row of RequestPrivateStoreSell.
type StoreSaleRow struct {
	ObjectID int32
	ItemID   int32
	Enchant  int
	Count    int32
	Price    int32
}

// RequestPrivateStoreSell sells into StoreID's buy store. Items is nil when
// the row count is out of range or disagrees with the packet's length, or a
// row names an object id, item id or count below 1 or a negative price.
type RequestPrivateStoreSell struct {
	StoreID int32
	Items   []StoreSaleRow
}

// DecodeRequestPrivateStoreSell parses a raw RequestPrivateStoreSell
// payload (opcode byte included) of at most maxItems rows.
func DecodeRequestPrivateStoreSell(payload []byte, maxItems int) (RequestPrivateStoreSell, error) {
	r := newReader(payload)
	if r.Remaining() < privateStoreDealHeader {
		return RequestPrivateStoreSell{}, fmt.Errorf("clientpackets: RequestPrivateStoreSell: need %d bytes, got %d: %w", privateStoreDealHeader, r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestPrivateStoreSell{StoreID: r.ReadInt32()}
	count := r.ReadInt32()
	if !storeRowsFit(count, 1, maxItems, storeSaleRowSize, r.Remaining()) {
		return req, nil
	}
	items := make([]StoreSaleRow, count)
	valid := true
	for i := range items {
		row := StoreSaleRow{ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), Enchant: int(r.ReadUint16())}
		r.ReadUint16()
		row.Count = r.ReadInt32()
		row.Price = r.ReadInt32()
		if row.ObjectID < 1 || row.ItemID < 1 || row.Count < 1 || row.Price < 0 {
			valid = false
			break
		}
		items[i] = row
	}
	if err := r.Err(); err != nil {
		return RequestPrivateStoreSell{}, fmt.Errorf("clientpackets: RequestPrivateStoreSell: %w", err)
	}
	if valid {
		req.Items = items
	}
	return req, nil
}

// EncodeRequestPrivateStoreSell writes the payload
// DecodeRequestPrivateStoreSell parses.
func EncodeRequestPrivateStoreSell(w *wire.Writer, req RequestPrivateStoreSell) {
	w.WriteUint8(OpcodeRequestPrivateStoreSell)
	w.WriteInt32(req.StoreID)
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		writeInt32s(w, row.ObjectID, row.ItemID)
		w.WriteUint16(uint16(row.Enchant))
		w.WriteUint16(0)
		writeInt32s(w, row.Count, row.Price)
	}
}

// StoreMessage carries a store title or workshop name
// (SetPrivateStoreMsgSell, SetPrivateStoreMsgBuy, RequestRecipeShopMessageSet).
type StoreMessage struct {
	Text string
}

// DecodeStoreMessage parses a raw store title or workshop name payload
// (opcode byte included).
func DecodeStoreMessage(payload []byte) (StoreMessage, error) {
	r := newReader(payload)
	req := StoreMessage{Text: r.ReadString()}
	if err := r.Err(); err != nil {
		return StoreMessage{}, fmt.Errorf("clientpackets: store message: %w", err)
	}
	return req, nil
}

// EncodeStoreMessage writes the payload DecodeStoreMessage parses.
// op is OpcodeSetPrivateStoreMsgSell, OpcodeSetPrivateStoreMsgBuy or
// OpcodeRequestRecipeShopMessageSet.
func EncodeStoreMessage(w *wire.Writer, req StoreMessage, op byte) {
	w.WriteUint8(op)
	w.WriteString(req.Text)
}

// RecipeShopRow is one row of RequestRecipeShopListSet.
type RecipeShopRow struct {
	RecipeID int32
	Cost     int32
}

// RequestRecipeShopListSet sets the workshop's recipes. A row count out of
// range or disagreeing with the packet's length reads as no rows.
type RequestRecipeShopListSet struct {
	Items []RecipeShopRow
}

// DecodeRequestRecipeShopListSet parses a raw RequestRecipeShopListSet
// payload (opcode byte included) of at most maxItems rows.
func DecodeRequestRecipeShopListSet(payload []byte, maxItems int) (RequestRecipeShopListSet, error) {
	r := newReader(payload)
	if r.Remaining() < privateStoreHeaderSize {
		return RequestRecipeShopListSet{}, fmt.Errorf("clientpackets: RequestRecipeShopListSet: need %d bytes, got %d: %w", privateStoreHeaderSize, r.Remaining(), wire.ErrShortPacket)
	}
	count := r.ReadInt32()
	var req RequestRecipeShopListSet
	if !storeRowsFit(count, 0, maxItems, recipeShopRowSize, r.Remaining()) {
		return req, nil
	}
	req.Items = make([]RecipeShopRow, count)
	for i := range req.Items {
		req.Items[i] = RecipeShopRow{RecipeID: r.ReadInt32(), Cost: r.ReadInt32()}
	}
	if err := r.Err(); err != nil {
		return RequestRecipeShopListSet{}, fmt.Errorf("clientpackets: RequestRecipeShopListSet: %w", err)
	}
	return req, nil
}

// EncodeRequestRecipeShopListSet writes the payload
// DecodeRequestRecipeShopListSet parses.
func EncodeRequestRecipeShopListSet(w *wire.Writer, req RequestRecipeShopListSet) {
	w.WriteUint8(OpcodeRequestRecipeShopListSet)
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		writeInt32s(w, row.RecipeID, row.Cost)
	}
}

// RequestRecipeShopMakeInfo asks a workshop's craft window for RecipeID.
type RequestRecipeShopMakeInfo struct {
	CrafterID int32
	RecipeID  int32
}

// DecodeRequestRecipeShopMakeInfo parses a raw RequestRecipeShopMakeInfo
// payload (opcode byte included).
func DecodeRequestRecipeShopMakeInfo(payload []byte) (RequestRecipeShopMakeInfo, error) {
	r := newReader(payload)
	if r.Remaining() < recipeShopMakeInfoSize {
		return RequestRecipeShopMakeInfo{}, fmt.Errorf("clientpackets: RequestRecipeShopMakeInfo: need %d bytes, got %d: %w", recipeShopMakeInfoSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestRecipeShopMakeInfo{CrafterID: r.ReadInt32(), RecipeID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestRecipeShopMakeInfo{}, fmt.Errorf("clientpackets: RequestRecipeShopMakeInfo: %w", err)
	}
	return req, nil
}

// EncodeRequestRecipeShopMakeInfo writes the payload
// DecodeRequestRecipeShopMakeInfo parses.
func EncodeRequestRecipeShopMakeInfo(w *wire.Writer, req RequestRecipeShopMakeInfo) {
	w.WriteUint8(OpcodeRequestRecipeShopMakeInfo)
	writeInt32s(w, req.CrafterID, req.RecipeID)
}

// RequestRecipeShopMakeItem orders a craft of RecipeID from a workshop.
type RequestRecipeShopMakeItem struct {
	CrafterID int32
	RecipeID  int32
}

// DecodeRequestRecipeShopMakeItem parses a raw RequestRecipeShopMakeItem
// payload (opcode byte included). Its trailing field is read and unused.
func DecodeRequestRecipeShopMakeItem(payload []byte) (RequestRecipeShopMakeItem, error) {
	r := newReader(payload)
	if r.Remaining() < recipeShopMakeItemSize {
		return RequestRecipeShopMakeItem{}, fmt.Errorf("clientpackets: RequestRecipeShopMakeItem: need %d bytes, got %d: %w", recipeShopMakeItemSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestRecipeShopMakeItem{CrafterID: r.ReadInt32(), RecipeID: r.ReadInt32()}
	r.ReadInt32()
	if err := r.Err(); err != nil {
		return RequestRecipeShopMakeItem{}, fmt.Errorf("clientpackets: RequestRecipeShopMakeItem: %w", err)
	}
	return req, nil
}

// EncodeRequestRecipeShopMakeItem writes the payload
// DecodeRequestRecipeShopMakeItem parses.
// The trailing field, which the decoder drops, is written as zero.
func EncodeRequestRecipeShopMakeItem(w *wire.Writer, req RequestRecipeShopMakeItem) {
	w.WriteUint8(OpcodeRequestRecipeShopMakeItem)
	writeInt32s(w, req.CrafterID, req.RecipeID, 0)
}

// storeRowsFit reports whether a store packet's row count lies within
// [minCount, maxItems] and its rows fill exactly the remaining bytes.
func storeRowsFit(count int32, minCount, maxItems, rowSize, remaining int) bool {
	return count >= int32(minCount) && int(count) <= maxItems && int(count)*rowSize == remaining
}
