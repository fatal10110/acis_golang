// Opcodes of the packets a game server sends to a game client. The uint16
// constants are the sub-opcodes that follow GameServerExtended.

package opcode

const (
	// GameServerAcquireSkillList is the wire opcode for AcquireSkillList.
	GameServerAcquireSkillList = 0x8a
	// GameServerAcquireSkillInfo is the wire opcode for AcquireSkillInfo.
	GameServerAcquireSkillInfo = 0x8b
	// GameServerAcquireSkillDone is the wire opcode for AcquireSkillDone.
	GameServerAcquireSkillDone = 0x8e
)

// GameServerActionFailed is the wire opcode for ActionFailed, a one-byte packet
// that tells the client the requested action did not start.
const GameServerActionFailed = 0x25

// Alliance packet opcodes.
const (
	GameServerAskJoinAlly  = 0xa8
	GameServerAllianceInfo = 0xb4
)

const (
	// GameServerAttack is the wire opcode for a physical attack animation.
	GameServerAttack = 0x05
)

// GameServerAuthLoginFail is the wire opcode for AuthLoginFail, sent to refuse
// a client's presented session keys; the connection is closed right after.
const GameServerAuthLoginFail = 0x14

// GameServerAutoAttackStop is the wire opcode that stops an actor's attack
// animation on the receiving client.
const GameServerAutoAttackStop = 0x2c

// GameServerCameraMode is the wire opcode for CameraMode, which switches the
// client's camera.
const GameServerCameraMode = 0xf1

// GameServerCharCreateFail is the wire opcode for CharCreateFail, reporting why
// a character creation attempt was rejected.
const GameServerCharCreateFail = 0x1a

// GameServerCharCreateOk is the wire opcode for CharCreateOk, acknowledging a
// successful character creation.
const GameServerCharCreateOk = 0x19

// GameServerCharDeleteFail is the wire opcode for CharDeleteFail, reporting why
// a character deletion request was rejected.
const GameServerCharDeleteFail = 0x24

// GameServerCharDeleteOk is the wire opcode for CharDeleteOk, acknowledging a
// successful character deletion request.
const GameServerCharDeleteOk = 0x23

// GameServerCharInfo is the wire opcode for a visible player other than self.
const GameServerCharInfo = 0x03

// GameServerCharSelected is the wire opcode for CharSelected, sent once a
// character slot is chosen and its state has moved to entering. It echoes
// the chosen character and carries the session id the client presents back
// once it sends EnterWorld.
const GameServerCharSelected = 0x15

// GameServerCharSelectInfo is the wire opcode for CharSelectInfo, the character
// list shown at login and refreshed after every create/delete/restore.
const GameServerCharSelectInfo = 0x13

// GameServerClanHallDecoration is the wire opcode for ClanHallDecoration.
const GameServerClanHallDecoration = 0xf7

// GameServerConfirmDlg is the wire opcode for ConfirmDlg.
const GameServerConfirmDlg = 0xed

// GameServerCreatureSay is a chat line shown in the chat window and, when it
// names a speaker in view, over the speaker's head.
const GameServerCreatureSay = 0x4a

// GameServerEarthquake is the wire opcode for Earthquake, which shakes the
// screen of every client near a point.
const GameServerEarthquake = 0xc4

// GameServerDeleteObject is the wire opcode for DeleteObject, which removes an
// object from the receiving client's screen.
const GameServerDeleteObject = 0x12

// GameServerDie is the wire opcode for Die.
const GameServerDie = 0x06

// Duel server packet sub-opcodes.
const (
	GameServerExDuelAskStart       uint16 = 0x004b
	GameServerExDuelReady          uint16 = 0x004c
	GameServerExDuelStart          uint16 = 0x004d
	GameServerExDuelEnd            uint16 = 0x004e
	GameServerExDuelUpdateUserInfo uint16 = 0x004f
)

const (
	// GameServerChooseInventoryItem opens the client-side enchant item picker
	// for the scroll item id.
	GameServerChooseInventoryItem = 0x6f
	// GameServerEnchantResult closes the enchant window with the result code.
	GameServerEnchantResult = 0x81
)

