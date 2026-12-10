package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Symbol maker window opcodes.
const (
	OpcodeRequestHennaItemList    = opcode.GameClientRequestHennaItemList
	OpcodeRequestHennaItemInfo    = opcode.GameClientRequestHennaItemInfo
	OpcodeRequestHennaEquip       = opcode.GameClientRequestHennaEquip
	OpcodeRequestHennaUnequipList = opcode.GameClientRequestHennaUnequipList
	OpcodeRequestHennaUnequipInfo = opcode.GameClientRequestHennaUnequipInfo
	OpcodeRequestHennaUnequip     = opcode.GameClientRequestHennaUnequip
)

// RequestHennaItemList asks for the draw window again. Its one int32 has no
// known meaning and is read and ignored.
type RequestHennaItemList struct{}

// DecodeRequestHennaItemList parses a raw RequestHennaItemList payload
// (opcode byte included).
func DecodeRequestHennaItemList(payload []byte) (RequestHennaItemList, error) {
	_, err := decodeHennaInt(payload, "RequestHennaItemList")
	return RequestHennaItemList{}, err
}

// EncodeRequestHennaItemList writes the payload
// DecodeRequestHennaItemList parses.
// The one field, which the decoder drops, is written as zero.
func EncodeRequestHennaItemList(w *wire.Writer, _ RequestHennaItemList) {
	w.WriteUint8(OpcodeRequestHennaItemList)
	w.WriteInt32(0)
}

// RequestHennaUnequipList asks for the deletion window again. Its one int32
// has no known meaning and is read and ignored.
type RequestHennaUnequipList struct{}

// DecodeRequestHennaUnequipList parses a raw RequestHennaUnequipList
// payload (opcode byte included).
func DecodeRequestHennaUnequipList(payload []byte) (RequestHennaUnequipList, error) {
	_, err := decodeHennaInt(payload, "RequestHennaUnequipList")
	return RequestHennaUnequipList{}, err
}

// EncodeRequestHennaUnequipList writes the payload
// DecodeRequestHennaUnequipList parses.
// The one field, which the decoder drops, is written as zero.
func EncodeRequestHennaUnequipList(w *wire.Writer, _ RequestHennaUnequipList) {
	w.WriteUint8(OpcodeRequestHennaUnequipList)
	w.WriteInt32(0)
}

// RequestHennaSymbol is a symbol maker request naming one symbol:
// RequestHennaItemInfo, RequestHennaEquip, RequestHennaUnequipInfo and
// RequestHennaUnequip all carry just its id.
type RequestHennaSymbol struct {
	SymbolID int32
}

// DecodeRequestHennaItemInfo parses a raw RequestHennaItemInfo payload
// (opcode byte included).
func DecodeRequestHennaItemInfo(payload []byte) (RequestHennaSymbol, error) {
	id, err := decodeHennaInt(payload, "RequestHennaItemInfo")
	return RequestHennaSymbol{SymbolID: id}, err
}

// EncodeRequestHennaItemInfo writes the payload
// DecodeRequestHennaItemInfo parses.
func EncodeRequestHennaItemInfo(w *wire.Writer, req RequestHennaSymbol) {
	w.WriteUint8(OpcodeRequestHennaItemInfo)
	w.WriteInt32(req.SymbolID)
}

// DecodeRequestHennaEquip parses a raw RequestHennaEquip payload (opcode
// byte included).
func DecodeRequestHennaEquip(payload []byte) (RequestHennaSymbol, error) {
	id, err := decodeHennaInt(payload, "RequestHennaEquip")
	return RequestHennaSymbol{SymbolID: id}, err
}

// EncodeRequestHennaEquip writes the payload DecodeRequestHennaEquip parses.
func EncodeRequestHennaEquip(w *wire.Writer, req RequestHennaSymbol) {
	w.WriteUint8(OpcodeRequestHennaEquip)
	w.WriteInt32(req.SymbolID)
}

// DecodeRequestHennaUnequipInfo parses a raw RequestHennaUnequipInfo
// payload (opcode byte included).
func DecodeRequestHennaUnequipInfo(payload []byte) (RequestHennaSymbol, error) {
	id, err := decodeHennaInt(payload, "RequestHennaUnequipInfo")
	return RequestHennaSymbol{SymbolID: id}, err
}

// EncodeRequestHennaUnequipInfo writes the payload
// DecodeRequestHennaUnequipInfo parses.
func EncodeRequestHennaUnequipInfo(w *wire.Writer, req RequestHennaSymbol) {
	w.WriteUint8(OpcodeRequestHennaUnequipInfo)
	w.WriteInt32(req.SymbolID)
}

// DecodeRequestHennaUnequip parses a raw RequestHennaUnequip payload
// (opcode byte included).
func DecodeRequestHennaUnequip(payload []byte) (RequestHennaSymbol, error) {
	id, err := decodeHennaInt(payload, "RequestHennaUnequip")
	return RequestHennaSymbol{SymbolID: id}, err
}

// EncodeRequestHennaUnequip writes the payload
// DecodeRequestHennaUnequip parses.
func EncodeRequestHennaUnequip(w *wire.Writer, req RequestHennaSymbol) {
	w.WriteUint8(OpcodeRequestHennaUnequip)
	w.WriteInt32(req.SymbolID)
}

// decodeHennaInt reads the single int32 every symbol maker request carries.
func decodeHennaInt(payload []byte, name string) (int32, error) {
	r := newReader(payload)
	if r.Remaining() < 4 {
		return 0, fmt.Errorf("clientpackets: %s: need 4 bytes, got %d: %w", name, r.Remaining(), wire.ErrShortPacket)
	}
	v := r.ReadInt32()
	if err := r.Err(); err != nil {
		return 0, fmt.Errorf("clientpackets: %s: %w", name, err)
	}
	return v, nil
}
