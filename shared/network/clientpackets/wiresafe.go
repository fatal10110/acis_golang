package clientpackets

import "github.com/fatal10110/acis_golang/shared/opcode"

// In-game client packet opcodes the dispatcher accepts and routes to their
// handlers.
const (
	OpcodeAction                  = opcode.GameClientAction
	OpcodeAttackRequest           = opcode.GameClientAttackRequest
	OpcodeRequestItemList         = opcode.GameClientRequestItemList
	OpcodeRequestDropItem         = opcode.GameClientRequestDropItem
	OpcodeTradeRequest            = opcode.GameClientTradeRequest
	OpcodeAddTradeItem            = opcode.GameClientAddTradeItem
	OpcodeTradeDone               = opcode.GameClientTradeDone
	OpcodeDummy1A                 = opcode.GameClientDummy1A
	OpcodeRequestSocialAction     = opcode.GameClientRequestSocialAction
	OpcodeRequestChangeMoveType   = opcode.GameClientRequestChangeMoveType
	OpcodeRequestChangeWaitType   = opcode.GameClientRequestChangeWaitType
	OpcodeRequestSellItem         = opcode.GameClientRequestSellItem
	OpcodeRequestBuyItem          = opcode.GameClientRequestBuyItem
	OpcodeRequestLinkHtml         = opcode.GameClientRequestLinkHtml
	OpcodeRequestBypassToServer   = opcode.GameClientRequestBypassToServer
	OpcodeDummy23                 = opcode.GameClientDummy23
	OpcodeDummy2E                 = opcode.GameClientDummy2E
	OpcodeRequestMagicSkillUse    = opcode.GameClientRequestMagicSkillUse
	OpcodeAppearing               = opcode.GameClientAppearing
	OpcodeSendWarehouseDeposit    = opcode.GameClientSendWarehouseDeposit
	OpcodeSendWarehouseWithdraw   = opcode.GameClientSendWarehouseWithdraw
	OpcodeRequestShortCutReg      = opcode.GameClientRequestShortCutReg
	OpcodeDummy34                 = opcode.GameClientDummy34
	OpcodeRequestShortCutDel      = opcode.GameClientRequestShortCutDel
	OpcodeCannotMoveAnymore       = opcode.GameClientCannotMoveAnymore
	OpcodeRequestTargetCancel     = opcode.GameClientRequestTargetCancel
	OpcodeDummy3E                 = opcode.GameClientDummy3E
	OpcodeRequestSkillList        = opcode.GameClientRequestSkillList
	OpcodeRequestGetOnVehicle     = opcode.GameClientRequestGetOnVehicle
	OpcodeRequestGetOffVehicle    = opcode.GameClientRequestGetOffVehicle
	OpcodeAnswerTradeRequest      = opcode.GameClientAnswerTradeRequest
	OpcodeRequestActionUse        = opcode.GameClientRequestActionUse
	OpcodeRequestRestart          = opcode.GameClientRequestRestart
	OpcodeRequestEnchantItem      = opcode.GameClientRequestEnchantItem
	OpcodeStartRotating           = opcode.GameClientStartRotating
	OpcodeFinishRotating          = opcode.GameClientFinishRotating
	OpcodeRequestDestroyItem      = opcode.GameClientRequestDestroyItem
	OpcodeRequestMoveInVehicle    = opcode.GameClientRequestMoveInVehicle // RequestMoveToLocationInVehicle
	OpcodeCannotMoveInVehicle     = opcode.GameClientCannotMoveInVehicle  // CannotMoveAnymoreInVehicle
	OpcodeRequestQuestListInGame  = opcode.GameClientRequestQuestListInGame
	OpcodeRequestQuestAbort       = opcode.GameClientRequestQuestAbort
	OpcodeRequestAcquireSkillInfo = opcode.GameClientRequestAcquireSkillInfo
	OpcodeRequestAcquireSkill     = opcode.GameClientRequestAcquireSkill
	OpcodeRequestCrystallizeItem  = opcode.GameClientRequestCrystallizeItem
	OpcodeRequestChangePetName    = opcode.GameClientRequestChangePetName
	OpcodeRequestPetUseItem       = opcode.GameClientRequestPetUseItem
	OpcodeRequestGiveItemToPet    = opcode.GameClientRequestGiveItemToPet
	OpcodeRequestGetItemFromPet   = opcode.GameClientRequestGetItemFromPet
	OpcodeRequestPetGetItem       = opcode.GameClientRequestPetGetItem
	OpcodeSendTimeCheck           = opcode.GameClientSendTimeCheck
	OpcodeRequestPackageItemList  = opcode.GameClientRequestPackageItemList
	OpcodeRequestPackageSend      = opcode.GameClientRequestPackageSend
	OpcodeDlgAnswer               = opcode.GameClientDlgAnswer
	OpcodeRequestPreviewItem      = opcode.GameClientRequestPreviewItem
	OpcodeGameGuardReply          = opcode.GameClientGameGuardReply
	OpcodeRequestShowMiniMap      = opcode.GameClientRequestShowMiniMap
	OpcodeRequestRecordInfo       = opcode.GameClientRequestRecordInfo
)