// GameServerEtcStatusUpdate is the wire opcode for EtcStatusUpdate.
const GameServerEtcStatusUpdate = 0xf3

// GameServerEventTrigger is the wire opcode for EventTrigger, which turns a
// client-side map effect on or off.
const GameServerEventTrigger = 0xcf

// GameServerExGetBossRecord is the extended sub-opcode of ExGetBossRecord.
const GameServerExGetBossRecord uint16 = 0x0033

// GameServerExHeroList is the extended sub-opcode of ExHeroList.
const GameServerExHeroList uint16 = 0x0023

// GameServerExtended is the first byte for game server packets with a
// little-endian uint16 sub-opcode.
const GameServerExtended = 0xfe

// Extended server packet opcodes.
const (
	GameServerExRegenMax                  uint16 = 0x0001
	GameServerExSendManorList             uint16 = 0x001b
	GameServerExAutoSoulShot              uint16 = 0x0012
	GameServerExEnchantSkillList          uint16 = 0x0017
	GameServerExEnchantSkillInfo          uint16 = 0x0018
	GameServerExShowQuestInfo             uint16 = 0x0019
	GameServerExMailArrived               uint16 = 0x002d
	GameServerExStorageMaxCount           uint16 = 0x002e
	GameServerExSetCompassZoneCode        uint16 = 0x0032
	GameServerExPledgeCrestLarge          uint16 = 0x0028
	GameServerExPledgeSkillList           uint16 = 0x0039
	GameServerExCursedWeaponList          uint16 = 0x0045
	GameServerExCursedWeaponLocation      uint16 = 0x0046
	GameServerExUseSharedGroupItem        uint16 = 0x0049
	GameServerExShowVariationMakeWindow   uint16 = 0x0050
	GameServerExShowVariationCancelWindow uint16 = 0x0051
	GameServerExConfirmVariationItem      uint16 = 0x0052
	GameServerExConfirmVariationRefiner   uint16 = 0x0053
	GameServerExConfirmVariationGemstone  uint16 = 0x0054
	GameServerExVariationResult           uint16 = 0x0055
	GameServerExConfirmCancelItem         uint16 = 0x0056
	GameServerExVariationCancelResult     uint16 = 0x0057
)

// GameServerExServerPrimitive is the extended sub-opcode of ExServerPrimitive.
const GameServerExServerPrimitive uint16 = 0x0024

// GameServerExColosseumFenceInfo is the extended sub-opcode for
// ExColosseumFenceInfo, which shows a fence.
const GameServerExColosseumFenceInfo uint16 = 0x0009

// Extended opcodes of the fishing packets.
const (
	GameServerExFishingStart       uint16 = 0x0013
	GameServerExFishingEnd         uint16 = 0x0014
	GameServerExFishingStartCombat uint16 = 0x0015
	GameServerExFishingHpRegen     uint16 = 0x0016
)

// GameServerFlyToLocation is the wire opcode for FlyToLocation.
const GameServerFlyToLocation byte = 0xC5

// Friend and block list packet opcodes.
const (
	GameServerFriendAddRequestResult = 0x77
	GameServerL2FriendStatus         = 0xfc
	GameServerFriendAddRequest       = 0x7d
	GameServerL2Friend               = 0xfb
	GameServerL2FriendSay            = 0xfd
)

// GameServerFriendList is the wire opcode for FriendList.
const GameServerFriendList = 0xfa

// Opcodes of the game master's views of a character.
const (
	GameServerGMViewCharacterInfo         = 0x8f
	GameServerGMViewSkillInfo             = 0x91
	GameServerGMViewQuestList             = 0x93
	GameServerGMViewWarehouseWithdrawList = 0x95
)

// GameServerGMViewItemList is the wire opcode for a game master's view of an
// inventory.
const GameServerGMViewItemList = 0x94

// GameServerGMViewPledgeInfo is the wire opcode for a game master's view of a
// player's clan.
const GameServerGMViewPledgeInfo = 0x90

