package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/wire"
)

const itemRequestSize = 2 * 4

// ItemRequest identifies one item object and the requested unit count.
type ItemRequest struct {
	ObjectID int32
	Count    int32
}

// SendWarehouseDepositList asks to move inventory items into the active
// warehouse.
type SendWarehouseDepositList struct {
	Items []ItemRequest
}

// SendWarehouseWithdrawList asks to move active-warehouse items into the
// inventory.
type SendWarehouseWithdrawList struct {
	Items []ItemRequest
}

// RequestPackageSendableItemList asks which inventory items can be sent as
// freight to ObjectID.
type RequestPackageSendableItemList struct {
	ObjectID int32
}

// RequestPackageSend asks to send inventory items as freight to ObjectID.
type RequestPackageSend struct {
	ObjectID int32
	Items    []ItemRequest
}

// DecodeSendWarehouseDepositList parses a raw SendWarehouseDepositList
// payload (opcode byte included) of at most maxItems rows
// (player.InventorySlots.MaxItemInPacket).
func DecodeSendWarehouseDepositList(payload []byte, maxItems int) (SendWarehouseDepositList, error) {
	items, err := decodeExactItemRequestBatch(payload, "SendWarehouseDepositList", maxItems)
	if err != nil {
		return SendWarehouseDepositList{}, err
	}
	return SendWarehouseDepositList{Items: items}, nil
}

// EncodeSendWarehouseDepositList writes the payload
// DecodeSendWarehouseDepositList parses.
func EncodeSendWarehouseDepositList(w *wire.Writer, req SendWarehouseDepositList) {
	w.WriteUint8(OpcodeSendWarehouseDeposit)
	writeItemRequests(w, req.Items)
}

// DecodeSendWarehouseWithdrawList parses a raw SendWarehouseWithdrawList
// payload (opcode byte included) of at most maxItems rows
// (player.InventorySlots.MaxItemInPacket).
func DecodeSendWarehouseWithdrawList(payload []byte, maxItems int) (SendWarehouseWithdrawList, error) {
	items, err := decodeExactItemRequestBatch(payload, "SendWarehouseWithdrawList", maxItems)
	if err != nil {
		return SendWarehouseWithdrawList{}, err
	}
	return SendWarehouseWithdrawList{Items: items}, nil
}

// EncodeSendWarehouseWithdrawList writes the payload
// DecodeSendWarehouseWithdrawList parses.
func EncodeSendWarehouseWithdrawList(w *wire.Writer, req SendWarehouseWithdrawList) {
	w.WriteUint8(OpcodeSendWarehouseWithdraw)
	writeItemRequests(w, req.Items)
}

// DecodeRequestPackageSendableItemList parses a raw
// RequestPackageSendableItemList payload (opcode byte included).
func DecodeRequestPackageSendableItemList(payload []byte) (RequestPackageSendableItemList, error) {
	r := newReader(payload)
	if r.Remaining() < 4 {
		return RequestPackageSendableItemList{}, fmt.Errorf("clientpackets: RequestPackageSendableItemList: need 4 bytes, got %d: %w", r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestPackageSendableItemList{ObjectID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestPackageSendableItemList{}, fmt.Errorf("clientpackets: RequestPackageSendableItemList: %w", err)
	}
	return req, nil
}

// EncodeRequestPackageSendableItemList writes the payload
// DecodeRequestPackageSendableItemList parses.
func EncodeRequestPackageSendableItemList(w *wire.Writer, req RequestPackageSendableItemList) {
	w.WriteUint8(OpcodeRequestPackageItemList)
	w.WriteInt32(req.ObjectID)
}

// DecodeRequestPackageSend parses a raw RequestPackageSend payload (opcode
// byte included) of at most maxItems rows
// (player.InventorySlots.MaxItemInPacket).
func DecodeRequestPackageSend(payload []byte, maxItems int) (RequestPackageSend, error) {
	r := newReader(payload)
	if r.Remaining() < 8 {
		return RequestPackageSend{}, fmt.Errorf("clientpackets: RequestPackageSend: need 8 bytes, got %d: %w", r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestPackageSend{ObjectID: r.ReadInt32()}
	count := r.ReadInt32()
	// A count below zero or above the per-packet item cap discards the
	// request before any row is read: neither is a buffer underflow, so
	// neither counts toward the underflow threshold. Only a count inside
	// that range can genuinely underflow reading its rows below.
	if count < 0 {
		return RequestPackageSend{}, discarded(fmt.Errorf("clientpackets: RequestPackageSend: negative item count %d", count))
	}
	if int(count) > maxItems {
		return RequestPackageSend{}, discarded(fmt.Errorf("clientpackets: RequestPackageSend: item count %d exceeds max %d", count, maxItems))
	}
	if r.Remaining() < int(count)*itemRequestSize {
		return RequestPackageSend{}, fmt.Errorf("clientpackets: RequestPackageSend: need %d item bytes, got %d: %w", int(count)*itemRequestSize, r.Remaining(), wire.ErrShortPacket)
	}
	req.Items = make([]ItemRequest, int(count))
	for i := range req.Items {
		req.Items[i] = ItemRequest{ObjectID: r.ReadInt32(), Count: r.ReadInt32()}
	}
	if err := r.Err(); err != nil {
		return RequestPackageSend{}, fmt.Errorf("clientpackets: RequestPackageSend: %w", err)
	}
	return req, nil
}

// EncodeRequestPackageSend writes the payload
// DecodeRequestPackageSend parses.
func EncodeRequestPackageSend(w *wire.Writer, req RequestPackageSend) {
	w.WriteUint8(OpcodeRequestPackageSend)
	w.WriteInt32(req.ObjectID)
	writeItemRequests(w, req.Items)
}

func decodeExactItemRequestBatch(payload []byte, name string, maxItems int) ([]ItemRequest, error) {
	r := newReader(payload)
	if r.Remaining() < 4 {
		return nil, fmt.Errorf("clientpackets: %s: need 4 bytes, got %d: %w", name, r.Remaining(), wire.ErrShortPacket)
	}
	count := r.ReadInt32()
	if count <= 0 {
		return nil, discarded(fmt.Errorf("clientpackets: %s: invalid item count %d", name, count))
	}
	if int(count) > maxItems {
		return nil, discarded(fmt.Errorf("clientpackets: %s: item count %d exceeds max %d", name, count, maxItems))
	}
	// A row-count/remaining-length mismatch (count * row size differs from
	// the bytes left) is a silent decode refusal, not a buffer underflow: it
	// never counts toward the underflow threshold, so this stays unwrapped.
	if r.Remaining() != int(count)*itemRequestSize {
		return nil, discarded(fmt.Errorf("clientpackets: %s: item bytes = %d, want %d", name, r.Remaining(), int(count)*itemRequestSize))
	}

	items := make([]ItemRequest, int(count))
	for i := range items {
		items[i] = ItemRequest{ObjectID: r.ReadInt32(), Count: r.ReadInt32()}
		if items[i].ObjectID < 1 || items[i].Count < 0 {
			return nil, discarded(fmt.Errorf("clientpackets: %s: invalid item request %+v", name, items[i]))
		}
	}
	if err := r.Err(); err != nil {
		return nil, fmt.Errorf("clientpackets: %s: %w", name, err)
	}
	return items, nil
}

func writeItemRequests(w *wire.Writer, items []ItemRequest) {
	w.WriteInt32(int32(len(items)))
	for _, row := range items {
		writeInt32s(w, row.ObjectID, row.Count)
	}
}
