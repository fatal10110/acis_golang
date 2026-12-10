package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeExtended is the first byte for game server packets with a
// little-endian uint16 sub-opcode.
const OpcodeExtended = opcode.GameServerExtended

// Extended server packet opcodes.
const (
	OpcodeExRegenMax                  = opcode.GameServerExRegenMax
	OpcodeExSendManorList             = opcode.GameServerExSendManorList
	OpcodeExAutoSoulShot              = opcode.GameServerExAutoSoulShot
	OpcodeExEnchantSkillList          = opcode.GameServerExEnchantSkillList
	OpcodeExEnchantSkillInfo          = opcode.GameServerExEnchantSkillInfo
	OpcodeExShowQuestInfo             = opcode.GameServerExShowQuestInfo
	OpcodeExMailArrived               = opcode.GameServerExMailArrived
	OpcodeExStorageMaxCount           = opcode.GameServerExStorageMaxCount
	OpcodeExSetCompassZoneCode        = opcode.GameServerExSetCompassZoneCode
	OpcodeExPledgeCrestLarge          = opcode.GameServerExPledgeCrestLarge
	OpcodeExPledgeSkillList           = opcode.GameServerExPledgeSkillList
	OpcodeExCursedWeaponList          = opcode.GameServerExCursedWeaponList
	OpcodeExCursedWeaponLocation      = opcode.GameServerExCursedWeaponLocation
	OpcodeExUseSharedGroupItem        = opcode.GameServerExUseSharedGroupItem
	OpcodeExShowVariationMakeWindow   = opcode.GameServerExShowVariationMakeWindow
	OpcodeExShowVariationCancelWindow = opcode.GameServerExShowVariationCancelWindow
	OpcodeExConfirmVariationItem      = opcode.GameServerExConfirmVariationItem
	OpcodeExConfirmVariationRefiner   = opcode.GameServerExConfirmVariationRefiner
	OpcodeExConfirmVariationGemstone  = opcode.GameServerExConfirmVariationGemstone
	OpcodeExVariationResult           = opcode.GameServerExVariationResult
	OpcodeExConfirmCancelItem         = opcode.GameServerExConfirmCancelItem
	OpcodeExVariationCancelResult     = opcode.GameServerExVariationCancelResult
)

var manorNames = [...]string{
	"gludio",
	"dion",
	"giran",
	"oren",
	"aden",
	"innadril",
	"goddard",
	"rune",
	"schuttgart",
}

// FrameExSendManorList builds the static manor list packet requested while
// the client loads into the world.
func FrameExSendManorList() wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExSendManorList)
	w.WriteInt32(int32(len(manorNames)))
	for i, name := range manorNames {
		w.WriteInt32(int32(i + 1))
		w.WriteString(name)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