const (
	// GameServerSpawnItem is the wire opcode for a ground item entering sight.
	GameServerSpawnItem = 0x0b
	// GameServerDropItem is the wire opcode for the animated item drop packet.
	GameServerDropItem = 0x0c
	// GameServerGetItem is the wire opcode for the animated item pickup packet.
	GameServerGetItem = 0x0d
)

// Symbol maker window opcodes.
const (
	GameServerHennaEquipList       = 0xe2
	GameServerHennaItemInfo        = 0xe3
	GameServerHennaUnequipList     = 0xe5
	GameServerHennaItemUnequipInfo = 0xe6
)

// Opcodes of the equipped-dye summaries.
const (
	GameServerHennaInfo   = 0xe4
	GameServerGMHennaInfo = 0xea
)

// GameServerInventoryUpdate is the wire opcode for player inventory deltas.
const GameServerInventoryUpdate = 0x27

// GameServerItemList is the wire opcode for ItemList, the full inventory sent on
// world entry and after any load that replaces the client's item state
// wholesale.
const GameServerItemList = 0x1b

// Wire opcodes of the client windows and animations an item opens or plays
// without any other effect.
const (
	GameServerShowMiniMap    = 0x9d
	GameServerDice           = 0xd4
	GameServerShowCalculator = 0xdc
	GameServerShowXMasSeal   = 0xf2
)

const (
	// GameServerRevive is the wire opcode for Revive.
	GameServerRevive = 0x07
	// GameServerRestartResponse is the wire opcode for RestartResponse.
	GameServerRestartResponse = 0x5f
	// GameServerLeaveWorld is the wire opcode for LeaveWorld.
	GameServerLeaveWorld = 0x7e
)

const (
	// GameServerMagicSkillUse is the wire opcode for MagicSkillUse.
	GameServerMagicSkillUse byte = 0x48
	// GameServerSetupGauge is the wire opcode for SetupGauge.
	GameServerSetupGauge byte = 0x6d
	// GameServerMagicSkillLaunched is the wire opcode for MagicSkillLaunched.
	GameServerMagicSkillLaunched byte = 0x76
	// GameServerMagicSkillCanceled is the wire opcode for MagicSkillCanceled.
	GameServerMagicSkillCanceled byte = 0x49
)

// Opcodes of the manor manager's trade windows.
const (
	GameServerBuyListSeed                    = 0xe8
	GameServerSellListProcure                = 0xe9
	GameServerExShowSellCropList      uint16 = 0x0021
	GameServerExShowProcureCropDetail uint16 = 0x0022
)

// Extended sub-opcodes of the manor information and setting windows.
const (
	GameServerExShowSeedInfo         uint16 = 0x001c
	GameServerExShowCropInfo         uint16 = 0x001d
	GameServerExShowManorDefaultInfo uint16 = 0x001e
	GameServerExShowSeedSetting      uint16 = 0x001f
	GameServerExShowCropSetting      uint16 = 0x0020
)

// GameServerMonRaceInfo is the wire opcode for MonRaceInfo, the monster race
// track's race state.
const GameServerMonRaceInfo = 0xdd

const (
	// GameServerStopMove is the wire opcode for StopMove.
	GameServerStopMove byte = 0x47
	// GameServerValidateLocation is the wire opcode for ValidateLocation.
	GameServerValidateLocation byte = 0x61
	// GameServerStartRotation is the wire opcode for StartRotation.
	GameServerStartRotation byte = 0x62
	// GameServerStopRotation is the wire opcode for StopRotation.
	GameServerStopRotation byte = 0x63
)

// GameServerMoveToLocation is the wire opcode for MoveToLocation, sent when a
// visible creature starts moving toward a world coordinate.
const GameServerMoveToLocation = 0x01

// GameServerMoveToPawn is the wire opcode for MoveToPawn, sent when a visible
// creature moves toward a target object.
const GameServerMoveToPawn = 0x60

// GameServerMultiSellList is the wire opcode of MultiSellList, one page of a
// multisell window.
const GameServerMultiSellList = 0xd0

// GameServerNewCharacterSuccess is the wire opcode for NewCharacterSuccess,
// listing the professions the character-creation screen offers.
const GameServerNewCharacterSuccess = 0x17

