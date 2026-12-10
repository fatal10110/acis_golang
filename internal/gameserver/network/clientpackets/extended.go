package clientpackets

import "github.com/fatal10110/acis_golang/shared/opcode"

// OpcodeExtended is the first byte for game client packets with a
// little-endian uint16 sub-opcode.
const OpcodeExtended = opcode.GameClientExtended

// OpcodeRequestSkillCoolTime asks for remaining skill reuse timers. No
// request is built for it: reuse timers reach the client unsolicited (the
// EnterWorld burst), never as a reply.
const OpcodeRequestSkillCoolTime = opcode.GameClientRequestSkillCoolTime

// Extended client packet opcodes.
const (
	OpcodeRequestAutoSoulShot          = opcode.GameClientRequestAutoSoulShot
	OpcodeRequestExEnchantSkillInfo    = opcode.GameClientRequestExEnchantSkillInfo
	OpcodeRequestExEnchantSkill        = opcode.GameClientRequestExEnchantSkill
	OpcodeRequestManorList             = opcode.GameClientRequestManorList
	OpcodeRequestExPledgeCrestLarge    = opcode.GameClientRequestExPledgeCrestLarge
	OpcodeRequestExFishRanking         = opcode.GameClientRequestExFishRanking
	OpcodeRequestCursedWeaponList      = opcode.GameClientRequestCursedWeaponList
	OpcodeRequestCursedWeaponLocation  = opcode.GameClientRequestCursedWeaponLocation
	OpcodeRequestConfirmTargetItem     = opcode.GameClientRequestConfirmTargetItem
	OpcodeRequestConfirmRefinerItem    = opcode.GameClientRequestConfirmRefinerItem
	OpcodeRequestConfirmGemStone       = opcode.GameClientRequestConfirmGemStone
	OpcodeRequestRefine                = opcode.GameClientRequestRefine
	OpcodeRequestConfirmCancelItem     = opcode.GameClientRequestConfirmCancelItem
	OpcodeRequestRefineCancel          = opcode.GameClientRequestRefineCancel
	OpcodeRequestExMagicSkillUseGround = opcode.GameClientRequestExMagicSkillUseGround
)
