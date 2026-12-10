package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeUseItem is the wire opcode for using or toggling the equip state
// of an inventory item.
const OpcodeUseItem = opcode.GameClientUseItem

const useItemSize = 2 * 4

// UseItem requests using or toggling the equip state of an inventory item.
type UseItem struct {
	ObjectID    int32
	CtrlPressed bool
}

// DecodeUseItem parses a raw UseItem payload (opcode byte included).
func DecodeUseItem(payload []byte) (UseItem, error) {
	r := newReader(payload)
	if r.Remaining() < useItemSize {
		return UseItem{}, fmt.Errorf("clientpackets: UseItem: need %d bytes, got %d: %w", useItemSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := UseItem{
		ObjectID:    r.ReadInt32(),
		CtrlPressed: r.ReadInt32() != 0,
	}
	if err := r.Err(); err != nil {
		return UseItem{}, fmt.Errorf("clientpackets: UseItem: %w", err)
	}
	return req, nil
}

// EncodeUseItem writes the payload DecodeUseItem parses.
func EncodeUseItem(w *wire.Writer, req UseItem) {
	w.WriteUint8(OpcodeUseItem)
	writeInt32s(w, req.ObjectID, wire.BoolInt32(req.CtrlPressed))
}