// GameServerNpcHtmlMessage is the wire opcode for NpcHtmlMessage.
const GameServerNpcHtmlMessage = 0x0f

// GameServerNPCInfo is the wire opcode for a visible NPC entering sight.
const GameServerNPCInfo = 0x16

// GameServerServerObjectInfo is the wire opcode for a stationary NPC update.
const GameServerServerObjectInfo = 0x8c

// GameServerNpcSay is the wire opcode for NpcSay.
const GameServerNpcSay = 0x02

const (
	// GameServerObserverStart puts the client in observer mode at a
	// viewpoint.
	GameServerObserverStart = 0xdf
	// GameServerObserverEnd takes the client out of observer mode, back to
	// the position it left.
	GameServerObserverEnd = 0xe0
)

// Olympiad match server packet sub-opcodes.
const (
	GameServerExOlympiadUserInfo    uint16 = 0x0029
	GameServerExOlympiadSpelledInfo uint16 = 0x002a
	GameServerExOlympiadMode        uint16 = 0x002b
	GameServerExOlympiadMatchEnd    uint16 = 0x002c
)

// Party and command channel packet opcodes.
const (
	GameServerAskJoinParty              = 0x39
	GameServerJoinParty                 = 0x3a
	GameServerPartySmallWindowAll       = 0x4e
	GameServerPartySmallWindowAdd       = 0x4f
	GameServerPartySmallWindowDeleteAll = 0x50
	GameServerPartySmallWindowDelete    = 0x51
	GameServerPartySmallWindowUpdate    = 0x52
	GameServerPartyMemberPosition       = 0xa7

	GameServerExOpenMPCC                uint16 = 0x0025
	GameServerExCloseMPCC               uint16 = 0x0026
	GameServerExAskJoinMPCC             uint16 = 0x0027
	GameServerExMPCCShowPartyMemberInfo uint16 = 0x004a
	GameServerExMPCCPartyInfoUpdate     uint16 = 0x005a
)

// Party-matching packet opcodes.
const (
	GameServerPartyMatchList   = 0x96
	GameServerPartyMatchDetail = 0x97

	GameServerExPartyRoomMember              uint16 = 0x000e
	GameServerExClosePartyRoom               uint16 = 0x000f
	GameServerExManagePartyRoomMember        uint16 = 0x0010
	GameServerExAskJoinPartyRoom             uint16 = 0x0034
	GameServerExListPartyMatchingWaitingRoom uint16 = 0x0035
)

const (
	// GameServerPetStatusShow is the wire opcode for the small pet action/status
	// window toggle packet.
	GameServerPetStatusShow = 0xb0
	// GameServerPetInventoryUpdate is the wire opcode for pet inventory deltas.
	GameServerPetInventoryUpdate = 0xb3
	// GameServerPetItemList is the wire opcode for a full pet inventory snapshot.
	GameServerPetItemList = 0xb2
	// GameServerPetDelete tells the owner to remove a pet/servitor object from
	// the client.
	GameServerPetDelete = 0xb6
	// GameServerSetSummonRemainTime is the wire opcode for a servitor's
	// remaining-lifetime bar.
	GameServerSetSummonRemainTime = 0xd1
)

// GameServerPetInfo is the wire opcode for the owner-only pet/servitor spawn and
// refresh window.
const (
	GameServerPetInfo         = 0xb1
	GameServerPetStatusUpdate = 0xb5
)

// GameServerPetitionVote is the wire opcode for PetitionVote.
const GameServerPetitionVote = 0xf6

// GameServerPlaySound is the wire opcode for PlaySound.
const GameServerPlaySound = 0x98

// Clan packet opcodes.
const (
	GameServerManagePledgePower          = 0x30
	GameServerAskJoinPledge              = 0x32
	GameServerJoinPledge                 = 0x33
	GameServerPledgeShowMemberListAdd    = 0x55
	GameServerPledgeShowMemberListDelete = 0x56
	GameServerPledgeShowMemberListDelAll = 0x82
	GameServerPledgeInfo                 = 0x83
	GameServerPledgeShowInfoUpdate       = 0x88
	GameServerPledgeStatusChanged        = 0xcd

	GameServerExPledgePowerGradeList    uint16 = 0x003b
	GameServerExPledgeReceivePowerInfo  uint16 = 0x003c
	GameServerExPledgeReceiveMemberInfo uint16 = 0x003d
)

