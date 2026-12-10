// Opcodes of the packets a game client sends to a game server. The uint16
// constants are the sub-opcodes that follow GameClientExtended.

package opcode

const (
	// GameClientSendBypassBuildCmd carries an administrator command typed in
	// chat as "//command".
	GameClientSendBypassBuildCmd = 0x5b
	// GameClientRequestGmList asks for the online game masters (/gmlist).
	GameClientRequestGmList = 0x81
)

// Alliance packet opcodes, valid once a client is in game.
const (
	GameClientRequestJoinAlly       = 0x82
	GameClientRequestAnswerJoinAlly = 0x83
	GameClientAllyLeave             = 0x84
	GameClientAllyDismiss           = 0x85
	GameClientRequestDismissAlly    = 0x86
	GameClientRequestSetAllyCrest   = 0x87
	GameClientRequestAllyInfo       = 0x8e
)

// GameClientAuthLogin is the wire opcode for AuthLogin, presenting the account
// name and session keys a client received from the login server while
// selecting this game server.
const GameClientAuthLogin = 0x08

// Community board request opcodes.
const (
	GameClientRequestBBSWrite  = 0x22
	GameClientRequestShowBoard = 0x57
)

// GameClientRequestGetBossRecord is the extended sub-opcode of
// RequestGetBossRecord.
const GameClientRequestGetBossRecord uint16 = 0x0018

// GameClientCharacterRestore is the wire opcode for CharacterRestore, valid once
// a client is authenticated.
const GameClientCharacterRestore = 0x62

const (
	// GameClientRequestPledgeCrest is the wire opcode for RequestPledgeCrest,
	// valid once a client is authenticated.
	GameClientRequestPledgeCrest = 0x68
	// GameClientRequestAllyCrest is the wire opcode for RequestAllyCrest, valid
	// once a client is in game.
	GameClientRequestAllyCrest = 0x88
)

// GameClientRequestSetPledgeCrest is the wire opcode for RequestSetPledgeCrest,
// valid once a client is in game.
const GameClientRequestSetPledgeCrest = 0x53

// GameClientRequestExSetPledgeCrestLarge is the extended sub-opcode of
// RequestExSetPledgeCrestLarge.
const GameClientRequestExSetPledgeCrestLarge uint16 = 0x0011

// Duel client packet sub-opcodes.
const (
	GameClientRequestDuelStart       uint16 = 0x0027
	GameClientRequestDuelAnswerStart uint16 = 0x0028
	GameClientRequestDuelSurrender   uint16 = 0x0030
)

// GameClientEnterWorld is the wire opcode for EnterWorld, valid once a
// character has been selected and its world data is loading. It carries no
// payload beyond the opcode: it simply signals that the client has finished
// loading and is ready for the world-entry packet burst.
const GameClientEnterWorld = 0x03

// GameClientExtended is the first byte for game client packets with a
// little-endian uint16 sub-opcode.
const GameClientExtended = 0xd0

// GameClientRequestSkillCoolTime asks for remaining skill reuse timers. No
// request is built for it: reuse timers reach the client unsolicited (the
// EnterWorld burst), never as a reply.
const GameClientRequestSkillCoolTime = 0x9d

// Extended client packet opcodes.
const (
	GameClientRequestAutoSoulShot          uint16 = 0x0005
	GameClientRequestExEnchantSkillInfo    uint16 = 0x0006
	GameClientRequestExEnchantSkill        uint16 = 0x0007
	GameClientRequestManorList             uint16 = 0x0008
	GameClientRequestExPledgeCrestLarge    uint16 = 0x0010
	GameClientRequestExFishRanking         uint16 = 0x001f
	GameClientRequestCursedWeaponList      uint16 = 0x0022
	GameClientRequestCursedWeaponLocation  uint16 = 0x0023
	GameClientRequestConfirmTargetItem     uint16 = 0x0029
	GameClientRequestConfirmRefinerItem    uint16 = 0x002a
	GameClientRequestConfirmGemStone       uint16 = 0x002b
	GameClientRequestRefine                uint16 = 0x002c
	GameClientRequestConfirmCancelItem     uint16 = 0x002d
	GameClientRequestRefineCancel          uint16 = 0x002e
	GameClientRequestExMagicSkillUseGround uint16 = 0x002f
)

// Friend and block list request opcodes.
const (
	GameClientRequestFriendInvite       = 0x5e
	GameClientRequestAnswerFriendInvite = 0x5f
	GameClientRequestFriendList         = 0x60
	GameClientRequestFriendDel          = 0x61
	GameClientRequestBlock              = 0xa0
	GameClientRequestSendL2FriendSay    = 0xcc
)

