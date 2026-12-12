package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// FrameExShowVariationMakeWindow opens the augmentation UI.
func FrameExShowVariationMakeWindow() wire.Frame {
	w := newWriter()
	layout.EncodeExShowVariationMakeWindow(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExShowVariationCancelWindow opens the augmentation removal UI.
func FrameExShowVariationCancelWindow() wire.Frame {
	w := newWriter()
	layout.EncodeExShowVariationCancelWindow(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExConfirmVariationItem confirms the selected augmentation target.
func FrameExConfirmVariationItem(objectID int32) wire.Frame {
	w := newWriter()
	layout.EncodeExConfirmVariationItem(w, layout.ExConfirmVariationItem{ObjectID: objectID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExConfirmVariationRefiner confirms the selected life stone and the
// gemstone cost required by the target item grade.
func FrameExConfirmVariationRefiner(refinerObjectID, lifeStoneItemID, gemstoneItemID, gemstoneCount int32) wire.Frame {
	w := newWriter()
	layout.EncodeExConfirmVariationRefiner(w, layout.ExConfirmVariationRefiner{RefinerObjectID: refinerObjectID, LifeStoneItemID: lifeStoneItemID, GemstoneItemID: gemstoneItemID, GemstoneCount: gemstoneCount})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExConfirmVariationGemstone confirms the selected gemstone stack.
func FrameExConfirmVariationGemstone(gemstoneObjectID, count int32) wire.Frame {
	w := newWriter()
	layout.EncodeExConfirmVariationGemstone(w, layout.ExConfirmVariationGemstone{ObjectID: gemstoneObjectID, Count: count})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExConfirmCancelItem confirms the item and fee for augmentation
// removal.
func FrameExConfirmCancelItem(objectID, itemID, augmentationID int32, price int64) wire.Frame {
	low, high := splitAugmentationID(augmentationID)
	w := newWriter()
	layout.EncodeExConfirmCancelItem(w, layout.ExConfirmCancelItem{ObjectID: objectID, ItemID: itemID, AugmentationLow: low, AugmentationHigh: high, Price: price})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExVariationResult reports the result of applying augmentation.
func FrameExVariationResult(stat12, stat34, result int32) wire.Frame {
	w := newWriter()
	layout.EncodeExVariationResult(w, layout.ExVariationResult{Stat12: stat12, Stat34: stat34, Result: result})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExVariationResultFailed reports a failed augmentation attempt.
func FrameExVariationResultFailed() wire.Frame {
	return FrameExVariationResult(0, 0, 0)
}

// FrameExVariationCancelResult reports the result of removing augmentation.
func FrameExVariationCancelResult(result int32) wire.Frame {
	w := newWriter()
	layout.EncodeExVariationCancelResult(w, layout.ExVariationCancelResult{Result: result})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func frameExtendedOnly(opcode uint16) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(opcode)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func splitAugmentationID(id int32) (low int32, high int32) {
	return int32(int16(id)), id >> 16
}