// Clan war and sub-unit extended opcodes.
const (
	GameServerExPledgeReceiveWarList         uint16 = 0x003e
	GameServerExPledgeReceiveSubPledgeCreate uint16 = 0x003f
)

const (
	// GameServerPledgeCrest is the wire opcode for PledgeCrest.
	GameServerPledgeCrest = 0x6c
	// GameServerAllyCrest is the wire opcode for AllyCrest.
	GameServerAllyCrest = 0xae
)

const (
	// GameServerPledgeShowMemberListAll is the wire opcode for a pledge member list.
	GameServerPledgeShowMemberListAll = 0x53
	// GameServerPledgeShowMemberListUpdate is the wire opcode for a pledge member row update.
	GameServerPledgeShowMemberListUpdate = 0x54
)

// GameServerExPledgeSkillListAdd is the extended sub-opcode of the clan skill
// list's single-skill addition.
const GameServerExPledgeSkillListAdd uint16 = 0x003a

// Private store and workshop opcodes.
const (
	GameServerPrivateStoreManageListSell = 0x9a
	GameServerPrivateStoreListSell       = 0x9b
	GameServerPrivateStoreMsgSell        = 0x9c
	GameServerPrivateStoreManageListBuy  = 0xb7
	GameServerPrivateStoreListBuy        = 0xb8
	GameServerPrivateStoreMsgBuy         = 0xb9
	GameServerRecipeShopManageList       = 0xd8
	GameServerRecipeShopSellList         = 0xd9
	GameServerRecipeShopItemInfo         = 0xda
	GameServerRecipeShopMsg              = 0xdb
)

// GameServerQuestList is the wire opcode for QuestList.
const GameServerQuestList = 0x80

// GameServerExShowQuestMark is the extended sub-opcode of ExShowQuestMark.
const GameServerExShowQuestMark uint16 = 0x001a

// Recipe book opcodes.
const (
	GameServerRecipeBookItemList = 0xd6
	GameServerRecipeItemMakeInfo = 0xd7
)

// GameServerRelationChanged is the wire opcode for RelationChanged.
const GameServerRelationChanged = 0xce

const GameServerRide = 0x86

// GameServerExShowScreenMessage is the extended opcode of an on-screen
// message.
const GameServerExShowScreenMessage uint16 = 0x0038

// GameServerSendMacroList is the wire opcode for SendMacroList.
const GameServerSendMacroList = 0xe7

// GameServerServerClose is the wire opcode for ServerClose, the empty frame a
// game client receives immediately before its connection is closed.
const GameServerServerClose = 0x26

const (
	// GameServerShopPreviewList is the wire opcode for a merchant's try-on
	// window.
	GameServerShopPreviewList = 0xef
	// GameServerShopPreviewInfo is the wire opcode showing items tried on.
	GameServerShopPreviewInfo = 0xf0
)

const (
	// GameServerSellList is the wire opcode for the merchant sell-to-NPC item list.
	GameServerSellList = 0x10
	// GameServerBuyList is the wire opcode for the merchant buy-from-NPC item list.
	GameServerBuyList = 0x11
	// GameServerTradeStart is the wire opcode for a newly opened direct-trade window.
	GameServerTradeStart = 0x1e
	// GameServerTradeOwnAdd is the wire opcode for adding an item on the sender side.
	GameServerTradeOwnAdd = 0x20
	// GameServerTradeOtherAdd is the wire opcode for adding an item on the partner side.
	GameServerTradeOtherAdd = 0x21
	// GameServerSendTradeDone is the wire opcode for final trade result.
	GameServerSendTradeDone = 0x22
	// GameServerSendTradeRequest is the wire opcode for a pending direct-trade request.
	GameServerSendTradeRequest = 0x5e
	// GameServerTradePressOwnOk is the wire opcode shown when the local player confirms.
	GameServerTradePressOwnOk = 0x75
	// GameServerTradePressOtherOk is the wire opcode shown when the trade partner confirms.
	GameServerTradePressOtherOk = 0x7c
	// GameServerTradeItemUpdate is the wire opcode for refreshing trade-offer availability.
	GameServerTradeItemUpdate = 0x74
	// GameServerTradeUpdate is the wire opcode for one trade-offer availability row.
	GameServerTradeUpdate = 0x74
)