// GameClientRequestGiveNickName is the wire opcode for RequestGiveNickName.
const GameClientRequestGiveNickName = 0x55

// GameClientRequestGMCommand asks for a game master's view of a character, sent
// from the character window (Alt+G).
const GameClientRequestGMCommand = 0x6e

// Symbol maker window opcodes.
const (
	GameClientRequestHennaItemList    = 0xba
	GameClientRequestHennaItemInfo    = 0xbb
	GameClientRequestHennaEquip       = 0xbc
	GameClientRequestHennaUnequipList = 0xbd
	GameClientRequestHennaUnequipInfo = 0xbe
	GameClientRequestHennaUnequip     = 0xbf
)

// GameClientRequestWriteHeroWords is the extended sub-opcode of
// RequestWriteHeroWords.
const GameClientRequestWriteHeroWords uint16 = 0x000c

// GameClientLogout is the wire opcode sent when the client asks to leave the
// game world and close the game connection.
const GameClientLogout = 0x09

// Macro window and recommendation opcodes.
const (
	GameClientRequestEvaluate    = 0xb9
	GameClientRequestMakeMacro   = 0xc1
	GameClientRequestDeleteMacro = 0xc2
)

// Extended client packet opcodes of the castle manor setting windows.
const (
	GameClientRequestSetSeed uint16 = 0x000a
	GameClientRequestSetCrop uint16 = 0x000b
)

// Client packet opcodes of the manor manager's trade windows.
const (
	GameClientRequestBuyProcure             = 0xc3
	GameClientRequestBuySeed                = 0xc4
	GameClientRequestProcureCropList uint16 = 0x0009
)

// GameClientMoveBackwardToLocation is the wire opcode for a client click/keyboard
// movement request.
const GameClientMoveBackwardToLocation = 0x01

// GameClientMultiSellChoose is the wire opcode of MultiSellChoose.
const GameClientMultiSellChoose = 0xa7

// GameClientObserverReturn asks to leave observer mode.
const GameClientObserverReturn = 0xb8

// Olympiad spectating client packet sub-opcodes; neither carries a body.
const (
	// GameClientRequestOlympiadObserverEnd leaves the stadium the player
	// watches.
	GameClientRequestOlympiadObserverEnd uint16 = 0x0012
	// GameClientRequestOlympiadMatchList asks a spectator for the stadiums'
	// list.
	GameClientRequestOlympiadMatchList uint16 = 0x0013
)

// Party client packet opcodes.
const (
	GameClientRequestJoinParty                = 0x29
	GameClientRequestAnswerJoinParty          = 0x2a
	GameClientRequestWithdrawParty            = 0x2b
	GameClientRequestOustPartyMember          = 0x2c
	GameClientRequestChangePartyLeader uint16 = 0x0004

	GameClientRequestExAskJoinMPCC              uint16 = 0x000d
	GameClientRequestExAcceptJoinMPCC           uint16 = 0x000e
	GameClientRequestExOustFromMPCC             uint16 = 0x000f
	GameClientRequestExMPCCShowPartyMembersInfo uint16 = 0x0026
)

// Party-matching client packet opcodes.
const (
	GameClientRequestListPartyWaiting = 0x6f
	GameClientRequestManagePartyRoom  = 0x70
	GameClientRequestJoinPartyRoom    = 0x71

	GameClientRequestOustFromPartyRoom            uint16 = 0x0001
	GameClientRequestDismissPartyRoom             uint16 = 0x0002
	GameClientRequestWithdrawPartyRoom            uint16 = 0x0003
	GameClientRequestAskJoinPartyRoom             uint16 = 0x0014
	GameClientAnswerJoinPartyRoom                 uint16 = 0x0015
	GameClientRequestListPartyMatchingWaitingRoom uint16 = 0x0016
	GameClientRequestExitPartyMatchingWaitingRoom uint16 = 0x0017
)

const (
	// GameClientRequestPetition sends the game masters a petition.
	GameClientRequestPetition = 0x7f
	// GameClientRequestPetitionCancel cancels the player's petition, or ends
	// or leaves the one it answers.
	GameClientRequestPetitionCancel = 0x80
	// GameClientPetitionVote rates the answer to a closed petition.
	GameClientPetitionVote = 0xc8
)

