package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeChooseInventoryItem opens the client-side enchant item picker
	// for the scroll item id.
	OpcodeChooseInventoryItem = opcode.GameServerChooseInventoryItem
	// OpcodeEnchantResult closes the enchant window with the result code.
	OpcodeEnchantResult = opcode.GameServerEnchantResult
)

// EnchantResult is the result code carried by EnchantResult.
type EnchantResult = wireconst.EnchantResult

const (
	EnchantResultSuccess            = wireconst.EnchantResultSuccess
	EnchantResultBrokenWithCrystals = wireconst.EnchantResultBrokenWithCrystals
	EnchantResultCancelled          = wireconst.EnchantResultCancelled
	EnchantResultUnsuccess          = wireconst.EnchantResultUnsuccess
	EnchantResultBrokenNoCrystals   = wireconst.EnchantResultBrokenNoCrystals
)

// FrameChooseInventoryItem builds the ChooseInventoryItem packet for an
// enchant scroll item id.
func FrameChooseInventoryItem(itemID int32) wire.Frame {
	w := newWriter()
	layout.EncodeChooseInventoryItem(w, layout.ChooseInventoryItem{ItemID: itemID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameEnchantResult builds the EnchantResult packet for result.
func FrameEnchantResult(result EnchantResult) wire.Frame {
	w := newWriter()
	layout.EncodeEnchantResult(w, layout.EnchantResult{Result: result})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