const (
	// GameServerShortCutRegister is the wire opcode for ShortCutRegister.
	GameServerShortCutRegister = 0x44
	// GameServerShortCutInit is the wire opcode for ShortCutInit.
	GameServerShortCutInit = 0x45
	// GameServerShortCutDelete is the wire opcode for ShortCutDelete.
	GameServerShortCutDelete = 0x46
)

// GameServerShowBoard is the wire opcode for ShowBoard, the community board
// window.
const GameServerShowBoard = 0x6e

// Siege packet opcodes.
const (
	GameServerSiegeInfo         = 0xc9
	GameServerSiegeAttackerList = 0xca
	GameServerSiegeDefenderList = 0xcb
)

// GameServerSkillCoolTime is the wire opcode for SkillCoolTime.
const GameServerSkillCoolTime = 0xc1

// GameServerSkillList is the wire opcode for SkillList, the character's known
// skills sent on world entry and after any change to that set.
const GameServerSkillList = 0x58

// Sky packets switch every receiving client's sky rendering between day and
// night. SunRise and SunSet carry only their opcode. The server sends them
// only on an explicit operator request; the game clock's own day/night
// crossings do not send them.
const (
	// GameServerSunRise is the wire opcode for SunRise, which turns the
	// client's sky to day.
	GameServerSunRise = 0x1c
	// GameServerSunSet is the wire opcode for SunSet, which turns the client's
	// sky to night.
	GameServerSunSet = 0x1d
)

// GameServerExRedSky is the extended sub-opcode for ExRedSky, which tints the
// client's sky red for a number of seconds.
const GameServerExRedSky uint16 = 0x0040

// GameServerSpecialCamera is the wire opcode for SpecialCamera, which plays a
// cutscene camera shot around an object.
const GameServerSpecialCamera = 0xc7

// GameServerExPlayScene is the extended opcode of ExPlayScene, which plays the
// client's built-in scene. The packet has no body.
const GameServerExPlayScene uint16 = 0x005b

// GameServerSSQInfo is the wire opcode for SSQInfo, the seven-signs sky state
// sent right after a character slot is chosen and on every period change.
const GameServerSSQInfo = 0xf8

// GameServerSSQStatus is the wire opcode for SSQStatus, one page of the Record
// of Seven Signs.
const GameServerSSQStatus = 0xf5

const (
	// GameServerAutoAttackStart is the wire opcode for AutoAttackStart.
	GameServerAutoAttackStart byte = 0x2b
	// GameServerSocialAction is the wire opcode for SocialAction.
	GameServerSocialAction byte = 0x2d
	// GameServerChangeMoveType is the wire opcode for ChangeMoveType.
	GameServerChangeMoveType byte = 0x2e
	// GameServerChangeWaitType is the wire opcode for ChangeWaitType.
	GameServerChangeWaitType byte = 0x2f
)

const (
	// GameServerAbnormalStatusUpdate is the wire opcode for AbnormalStatusUpdate.
	GameServerAbnormalStatusUpdate byte = 0x7f
	// GameServerShortBuffStatusUpdate is the wire opcode for ShortBuffStatusUpdate.
	GameServerShortBuffStatusUpdate byte = 0xf4
)

// GameServerPartySpelled is the wire opcode for PartySpelled, the effect icon
// list a party sees of one member or of a member's summon.
const GameServerPartySpelled byte = 0xee

// GameServerSystemMessage is the wire opcode for a system message.
const GameServerSystemMessage = 0x64

const (
	// GameServerStatusUpdate is the wire opcode for StatusUpdate.
	GameServerStatusUpdate byte = 0x0e
	// GameServerTargetSelected is the wire opcode broadcast when a player selects a target.
	GameServerTargetSelected byte = 0x29
	// GameServerTargetUnselected is the wire opcode broadcast when a player clears target.
	GameServerTargetUnselected byte = 0x2a
	// GameServerMyTargetSelected is the wire opcode sent to the selecting player.
	GameServerMyTargetSelected byte = 0xa6
)