// Clan packet opcodes.
const (
	GameClientRequestJoinPledge       = 0x24
	GameClientRequestAnswerJoinPledge = 0x25
	GameClientRequestWithdrawPledge   = 0x26
	GameClientRequestOustPledgeMember = 0x27
	GameClientRequestPledgeMemberList = 0x3c
	GameClientRequestPledgeInfo       = 0x66
	GameClientRequestPledgePower      = 0xc0

	GameClientRequestPledgePowerGrades  = uint16(0x001a)
	GameClientRequestPledgeMemberPower  = uint16(0x001b)
	GameClientRequestPledgeSetGrade     = uint16(0x001c)
	GameClientRequestPledgeMemberDetail = uint16(0x001d)
)

// Clan war and sub-unit packet opcodes.
const (
	GameClientRequestStartPledgeWar          = 0x4d
	GameClientRequestReplyStartPledgeWar     = 0x4e
	GameClientRequestStopPledgeWar           = 0x4f
	GameClientRequestReplyStopPledgeWar      = 0x50
	GameClientRequestSurrenderPledgeWar      = 0x51
	GameClientRequestReplySurrenderPledgeWar = 0x52
	GameClientRequestSurrenderPersonally     = 0x69

	GameClientRequestPledgeSetAcademyMaster = uint16(0x0019)
	GameClientRequestPledgeWarList          = uint16(0x001e)
	GameClientRequestPledgeReorganizeMember = uint16(0x0024)
)

// Private store and workshop opcodes.
const (
	GameClientRequestPrivateStoreManageSell = 0x73
	GameClientSetPrivateStoreListSell       = 0x74
	GameClientRequestPrivateStoreQuitSell   = 0x76
	GameClientSetPrivateStoreMsgSell        = 0x77
	GameClientRequestPrivateStoreBuy        = 0x79
	GameClientRequestPrivateStoreManageBuy  = 0x90
	GameClientSetPrivateStoreListBuy        = 0x91
	GameClientRequestPrivateStoreQuitBuy    = 0x93
	GameClientSetPrivateStoreMsgBuy         = 0x94
	GameClientRequestPrivateStoreSell       = 0x96
	GameClientRequestRecipeShopMessageSet   = 0xb1
	GameClientRequestRecipeShopListSet      = 0xb2
	GameClientRequestRecipeShopManageQuit   = 0xb3
	GameClientRequestRecipeShopMakeInfo     = 0xb5
	GameClientRequestRecipeShopMakeItem     = 0xb6
	GameClientRequestRecipeShopManagePrev   = 0xb7
)

// GameClientProtocolVersion is the wire opcode for SendProtocolVersion, valid
// right after a client connects, before authentication.
const GameClientProtocolVersion = 0x00

// Recipe book opcodes.
const (
	GameClientRequestRecipeBookOpen     = 0xac
	GameClientRequestRecipeBookDestroy  = 0xad
	GameClientRequestRecipeItemMakeInfo = 0xae
	GameClientRequestRecipeItemMakeSelf = 0xaf
)

// GameClientRequestCharacterCreate is the wire opcode for RequestCharacterCreate,
// valid once a client is authenticated.
const GameClientRequestCharacterCreate = 0x0b

// GameClientRequestCharacterDelete is the wire opcode for RequestCharacterDelete,
// valid once a client is authenticated.
const GameClientRequestCharacterDelete = 0x0c

// GameClientRequestGameStart is the wire opcode for RequestGameStart, valid once
// a client is authenticated; it picks the character slot to enter the world
// with.
const GameClientRequestGameStart = 0x0d

// GameClientRequestNewCharacter is the wire opcode for RequestNewCharacter,
// valid once a client is authenticated. It carries no payload beyond the
// opcode: it simply asks for the list of professions the creation screen
// should offer.
const GameClientRequestNewCharacter = 0x0e

// GameClientRequestRestartPoint is the wire opcode for RequestRestartPoint,
// sent by a dead client picking a restart option.
const GameClientRequestRestartPoint = 0x6d

// GameClientSay2 is a chat line the player says.
const GameClientSay2 = 0x38

// Siege request opcodes.
const (
	GameClientRequestSiegeAttackerList       = 0xa2
	GameClientRequestSiegeDefenderList       = 0xa3
	GameClientRequestJoinSiege               = 0xa4
	GameClientRequestConfirmSiegeWaitingList = 0xa5
)

// GameClientRequestSSQStatus asks for one page of the Record of Seven Signs.
const GameClientRequestSSQStatus = 0xc7

// The tutorial window's opcodes.
const (
	// GameClientRequestTutorialLinkHTML follows a link of the tutorial window.
	GameClientRequestTutorialLinkHTML = 0x7b
	// GameClientRequestTutorialPassCmdToServer sends a command of the
	// tutorial window.
	GameClientRequestTutorialPassCmdToServer = 0x7c
	// GameClientRequestTutorialQuestionMark reports a clicked question mark.
	GameClientRequestTutorialQuestionMark = 0x7d
	// GameClientRequestTutorialClientEvent reports a client event the server
	// enabled.
	GameClientRequestTutorialClientEvent = 0x7e
)

