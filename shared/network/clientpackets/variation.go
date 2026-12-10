package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	requestConfirmTargetItemSize  = 2 + 4
	requestConfirmRefinerItemSize = 2 + 2*4
	requestConfirmGemStoneSize    = 2 + 4*4
	requestConfirmCancelItemSize  = 2 + 4
	requestRefineSize             = 2 + 4*4
	requestRefineCancelSize       = 2 + 4
)

// RequestConfirmTargetItem asks the server to validate an item for
// augmentation.
type RequestConfirmTargetItem struct {
	ObjectID int32
}

// DecodeRequestConfirmTargetItem parses a raw extended
// RequestConfirmTargetItem payload (opcode byte included).
func DecodeRequestConfirmTargetItem(payload []byte) (RequestConfirmTargetItem, error) {
	r, err := newExtendedReader(payload, "RequestConfirmTargetItem", OpcodeRequestConfirmTargetItem, requestConfirmTargetItemSize)
	if err != nil {
		return RequestConfirmTargetItem{}, err
	}
	req := RequestConfirmTargetItem{ObjectID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestConfirmTargetItem{}, fmt.Errorf("clientpackets: RequestConfirmTargetItem: %w", err)
	}
	return req, nil
}

// EncodeRequestConfirmTargetItem writes the payload
// DecodeRequestConfirmTargetItem parses.
func EncodeRequestConfirmTargetItem(w *wire.Writer, req RequestConfirmTargetItem) {
	writeExtended(w, OpcodeRequestConfirmTargetItem)
	w.WriteInt32(req.ObjectID)
}

// RequestConfirmRefinerItem asks the server to validate a life-stone item
// for the selected augmentation target.
type RequestConfirmRefinerItem struct {
	TargetObjectID  int32
	RefinerObjectID int32
}

// DecodeRequestConfirmRefinerItem parses a raw extended
// RequestConfirmRefinerItem payload (opcode byte included).
func DecodeRequestConfirmRefinerItem(payload []byte) (RequestConfirmRefinerItem, error) {
	r, err := newExtendedReader(payload, "RequestConfirmRefinerItem", OpcodeRequestConfirmRefinerItem, requestConfirmRefinerItemSize)
	if err != nil {
		return RequestConfirmRefinerItem{}, err
	}
	req := RequestConfirmRefinerItem{
		TargetObjectID:  r.ReadInt32(),
		RefinerObjectID: r.ReadInt32(),
	}
	if err := r.Err(); err != nil {
		return RequestConfirmRefinerItem{}, fmt.Errorf("clientpackets: RequestConfirmRefinerItem: %w", err)
	}
	return req, nil
}

// EncodeRequestConfirmRefinerItem writes the payload
// DecodeRequestConfirmRefinerItem parses.
func EncodeRequestConfirmRefinerItem(w *wire.Writer, req RequestConfirmRefinerItem) {
	writeExtended(w, OpcodeRequestConfirmRefinerItem)
	writeInt32s(w, req.TargetObjectID, req.RefinerObjectID)
}

// RequestConfirmGemStone asks the server to validate the gemstone stack for
// the selected augmentation target and life stone.
type RequestConfirmGemStone struct {
	TargetObjectID   int32
	RefinerObjectID  int32
	GemstoneObjectID int32
	GemstoneCount    int32
}

// DecodeRequestConfirmGemStone parses a raw extended
// RequestConfirmGemStone payload (opcode byte included).
func DecodeRequestConfirmGemStone(payload []byte) (RequestConfirmGemStone, error) {
	r, err := newExtendedReader(payload, "RequestConfirmGemStone", OpcodeRequestConfirmGemStone, requestConfirmGemStoneSize)
	if err != nil {
		return RequestConfirmGemStone{}, err
	}
	req := RequestConfirmGemStone{
		TargetObjectID:   r.ReadInt32(),
		RefinerObjectID:  r.ReadInt32(),
		GemstoneObjectID: r.ReadInt32(),
		GemstoneCount:    r.ReadInt32(),
	}
	if err := r.Err(); err != nil {
		return RequestConfirmGemStone{}, fmt.Errorf("clientpackets: RequestConfirmGemStone: %w", err)
	}
	return req, nil
}