// GameServerTeleportToLocation is the wire opcode for TeleportToLocation, sent
// when an object's position changes discontinuously (as opposed to a
// walked/run movement).
const GameServerTeleportToLocation = 0x28

// GameServerTitleUpdate is the wire opcode for TitleUpdate.
const GameServerTitleUpdate = 0xcc

// The tutorial window's opcodes.
const (
	GameServerTutorialShowHTML          = 0xa0
	GameServerTutorialShowQuestionMark  = 0xa1
	GameServerTutorialEnableClientEvent = 0xa2
	GameServerTutorialCloseHTML         = 0xa3
)

// GameServerRadarControl is the wire opcode of RadarControl.
const GameServerRadarControl = 0xeb

// GameServerExMultiPartyCommandChannelInfo is the extended opcode of the
// command channel overview.
const GameServerExMultiPartyCommandChannelInfo uint16 = 0x0030

// GameServerUserInfo is the wire opcode for UserInfo, the full self-status
// packet sent on world entry and after any change to a character's own
// visible state.
const GameServerUserInfo = 0x04

// Boat packet opcodes.
const (
	// GameServerVehicleInfo shows a boat where it stands, facing where it faces.
	GameServerVehicleInfo = 0x59
	// GameServerVehicleDeparture sets a boat moving toward a point at a given
	// move and rotation speed.
	GameServerVehicleDeparture = 0x5a
	// GameServerOnVehicleCheckLocation corrects a passenger's view of the boat
	// it rides on.
	GameServerOnVehicleCheckLocation = 0x5b
	// GameServerVehicleStarted tells whether a boat runs its route.
	GameServerVehicleStarted = 0xba
)

// Boat passenger packet opcodes.
const (
	// GameServerGetOnVehicle shows a player aboard a boat, standing at a point
	// of its deck.
	GameServerGetOnVehicle = 0x5c
	// GameServerGetOffVehicle shows a player stepping off a boat.
	GameServerGetOffVehicle = 0x5d
	// GameServerMoveToLocationInVehicle shows a player walking across a boat's
	// deck.
	GameServerMoveToLocationInVehicle = 0x71
	// GameServerStopMoveInVehicle stops a player's walk on a boat's deck.
	GameServerStopMoveInVehicle = 0x72
	// GameServerValidateLocationInVehicle corrects a player's position on a
	// boat's deck. Nothing sends it: a passenger's drift is corrected with
	// GetOnVehicle instead.
	GameServerValidateLocationInVehicle = 0x73
)

// GameServerVersionCheck is the wire opcode for VersionCheck, the first packet
// this server sends after a client connects: cleartext, since it carries
// the connection's XOR cipher key itself, arming encryption for every
// packet after it in both directions.
const GameServerVersionCheck = 0x00

const (
	// GameServerWarehouseDepositList is the wire opcode for WarehouseDepositList.
	GameServerWarehouseDepositList = 0x41
	// GameServerWarehouseWithdrawList is the wire opcode for WarehouseWithdrawList.
	GameServerWarehouseWithdrawList = 0x42
	// GameServerPackageToList is the wire opcode for PackageToList.
	GameServerPackageToList = 0xc2
	// GameServerPackageSendableList is the wire opcode for PackageSendableList.
	GameServerPackageSendableList = 0xc3
)

const (
	// GameServerDoorInfo is the wire opcode for DoorInfo, the initial door state.
	GameServerDoorInfo = 0x4c
	// GameServerDoorStatusUpdate is the wire opcode for a door state update.
	GameServerDoorStatusUpdate = 0x4d
	// GameServerStaticObjectInfo is the wire opcode for StaticObjectInfo.
	GameServerStaticObjectInfo = 0x99
	// GameServerChairSit is the wire opcode for ChairSit.
	GameServerChairSit = 0xe1
	// GameServerShowTownMap is the wire opcode for ShowTownMap.
	GameServerShowTownMap = 0xde
)
