package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EncodeExShowVariationMakeWindow writes an ExShowVariationMakeWindow
// payload, which opens the augmentation window.
func EncodeExShowVariationMakeWindow(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExShowVariationMakeWindow)
}

// DecodeExShowVariationMakeWindow parses an ExShowVariationMakeWindow
// payload.
func DecodeExShowVariationMakeWindow(payload []byte) error {
	return decodeBareExtended("ExShowVariationMakeWindow", opcode.GameServerExShowVariationMakeWindow, payload)
}

// EncodeExShowVariationCancelWindow writes an ExShowVariationCancelWindow
// payload, which opens the augmentation removal window.
func EncodeExShowVariationCancelWindow(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExShowVariationCancelWindow)
}

// DecodeExShowVariationCancelWindow parses an ExShowVariationCancelWindow
// payload.
func DecodeExShowVariationCancelWindow(payload []byte) error {
	return decodeBareExtended("ExShowVariationCancelWindow", opcode.GameServerExShowVariationCancelWindow, payload)
}

// ExConfirmVariationItem confirms the item to augment.
type ExConfirmVariationItem struct {
	ObjectID int32
}

// EncodeExConfirmVariationItem writes an ExConfirmVariationItem payload.
func EncodeExConfirmVariationItem(w *wire.Writer, p ExConfirmVariationItem) {
	writeExtended(w, opcode.GameServerExConfirmVariationItem)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(1)
	w.WriteInt32(1)
}

// DecodeExConfirmVariationItem parses an ExConfirmVariationItem payload.
func DecodeExConfirmVariationItem(payload []byte) (ExConfirmVariationItem, error) {
	r := newExtendedReader("ExConfirmVariationItem", opcode.GameServerExConfirmVariationItem, payload)
	p := ExConfirmVariationItem{ObjectID: r.ReadInt32()}
	r.fixed(1)
	r.fixed(1)
	return decoded(&r, p)
}

// ExConfirmVariationRefiner confirms the life stone and the gemstone cost.
type ExConfirmVariationRefiner struct {
	RefinerObjectID int32
	LifeStoneItemID int32
	GemstoneItemID  int32
	GemstoneCount   int32
}

// EncodeExConfirmVariationRefiner writes an ExConfirmVariationRefiner
// payload.
func EncodeExConfirmVariationRefiner(w *wire.Writer, p ExConfirmVariationRefiner) {
	writeExtended(w, opcode.GameServerExConfirmVariationRefiner)
	w.WriteInt32(p.RefinerObjectID)
	w.WriteInt32(p.LifeStoneItemID)
	w.WriteInt32(p.GemstoneItemID)
	w.WriteInt32(p.GemstoneCount)
	w.WriteInt32(1)
}

// DecodeExConfirmVariationRefiner parses an ExConfirmVariationRefiner
// payload.
func DecodeExConfirmVariationRefiner(payload []byte) (ExConfirmVariationRefiner, error) {
	r := newExtendedReader("ExConfirmVariationRefiner", opcode.GameServerExConfirmVariationRefiner, payload)
	p := ExConfirmVariationRefiner{RefinerObjectID: r.ReadInt32(), LifeStoneItemID: r.ReadInt32(), GemstoneItemID: r.ReadInt32(), GemstoneCount: r.ReadInt32()}
	r.fixed(1)
	return decoded(&r, p)
}

// ExConfirmVariationGemstone confirms the gemstone stack.
type ExConfirmVariationGemstone struct {
	ObjectID int32
	Count    int32
}

// EncodeExConfirmVariationGemstone writes an ExConfirmVariationGemstone
// payload.
func EncodeExConfirmVariationGemstone(w *wire.Writer, p ExConfirmVariationGemstone) {
	writeExtended(w, opcode.GameServerExConfirmVariationGemstone)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(1)
	w.WriteInt32(p.Count)
	w.WriteInt32(1)
	w.WriteInt32(1)
}

// DecodeExConfirmVariationGemstone parses an ExConfirmVariationGemstone
// payload.
func DecodeExConfirmVariationGemstone(payload []byte) (ExConfirmVariationGemstone, error) {
	r := newExtendedReader("ExConfirmVariationGemstone", opcode.GameServerExConfirmVariationGemstone, payload)
	var p ExConfirmVariationGemstone
	p.ObjectID = r.ReadInt32()
	r.fixed(1)
	p.Count = r.ReadInt32()
	r.fixed(1)
	r.fixed(1)
	return decoded(&r, p)
}

// ExConfirmCancelItem confirms the item and fee of an augmentation removal.
type ExConfirmCancelItem struct {
	ObjectID int32
	ItemID   int32
	// AugmentationLow and AugmentationHigh are the two halves of the item's
	// augmentation id.
	AugmentationLow  int32
	AugmentationHigh int32
	Price            int64
}

// EncodeExConfirmCancelItem writes an ExConfirmCancelItem payload.
func EncodeExConfirmCancelItem(w *wire.Writer, p ExConfirmCancelItem) {
	writeExtended(w, opcode.GameServerExConfirmCancelItem)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.ItemID)
	w.WriteInt32(p.AugmentationLow)
	w.WriteInt32(p.AugmentationHigh)
	w.WriteInt64(p.Price)
	w.WriteInt32(1)
}

// DecodeExConfirmCancelItem parses an ExConfirmCancelItem payload.
func DecodeExConfirmCancelItem(payload []byte) (ExConfirmCancelItem, error) {
	r := newExtendedReader("ExConfirmCancelItem", opcode.GameServerExConfirmCancelItem, payload)
	p := ExConfirmCancelItem{ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), AugmentationLow: r.ReadInt32(), AugmentationHigh: r.ReadInt32(), Price: r.ReadInt64()}
	r.fixed(1)
	return decoded(&r, p)
}

// ExVariationResult reports the outcome of an augmentation; all zero is a
// failed one.
type ExVariationResult struct {
	Stat12 int32
	Stat34 int32
	Result int32
}

// EncodeExVariationResult writes an ExVariationResult payload.
func EncodeExVariationResult(w *wire.Writer, p ExVariationResult) {
	writeExtended(w, opcode.GameServerExVariationResult)
	w.WriteInt32(p.Stat12)
	w.WriteInt32(p.Stat34)
	w.WriteInt32(p.Result)
}

// DecodeExVariationResult parses an ExVariationResult payload.
func DecodeExVariationResult(payload []byte) (ExVariationResult, error) {
	r := newExtendedReader("ExVariationResult", opcode.GameServerExVariationResult, payload)
	return decoded(&r, ExVariationResult{Stat12: r.ReadInt32(), Stat34: r.ReadInt32(), Result: r.ReadInt32()})
}

// ExVariationCancelResult reports the outcome of an augmentation removal.
type ExVariationCancelResult struct {
	Result int32
}

// EncodeExVariationCancelResult writes an ExVariationCancelResult payload.
func EncodeExVariationCancelResult(w *wire.Writer, p ExVariationCancelResult) {
	writeExtended(w, opcode.GameServerExVariationCancelResult)
	w.WriteInt32(1)
	w.WriteInt32(p.Result)
}

// DecodeExVariationCancelResult parses an ExVariationCancelResult payload.
func DecodeExVariationCancelResult(payload []byte) (ExVariationCancelResult, error) {
	r := newExtendedReader("ExVariationCancelResult", opcode.GameServerExVariationCancelResult, payload)
	r.fixed(1)
	return decoded(&r, ExVariationCancelResult{Result: r.ReadInt32()})
}