// GameClientRequestUnEquipItem is the wire opcode for unequipping the item
// occupying a given body slot.
const GameClientRequestUnEquipItem = 0x11

// Opcodes of requests that ask the server for nothing. The client sends
// them, so they are accepted, but nothing a client can observe follows.
const (
	// GameClientRequestDismissParty and GameClientMessengerDialog build no request
	// at all: nothing reads their bodies and nothing runs for them.
	GameClientRequestDismissParty = 0x2d
	GameClientMessengerDialog     = 0xce
	// GameClientSnoopQuit reads one int32 and runs nothing.
	GameClientSnoopQuit = 0xab
	// GameClientRequestPCCafeCouponUse reads one string and runs nothing.
	GameClientRequestPCCafeCouponUse uint16 = 0x0020
)

// GameClientUseItem is the wire opcode for using or toggling the equip state
// of an inventory item.
const GameClientUseItem = 0x14

// GameClientRequestUserCommand is the wire opcode for RequestUserCommand, sent
// for a slash command the client resolves to a numbered user command
// (/loc, /unstuck, /mount, ...).
const GameClientRequestUserCommand = 0xaa

// GameClientValidatePosition is the wire opcode for the client's periodic
// position report.
const GameClientValidatePosition = 0x48

// In-game client packet opcodes the dispatcher accepts and routes to their
// handlers.
const (
	GameClientAction                  = 0x04
	GameClientAttackRequest           = 0x0a
	GameClientRequestItemList         = 0x0f
	GameClientRequestDropItem         = 0x12
	GameClientTradeRequest            = 0x15
	GameClientAddTradeItem            = 0x16
	GameClientTradeDone               = 0x17
	GameClientDummy1A                 = 0x1a
	GameClientRequestSocialAction     = 0x1b
	GameClientRequestChangeMoveType   = 0x1c
	GameClientRequestChangeWaitType   = 0x1d
	GameClientRequestSellItem         = 0x1e
	GameClientRequestBuyItem          = 0x1f
	GameClientRequestLinkHtml         = 0x20
	GameClientRequestBypassToServer   = 0x21
	GameClientDummy23                 = 0x23
	GameClientDummy2E                 = 0x2e
	GameClientRequestMagicSkillUse    = 0x2f
	GameClientAppearing               = 0x30
	GameClientSendWarehouseDeposit    = 0x31
	GameClientSendWarehouseWithdraw   = 0x32
	GameClientRequestShortCutReg      = 0x33
	GameClientDummy34                 = 0x34
	GameClientRequestShortCutDel      = 0x35
	GameClientCannotMoveAnymore       = 0x36
	GameClientRequestTargetCancel     = 0x37
	GameClientDummy3E                 = 0x3e
	GameClientRequestSkillList        = 0x3f
	GameClientRequestGetOnVehicle     = 0x42
	GameClientRequestGetOffVehicle    = 0x43
	GameClientAnswerTradeRequest      = 0x44
	GameClientRequestActionUse        = 0x45
	GameClientRequestRestart          = 0x46
	GameClientRequestEnchantItem      = 0x58
	GameClientStartRotating           = 0x4a
	GameClientFinishRotating          = 0x4b
	GameClientRequestDestroyItem      = 0x59
	GameClientRequestMoveInVehicle    = 0x5c // RequestMoveToLocationInVehicle
	GameClientCannotMoveInVehicle     = 0x5d // CannotMoveAnymoreInVehicle
	GameClientRequestQuestListInGame  = 0x63
	GameClientRequestQuestAbort       = 0x64
	GameClientRequestAcquireSkillInfo = 0x6b
	GameClientRequestAcquireSkill     = 0x6c
	GameClientRequestCrystallizeItem  = 0x72
	GameClientRequestChangePetName    = 0x89
	GameClientRequestPetUseItem       = 0x8a
	GameClientRequestGiveItemToPet    = 0x8b
	GameClientRequestGetItemFromPet   = 0x8c
	GameClientRequestPetGetItem       = 0x8f
	GameClientSendTimeCheck           = 0x97
	GameClientRequestPackageItemList  = 0x9e
	GameClientRequestPackageSend      = 0x9f
	GameClientDlgAnswer               = 0xc5
	GameClientRequestPreviewItem      = 0xc6
	GameClientGameGuardReply          = 0xca
	GameClientRequestShowMiniMap      = 0xcd
	GameClientRequestRecordInfo       = 0xcf
)