// EncodeRequestConfirmGemStone writes the payload
// DecodeRequestConfirmGemStone parses.
func EncodeRequestConfirmGemStone(w *wire.Writer, req RequestConfirmGemStone) {
	writeExtended(w, OpcodeRequestConfirmGemStone)
	writeInt32s(w, req.TargetObjectID, req.RefinerObjectID, req.GemstoneObjectID, req.GemstoneCount)
}

// RequestConfirmCancelItem asks the server to validate an augmented item for
// augmentation removal.
type RequestConfirmCancelItem struct {
	ObjectID int32
}

// DecodeRequestConfirmCancelItem parses a raw extended
// RequestConfirmCancelItem payload (opcode byte included).
func DecodeRequestConfirmCancelItem(payload []byte) (RequestConfirmCancelItem, error) {
	r, err := newExtendedReader(payload, "RequestConfirmCancelItem", OpcodeRequestConfirmCancelItem, requestConfirmCancelItemSize)
	if err != nil {
		return RequestConfirmCancelItem{}, err
	}
	req := RequestConfirmCancelItem{ObjectID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestConfirmCancelItem{}, fmt.Errorf("clientpackets: RequestConfirmCancelItem: %w", err)
	}
	return req, nil
}

// EncodeRequestConfirmCancelItem writes the payload
// DecodeRequestConfirmCancelItem parses.
func EncodeRequestConfirmCancelItem(w *wire.Writer, req RequestConfirmCancelItem) {
	writeExtended(w, OpcodeRequestConfirmCancelItem)
	w.WriteInt32(req.ObjectID)
}

// RequestRefine asks the server to augment the target with the life stone
// and gemstones the confirmation steps accepted.
type RequestRefine struct {
	TargetObjectID   int32
	RefinerObjectID  int32
	GemstoneObjectID int32
	GemstoneCount    int32
}

// DecodeRequestRefine parses a raw extended RequestRefine payload (opcode
// byte included).
func DecodeRequestRefine(payload []byte) (RequestRefine, error) {
	r, err := newExtendedReader(payload, "RequestRefine", OpcodeRequestRefine, requestRefineSize)
	if err != nil {
		return RequestRefine{}, err
	}
	req := RequestRefine{
		TargetObjectID:   r.ReadInt32(),
		RefinerObjectID:  r.ReadInt32(),
		GemstoneObjectID: r.ReadInt32(),
		GemstoneCount:    r.ReadInt32(),
	}
	if err := r.Err(); err != nil {
		return RequestRefine{}, fmt.Errorf("clientpackets: RequestRefine: %w", err)
	}
	return req, nil
}

// EncodeRequestRefine writes the payload DecodeRequestRefine parses.
func EncodeRequestRefine(w *wire.Writer, req RequestRefine) {
	writeExtended(w, OpcodeRequestRefine)
	writeInt32s(w, req.TargetObjectID, req.RefinerObjectID, req.GemstoneObjectID, req.GemstoneCount)
}

// RequestRefineCancel asks the server to remove an item's augmentation.
type RequestRefineCancel struct {
	ObjectID int32
}

// DecodeRequestRefineCancel parses a raw extended RequestRefineCancel
// payload (opcode byte included).
func DecodeRequestRefineCancel(payload []byte) (RequestRefineCancel, error) {
	r, err := newExtendedReader(payload, "RequestRefineCancel", OpcodeRequestRefineCancel, requestRefineCancelSize)
	if err != nil {
		return RequestRefineCancel{}, err
	}
	req := RequestRefineCancel{ObjectID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestRefineCancel{}, fmt.Errorf("clientpackets: RequestRefineCancel: %w", err)
	}
	return req, nil
}

// EncodeRequestRefineCancel writes the payload
// DecodeRequestRefineCancel parses.
func EncodeRequestRefineCancel(w *wire.Writer, req RequestRefineCancel) {
	writeExtended(w, OpcodeRequestRefineCancel)
	w.WriteInt32(req.ObjectID)
}
