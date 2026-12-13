package serverpackets

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// reread decodes a payload with a shared layout and encodes what it read.
type reread func(payload []byte) ([]byte, error)

func rereads[T any](encode func(*wire.Writer, T), decode func([]byte) (T, error)) reread {
	return func(payload []byte) ([]byte, error) {
		p, err := decode(payload)
		if err != nil {
			return nil, err
		}
		var w wire.Writer
		encode(&w, p)
		return w.Bytes(), nil
	}
}

func rereadsBare(encode func(*wire.Writer), decode func([]byte) error) reread {
	return func(payload []byte) ([]byte, error) {
		if err := decode(payload); err != nil {
			return nil, err
		}
		var w wire.Writer
		encode(&w)
		return w.Bytes(), nil
	}
}

// TestSharedDecodersReadTheReferencePackets feeds every packet of
// testdata/packets.golden that the shared module lays out to its decoder: a
// client built on it reads what the reference sends, field for field.
func TestSharedDecodersReadTheReferencePackets(t *testing.T) {
	layouts := map[byte]reread{
		OpcodeVersionCheck:       rereads(layout.EncodeVersionCheck, layout.DecodeVersionCheck),
		OpcodeAuthLoginFail:      rereads(layout.EncodeAuthLoginFail, layout.DecodeAuthLoginFail),
		OpcodeCharCreateOk:       rereadsBare(layout.EncodeCharCreateOk, layout.DecodeCharCreateOk),
		OpcodeCharCreateFail:     rereads(layout.EncodeCharCreateFail, layout.DecodeCharCreateFail),
		OpcodeCharSelectInfo:     rereads(layout.EncodeCharSelectInfo, layout.DecodeCharSelectInfo),
		OpcodeServerClose:        rereadsBare(layout.EncodeServerClose, layout.DecodeServerClose),
		OpcodeLeaveWorld:         rereadsBare(layout.EncodeLeaveWorld, layout.DecodeLeaveWorld),
		OpcodeActionFailed:       rereadsBare(layout.EncodeActionFailed, layout.DecodeActionFailed),
		OpcodeDie:                rereads(layout.EncodeDie, layout.DecodeDie),
		OpcodeRevive:             rereads(layout.EncodeRevive, layout.DecodeRevive),
		OpcodeDeleteObject:       rereads(layout.EncodeDeleteObject, layout.DecodeDeleteObject),
		OpcodeMoveToLocation:     rereads(layout.EncodeMoveToLocation, layout.DecodeMoveToLocation),
		OpcodeMoveToPawn:         rereads(layout.EncodeMoveToPawn, layout.DecodeMoveToPawn),
		OpcodeStopMove:           rereads(layout.EncodeStopMove, layout.DecodeStopMove),
		OpcodeValidateLocation:   rereads(layout.EncodeValidateLocation, layout.DecodeValidateLocation),
		OpcodeTeleportToLocation: rereads(layout.EncodeTeleportToLocation, layout.DecodeTeleportToLocation),
		OpcodeChangeMoveType:     rereads(layout.EncodeChangeMoveType, layout.DecodeChangeMoveType),
		OpcodeChangeWaitType:     rereads(layout.EncodeChangeWaitType, layout.DecodeChangeWaitType),
		OpcodeMyTargetSelected:   rereads(layout.EncodeMyTargetSelected, layout.DecodeMyTargetSelected),
		OpcodeTargetSelected:     rereads(layout.EncodeTargetSelected, layout.DecodeTargetSelected),
		OpcodeTargetUnselected:   rereads(layout.EncodeTargetUnselected, layout.DecodeTargetUnselected),
		OpcodeStatusUpdate:       rereads(layout.EncodeStatusUpdate, layout.DecodeStatusUpdate),
		OpcodeAutoAttackStart:    rereads(layout.EncodeAutoAttackStart, layout.DecodeAutoAttackStart),
		OpcodeAutoAttackStop:     rereads(layout.EncodeAutoAttackStop, layout.DecodeAutoAttackStop),
		OpcodeMagicSkillUse:      rereads(layout.EncodeMagicSkillUse, layout.DecodeMagicSkillUse),
		OpcodeMagicSkillLaunched: rereads(layout.EncodeMagicSkillLaunched, layout.DecodeMagicSkillLaunched),
		OpcodeMagicSkillCanceled: rereads(layout.EncodeMagicSkillCanceled, layout.DecodeMagicSkillCanceled),
		OpcodeSetupGauge:         rereads(layout.EncodeSetupGauge, layout.DecodeSetupGauge),

		OpcodeUserInfo:            rereads(byValue(layout.EncodeUserInfo), layout.DecodeUserInfo),
		OpcodeCharInfo:            rereads(byValue(layout.EncodeCharInfo), layout.DecodeCharInfo),
		OpcodeCharSelected:        rereads(layout.EncodeCharSelected, layout.DecodeCharSelected),
		OpcodeNPCInfo:             rereads(byValue(layout.EncodeNPCInfo), layout.DecodeNPCInfo),
		OpcodeServerObjectInfo:    rereads(layout.EncodeServerObjectInfo, layout.DecodeServerObjectInfo),
		OpcodeAttack:              rereads(layout.EncodeAttack, layout.DecodeAttack),
		OpcodeFlyToLocation:       rereads(layout.EncodeFlyToLocation, layout.DecodeFlyToLocation),
		OpcodePetStatusShow:       rereads(layout.EncodePetStatusShow, layout.DecodePetStatusShow),
		OpcodePetDelete:           rereads(layout.EncodePetDelete, layout.DecodePetDelete),
		OpcodeSetSummonRemainTime: rereads(layout.EncodeSetSummonRemainTime, layout.DecodeSetSummonRemainTime),
		OpcodePetItemList:         rereads(layout.EncodePetItemList, layout.DecodePetItemList),
		OpcodePetInventoryUpdate:  rereads(layout.EncodePetInventoryUpdate, layout.DecodePetInventoryUpdate),
		OpcodeGMViewCharacterInfo: rereads(layout.EncodeGMViewCharacterInfo, layout.DecodeGMViewCharacterInfo),
		OpcodeGMViewSkillInfo:     rereads(layout.EncodeGMViewSkillInfo, layout.DecodeGMViewSkillInfo),
		OpcodeGMViewQuestList:     rereads(layout.EncodeGMViewQuestList, layout.DecodeGMViewQuestList),
		OpcodeGMViewWarehouseWithdrawList: rereads(layout.EncodeGMViewWarehouseWithdrawList, func(p []byte) (layout.GMViewWarehouseWithdrawList, error) {
			return layout.DecodeGMViewWarehouseWithdrawList(p, goldenEquipable)
		}),
		OpcodeDoorInfo:         rereads(layout.EncodeDoorInfo, layout.DecodeDoorInfo),
		OpcodeDoorStatusUpdate: rereads(layout.EncodeDoorStatusUpdate, layout.DecodeDoorStatusUpdate),
		OpcodeStaticObjectInfo: rereads(layout.EncodeStaticObjectInfo, layout.DecodeStaticObjectInfo),
		OpcodeChairSit:         rereads(layout.EncodeChairSit, layout.DecodeChairSit),
		OpcodeShowTownMap:      rereads(layout.EncodeShowTownMap, layout.DecodeShowTownMap),
		OpcodeMonRaceInfo:      rereads(layout.EncodeMonRaceInfo, layout.DecodeMonRaceInfo),
		OpcodeSpecialCamera:    rereads(layout.EncodeSpecialCamera, layout.DecodeSpecialCamera),
		OpcodeSSQInfo:          rereads(layout.EncodeSSQInfo, layout.DecodeSSQInfo),
		OpcodeSSQStatus:        rereads(layout.EncodeSSQStatus, layout.DecodeSSQStatus),

		OpcodeCreatureSay:           rereads(layout.EncodeCreatureSay, layout.DecodeCreatureSay),
		OpcodeSystemMessage:         rereads(layout.EncodeSystemMessage, layout.DecodeSystemMessage),
		OpcodeConfirmDlg:            rereads(layout.EncodeConfirmDlg, layout.DecodeConfirmDlg),
		OpcodeSkillList:             rereads(layout.EncodeSkillList, layout.DecodeSkillList),
		OpcodeSkillCoolTime:         rereads(layout.EncodeSkillCoolTime, layout.DecodeSkillCoolTime),
		OpcodeAcquireSkillList:      rereads(layout.EncodeAcquireSkillList, layout.DecodeAcquireSkillList),
		OpcodeAcquireSkillInfo:      rereads(layout.EncodeAcquireSkillInfo, layout.DecodeAcquireSkillInfo),
		OpcodeAcquireSkillDone:      rereadsBare(layout.EncodeAcquireSkillDone, layout.DecodeAcquireSkillDone),
		OpcodeRelationChanged:       rereads(layout.EncodeRelationChanged, layout.DecodeRelationChanged),
		OpcodeEtcStatusUpdate:       rereads(layout.EncodeEtcStatusUpdate, layout.DecodeEtcStatusUpdate),
		OpcodeAbnormalStatusUpdate:  rereads(layout.EncodeAbnormalStatusUpdate, layout.DecodeAbnormalStatusUpdate),
		OpcodeShortBuffStatusUpdate: rereads(layout.EncodeShortBuffStatusUpdate, layout.DecodeShortBuffStatusUpdate),
		OpcodePartySpelled:          rereads(layout.EncodePartySpelled, layout.DecodePartySpelled),
		OpcodeChooseInventoryItem:   rereads(layout.EncodeChooseInventoryItem, layout.DecodeChooseInventoryItem),
		OpcodeEnchantResult:         rereads(layout.EncodeEnchantResult, layout.DecodeEnchantResult),
		OpcodeSpawnItem:             rereads(layout.EncodeSpawnItem, layout.DecodeSpawnItem),
		OpcodeDropItem:              rereads(layout.EncodeDropItem, layout.DecodeDropItem),
		OpcodeGetItem:               rereads(layout.EncodeGetItem, layout.DecodeGetItem),
		OpcodeSiegeInfo:             rereads(layout.EncodeSiegeInfo, layout.DecodeSiegeInfo),
		OpcodeSiegeAttackerList:     rereads(layout.EncodeSiegeAttackerList, layout.DecodeSiegeAttackerList),
		OpcodeSiegeDefenderList:     rereads(layout.EncodeSiegeDefenderList, layout.DecodeSiegeDefenderList),

		OpcodePartySmallWindowAll:        rereads(layout.EncodePartySmallWindowAll, layout.DecodePartySmallWindowAll),
		OpcodePartySmallWindowAdd:        rereads(layout.EncodePartySmallWindowAdd, layout.DecodePartySmallWindowAdd),
		OpcodePartySmallWindowDelete:     rereads(layout.EncodePartySmallWindowDelete, layout.DecodePartySmallWindowDelete),
		OpcodePartySmallWindowUpdate:     rereads(layout.EncodePartySmallWindowUpdate, layout.DecodePartySmallWindowUpdate),
		OpcodePartyMemberPosition:        rereads(layout.EncodePartyMemberPosition, layout.DecodePartyMemberPosition),
		OpcodeAskJoinParty:               rereads(layout.EncodeAskJoinParty, layout.DecodeAskJoinParty),
		OpcodeJoinParty:                  rereads(layout.EncodeJoinParty, layout.DecodeJoinParty),
		OpcodePledgeShowInfoUpdate:       rereads(layout.EncodePledgeShowInfoUpdate, layout.DecodePledgeShowInfoUpdate),
		OpcodePledgeShowMemberListDelete: rereads(layout.EncodePledgeShowMemberListDelete, layout.DecodePledgeShowMemberListDelete),
		OpcodePledgeInfo:                 rereads(layout.EncodePledgeInfo, layout.DecodePledgeInfo),
		OpcodePledgeStatusChanged:        rereads(layout.EncodePledgeStatusChanged, layout.DecodePledgeStatusChanged),
		OpcodeAskJoinPledge:              rereads(layout.EncodeAskJoinPledge, layout.DecodeAskJoinPledge),
		OpcodeJoinPledge:                 rereads(layout.EncodeJoinPledge, layout.DecodeJoinPledge),
		OpcodeManagePledgePower:          rereads(layout.EncodeManagePledgePower, layout.DecodeManagePledgePower),
		OpcodePledgeShowMemberListAll:    rereads(layout.EncodePledgeShowMemberListAll, layout.DecodePledgeShowMemberListAll),
		OpcodePledgeShowMemberListAdd:    rereads(layout.EncodePledgeShowMemberListAdd, layout.DecodePledgeShowMemberListAdd),
		OpcodePledgeShowMemberListUpdate: rereads(layout.EncodePledgeShowMemberListUpdate, layout.DecodePledgeShowMemberListUpdate),
		OpcodeGMViewPledgeInfo:           rereads(layout.EncodeGMViewPledgeInfo, layout.DecodeGMViewPledgeInfo),
		OpcodePledgeCrest:                rereads(layout.EncodePledgeCrest, layout.DecodePledgeCrest),
		OpcodeAllyCrest:                  rereads(layout.EncodeAllyCrest, layout.DecodeAllyCrest),
		OpcodeNpcHtmlMessage:             rereads(layout.EncodeNpcHtmlMessage, layout.DecodeNpcHtmlMessage),
		OpcodePartyMatchList:             rereads(layout.EncodePartyMatchList, layout.DecodePartyMatchList),
		OpcodePartyMatchDetail:           rereads(layout.EncodePartyMatchDetail, layout.DecodePartyMatchDetail),
		OpcodeShowBoard:                  rereads(layout.EncodeShowBoard, layout.DecodeShowBoard),
		OpcodePartySmallWindowDeleteAll:  rereadsBare(layout.EncodePartySmallWindowDeleteAll, layout.DecodePartySmallWindowDeleteAll),
		OpcodePledgeShowMemberListDelAll: rereadsBare(layout.EncodePledgeShowMemberListDeleteAll, layout.DecodePledgeShowMemberListDeleteAll),

		OpcodeVehicleInfo:               rereads(layout.EncodeVehicleInfo, layout.DecodeVehicleInfo),
		OpcodeVehicleDeparture:          rereads(layout.EncodeVehicleDeparture, layout.DecodeVehicleDeparture),
		OpcodeOnVehicleCheckLocation:    rereads(layout.EncodeOnVehicleCheckLocation, layout.DecodeOnVehicleCheckLocation),
		OpcodeVehicleStarted:            rereads(layout.EncodeVehicleStarted, layout.DecodeVehicleStarted),
		OpcodeGetOnVehicle:              rereads(layout.EncodeGetOnVehicle, layout.DecodeGetOnVehicle),
		OpcodeGetOffVehicle:             rereads(layout.EncodeGetOffVehicle, layout.DecodeGetOffVehicle),
		OpcodeMoveToLocationInVehicle:   rereads(layout.EncodeMoveToLocationInVehicle, layout.DecodeMoveToLocationInVehicle),
		OpcodeStopMoveInVehicle:         rereads(layout.EncodeStopMoveInVehicle, layout.DecodeStopMoveInVehicle),
		OpcodeValidateLocationInVehicle: rereads(layout.EncodeValidateLocationInVehicle, layout.DecodeValidateLocationInVehicle),
		OpcodeTutorialShowHTML:          rereads(layout.EncodeTutorialShowHTML, layout.DecodeTutorialShowHTML),
		OpcodeTutorialShowQuestionMark:  rereads(layout.EncodeTutorialShowQuestionMark, layout.DecodeTutorialShowQuestionMark),
		OpcodeTutorialEnableClientEvent: rereads(layout.EncodeTutorialEnableClientEvent, layout.DecodeTutorialEnableClientEvent),
		OpcodeTutorialCloseHTML:         rereadsBare(layout.EncodeTutorialCloseHTML, layout.DecodeTutorialCloseHTML),
		OpcodeRadarControl:              rereads(layout.EncodeRadarControl, layout.DecodeRadarControl),
		OpcodeFriendAddRequestResult:    rereads(layout.EncodeFriendAddRequestResult, layout.DecodeFriendAddRequestResult),
		OpcodeL2FriendStatus:            rereads(layout.EncodeL2FriendStatus, layout.DecodeL2FriendStatus),
		OpcodeFriendAddRequest:          rereads(layout.EncodeFriendAddRequest, layout.DecodeFriendAddRequest),
		OpcodeL2Friend:                  rereads(layout.EncodeL2Friend, layout.DecodeL2Friend),
		OpcodeL2FriendSay:               rereads(layout.EncodeL2FriendSay, layout.DecodeL2FriendSay),
		OpcodeFriendList:                rereads(layout.EncodeFriendList, layout.DecodeFriendList),
		OpcodeObserverStart:             rereads(layout.EncodeObserverStart, layout.DecodeObserverStart),
		OpcodeObserverEnd:               rereads(layout.EncodeObserverEnd, layout.DecodeObserverEnd),
		OpcodeShowMiniMap:               rereads(layout.EncodeShowMiniMap, layout.DecodeShowMiniMap),
		OpcodeDice:                      rereads(layout.EncodeDice, layout.DecodeDice),
		OpcodeShowCalculator:            rereads(layout.EncodeShowCalculator, layout.DecodeShowCalculator),
		OpcodeShowXMasSeal:              rereads(layout.EncodeShowXMasSeal, layout.DecodeShowXMasSeal),
		OpcodeQuestList:                 rereads(layout.EncodeQuestList, layout.DecodeQuestList),
		OpcodeAskJoinAlly:               rereads(layout.EncodeAskJoinAlly, layout.DecodeAskJoinAlly),
		OpcodeAllianceInfo:              rereads(layout.EncodeAllianceInfo, layout.DecodeAllianceInfo),
		OpcodeCameraMode:                rereads(layout.EncodeCameraMode, layout.DecodeCameraMode),
		OpcodeCharDeleteFail:            rereads(layout.EncodeCharDeleteFail, layout.DecodeCharDeleteFail),
		OpcodeCharDeleteOk:              rereadsBare(layout.EncodeCharDeleteOk, layout.DecodeCharDeleteOk),
		OpcodeClanHallDecoration:        rereads(layout.EncodeClanHallDecoration, layout.DecodeClanHallDecoration),
		OpcodeEarthquake:                rereads(layout.EncodeEarthquake, layout.DecodeEarthquake),
		OpcodeEventTrigger:              rereads(layout.EncodeEventTrigger, layout.DecodeEventTrigger),
		OpcodeRestartResponse:           rereads(layout.EncodeRestartResponse, layout.DecodeRestartResponse),
		OpcodeStartRotation:             rereads(layout.EncodeStartRotation, layout.DecodeStartRotation),
		OpcodeStopRotation:              rereads(layout.EncodeStopRotation, layout.DecodeStopRotation),
		OpcodeNewCharacterSuccess:       rereads(layout.EncodeNewCharacterSuccess, layout.DecodeNewCharacterSuccess),
		OpcodeNpcSay:                    rereads(layout.EncodeNpcSay, layout.DecodeNpcSay),
		OpcodePetStatusUpdate:           rereads(layout.EncodePetStatusUpdate, layout.DecodePetStatusUpdate),
		OpcodePetInfo:                   rereads(layout.EncodePetInfo, layout.DecodePetInfo),
		OpcodePetitionVote:              rereadsBare(layout.EncodePetitionVote, layout.DecodePetitionVote),
		OpcodePlaySound:                 rereads(layout.EncodePlaySound, layout.DecodePlaySound),
		OpcodeRide:                      rereads(layout.EncodeRide, layout.DecodeRide),
		OpcodeShortCutInit:              rereads(layout.EncodeShortCutInit, layout.DecodeShortCutInit),
		OpcodeShortCutRegister:          rereads(layout.EncodeShortCutRegister, layout.DecodeShortCutRegister),
		OpcodeShortCutDelete:            rereads(layout.EncodeShortCutDelete, layout.DecodeShortCutDelete),
		OpcodeSunRise:                   rereadsBare(layout.EncodeSunRise, layout.DecodeSunRise),
		OpcodeSunSet:                    rereadsBare(layout.EncodeSunSet, layout.DecodeSunSet),
		OpcodeSocialAction:              rereads(layout.EncodeSocialAction, layout.DecodeSocialAction),
		OpcodeTitleUpdate:               rereads(layout.EncodeTitleUpdate, layout.DecodeTitleUpdate),

		OpcodeItemList:                   rereads(layout.EncodeItemList, layout.DecodeItemList),
		OpcodeInventoryUpdate:            rereads(layout.EncodeInventoryUpdate, layout.DecodeInventoryUpdate),
		OpcodeGMViewItemList:             rereads(layout.EncodeGMViewItemList, layout.DecodeGMViewItemList),
		OpcodePackageToList:              rereads(layout.EncodePackageToList, layout.DecodePackageToList),
		OpcodePackageSendableList:        rereads(layout.EncodePackageSendableList, layout.DecodePackageSendableList),
		OpcodeWarehouseDepositList:       rereads(layout.EncodeWarehouseDepositList, layout.DecodeWarehouseDepositList),
		OpcodeWarehouseWithdrawList:      rereads(layout.EncodeWarehouseWithdrawList, layout.DecodeWarehouseWithdrawList),
		OpcodeBuyList:                    rereads(layout.EncodeBuyList, layout.DecodeBuyList),
		OpcodeSellList:                   rereads(layout.EncodeSellList, layout.DecodeSellList),
		OpcodeSendTradeRequest:           rereads(layout.EncodeSendTradeRequest, layout.DecodeSendTradeRequest),
		OpcodeSendTradeDone:              rereads(layout.EncodeSendTradeDone, layout.DecodeSendTradeDone),
		OpcodeTradeStart:                 rereads(layout.EncodeTradeStart, layout.DecodeTradeStart),
		OpcodeTradeOwnAdd:                rereads(layout.EncodeTradeOwnAdd, layout.DecodeTradeOwnAdd),
		OpcodeTradeOtherAdd:              rereads(layout.EncodeTradeOtherAdd, layout.DecodeTradeOtherAdd),
		OpcodeTradeItemUpdate:            rereads(layout.EncodeTradeItemUpdate, layout.DecodeTradeItemUpdate),
		OpcodeShopPreviewList:            rereads(layout.EncodeShopPreviewList, layout.DecodeShopPreviewList),
		OpcodeShopPreviewInfo:            rereads(layout.EncodeShopPreviewInfo, layout.DecodeShopPreviewInfo),
		OpcodePrivateStoreManageListSell: rereads(layout.EncodePrivateStoreManageListSell, layout.DecodePrivateStoreManageListSell),
		OpcodePrivateStoreListSell:       rereads(layout.EncodePrivateStoreListSell, layout.DecodePrivateStoreListSell),
		OpcodePrivateStoreManageListBuy:  rereads(layout.EncodePrivateStoreManageListBuy, layout.DecodePrivateStoreManageListBuy),
		OpcodePrivateStoreListBuy:        rereads(layout.EncodePrivateStoreListBuy, layout.DecodePrivateStoreListBuy),
		OpcodePrivateStoreMsgSell:        rereads(layout.EncodePrivateStoreMsgSell, layout.DecodePrivateStoreMsgSell),
		OpcodePrivateStoreMsgBuy:         rereads(layout.EncodePrivateStoreMsgBuy, layout.DecodePrivateStoreMsgBuy),
		OpcodeRecipeShopMsg:              rereads(layout.EncodeRecipeShopMsg, layout.DecodeRecipeShopMsg),
		OpcodeRecipeShopManageList:       rereads(layout.EncodeRecipeShopManageList, layout.DecodeRecipeShopManageList),
		OpcodeRecipeShopSellList:         rereads(layout.EncodeRecipeShopSellList, layout.DecodeRecipeShopSellList),
		OpcodeRecipeShopItemInfo:         rereads(layout.EncodeRecipeShopItemInfo, layout.DecodeRecipeShopItemInfo),
		OpcodeRecipeBookItemList:         rereads(layout.EncodeRecipeBookItemList, layout.DecodeRecipeBookItemList),
		OpcodeRecipeItemMakeInfo:         rereads(layout.EncodeRecipeItemMakeInfo, layout.DecodeRecipeItemMakeInfo),
		OpcodeMultiSellList:              rereads(layout.EncodeMultiSellList, layout.DecodeMultiSellList),
		OpcodeBuyListSeed:                rereads(layout.EncodeBuyListSeed, layout.DecodeBuyListSeed),
		OpcodeSellListProcure:            rereads(layout.EncodeSellListProcure, layout.DecodeSellListProcure),
		OpcodeHennaEquipList:             rereads(layout.EncodeHennaEquipList, layout.DecodeHennaEquipList),
		OpcodeHennaUnequipList:           rereads(layout.EncodeHennaUnequipList, layout.DecodeHennaUnequipList),
		OpcodeHennaItemInfo:              rereads(layout.EncodeHennaItemInfo, layout.DecodeHennaItemInfo),
		OpcodeHennaItemUnequipInfo:       rereads(layout.EncodeHennaItemUnequipInfo, layout.DecodeHennaItemUnequipInfo),
		OpcodeHennaInfo:                  rereads(layout.EncodeHennaInfo, layout.DecodeHennaInfo),
		OpcodeGMHennaInfo:                rereads(layout.EncodeGMHennaInfo, layout.DecodeGMHennaInfo),
		OpcodeSendMacroList:              rereads(layout.EncodeSendMacroList, layout.DecodeSendMacroList),
		OpcodeTradePressOwnOk:            rereadsBare(layout.EncodeTradePressOwnOk, layout.DecodeTradePressOwnOk),
		OpcodeTradePressOtherOk:          rereadsBare(layout.EncodeTradePressOtherOk, layout.DecodeTradePressOtherOk),
	}
	// The extended packets share the first byte and differ in the sub-opcode
	// after it.
	extended := map[uint16]reread{
		OpcodeExAutoSoulShot:                 rereads(layout.EncodeExAutoSoulShot, layout.DecodeExAutoSoulShot),
		OpcodeExUseSharedGroupItem:           rereads(layout.EncodeExUseSharedGroupItem, layout.DecodeExUseSharedGroupItem),
		OpcodeExDuelAskStart:                 rereads(layout.EncodeExDuelAskStart, layout.DecodeExDuelAskStart),
		OpcodeExDuelReady:                    rereads(layout.EncodeExDuelReady, layout.DecodeExDuelReady),
		OpcodeExDuelStart:                    rereads(layout.EncodeExDuelStart, layout.DecodeExDuelStart),
		OpcodeExDuelEnd:                      rereads(layout.EncodeExDuelEnd, layout.DecodeExDuelEnd),
		OpcodeExDuelUpdateUserInfo:           rereads(layout.EncodeExDuelUpdateUserInfo, layout.DecodeExDuelUpdateUserInfo),
		OpcodeExMultiPartyCommandChannelInfo: rereads(layout.EncodeExMultiPartyCommandChannelInfo, layout.DecodeExMultiPartyCommandChannelInfo),
		OpcodeExAskJoinMPCC:                  rereads(layout.EncodeExAskJoinMPCC, layout.DecodeExAskJoinMPCC),
		OpcodeExMPCCPartyInfoUpdate:          rereads(layout.EncodeExMPCCPartyInfoUpdate, layout.DecodeExMPCCPartyInfoUpdate),
		OpcodeExMPCCShowPartyMemberInfo:      rereads(layout.EncodeExMPCCShowPartyMemberInfo, layout.DecodeExMPCCShowPartyMemberInfo),
		OpcodeExPledgePowerGradeList:         rereads(layout.EncodePledgePowerGradeList, layout.DecodePledgePowerGradeList),
		OpcodeExPledgeReceivePowerInfo:       rereads(layout.EncodePledgeReceivePowerInfo, layout.DecodePledgeReceivePowerInfo),
		OpcodeExPledgeReceiveMemberInfo:      rereads(layout.EncodePledgeReceiveMemberInfo, layout.DecodePledgeReceiveMemberInfo),
		OpcodeExPledgeReceiveWarList:         rereads(layout.EncodePledgeReceiveWarList, layout.DecodePledgeReceiveWarList),
		OpcodeExPledgeReceiveSubPledgeCreate: rereads(layout.EncodePledgeReceiveSubPledgeCreated, layout.DecodePledgeReceiveSubPledgeCreated),
		OpcodeExPledgeCrestLarge:             rereads(layout.EncodeExPledgeCrestLarge, layout.DecodeExPledgeCrestLarge),
		OpcodeExPledgeSkillList:              rereads(layout.EncodePledgeSkillList, layout.DecodePledgeSkillList),
		OpcodeExPledgeSkillListAdd:           rereads(layout.EncodePledgeSkillListAdd, layout.DecodePledgeSkillListAdd),
		OpcodeExPartyRoomMember:              rereads(layout.EncodeExPartyRoomMember, layout.DecodeExPartyRoomMember),
		OpcodeExManagePartyRoomMember:        rereads(layout.EncodeExManagePartyRoomMember, layout.DecodeExManagePartyRoomMember),
		OpcodeExAskJoinPartyRoom:             rereads(layout.EncodeExAskJoinPartyRoom, layout.DecodeExAskJoinPartyRoom),
		OpcodeExListPartyMatchingWaitingRoom: rereads(layout.EncodeExListPartyMatchingWaitingRoom, layout.DecodeExListPartyMatchingWaitingRoom),
		OpcodeExOpenMPCC:                     rereadsBare(layout.EncodeExOpenMPCC, layout.DecodeExOpenMPCC),
		OpcodeExCloseMPCC:                    rereadsBare(layout.EncodeExCloseMPCC, layout.DecodeExCloseMPCC),
		OpcodeExClosePartyRoom:               rereadsBare(layout.EncodeExClosePartyRoom, layout.DecodeExClosePartyRoom),
		OpcodeExShowVariationMakeWindow:      rereadsBare(layout.EncodeExShowVariationMakeWindow, layout.DecodeExShowVariationMakeWindow),
		OpcodeExShowVariationCancelWindow:    rereadsBare(layout.EncodeExShowVariationCancelWindow, layout.DecodeExShowVariationCancelWindow),
		OpcodeExConfirmVariationItem:         rereads(layout.EncodeExConfirmVariationItem, layout.DecodeExConfirmVariationItem),
		OpcodeExConfirmVariationRefiner:      rereads(layout.EncodeExConfirmVariationRefiner, layout.DecodeExConfirmVariationRefiner),
		OpcodeExConfirmVariationGemstone:     rereads(layout.EncodeExConfirmVariationGemstone, layout.DecodeExConfirmVariationGemstone),
		OpcodeExConfirmCancelItem:            rereads(layout.EncodeExConfirmCancelItem, layout.DecodeExConfirmCancelItem),
		OpcodeExVariationResult:              rereads(layout.EncodeExVariationResult, layout.DecodeExVariationResult),
		OpcodeExVariationCancelResult:        rereads(layout.EncodeExVariationCancelResult, layout.DecodeExVariationCancelResult),
		OpcodeExFishingStart:                 rereads(layout.EncodeExFishingStart, layout.DecodeExFishingStart),
		OpcodeExFishingEnd:                   rereads(layout.EncodeExFishingEnd, layout.DecodeExFishingEnd),
		OpcodeExFishingStartCombat:           rereads(layout.EncodeExFishingStartCombat, layout.DecodeExFishingStartCombat),
		OpcodeExFishingHpRegen:               rereads(layout.EncodeExFishingHpRegen, layout.DecodeExFishingHpRegen),
		OpcodeExOlympiadUserInfo:             rereads(layout.EncodeExOlympiadUserInfo, layout.DecodeExOlympiadUserInfo),
		OpcodeExOlympiadSpelledInfo:          rereads(layout.EncodeExOlympiadSpelledInfo, layout.DecodeExOlympiadSpelledInfo),
		OpcodeExOlympiadMode:                 rereads(layout.EncodeExOlympiadMode, layout.DecodeExOlympiadMode),
		OpcodeExOlympiadMatchEnd:             rereadsBare(layout.EncodeExOlympiadMatchEnd, layout.DecodeExOlympiadMatchEnd),
		OpcodeExShowQuestMark:                rereads(layout.EncodeExShowQuestMark, layout.DecodeExShowQuestMark),
		OpcodeExGetBossRecord:                rereads(layout.EncodeExGetBossRecord, layout.DecodeExGetBossRecord),
		OpcodeExHeroList:                     rereads(layout.EncodeExHeroList, layout.DecodeExHeroList),
		OpcodeExMailArrived:                  rereadsBare(layout.EncodeExMailArrived, layout.DecodeExMailArrived),
		OpcodeExShowQuestInfo:                rereadsBare(layout.EncodeExShowQuestInfo, layout.DecodeExShowQuestInfo),
		OpcodeExRegenMax:                     rereads(layout.EncodeExRegenMax, layout.DecodeExRegenMax),
		OpcodeExSendManorList:                rereads(layout.EncodeExSendManorList, layout.DecodeExSendManorList),
		OpcodeExSetCompassZoneCode:           rereads(layout.EncodeExSetCompassZoneCode, layout.DecodeExSetCompassZoneCode),
		OpcodeExColosseumFenceInfo:           rereads(layout.EncodeExColosseumFenceInfo, layout.DecodeExColosseumFenceInfo),
		OpcodeExShowScreenMessage:            rereads(layout.EncodeExShowScreenMessage, layout.DecodeExShowScreenMessage),
		OpcodeExEnchantSkillList:             rereads(layout.EncodeExEnchantSkillList, layout.DecodeExEnchantSkillList),
		OpcodeExEnchantSkillInfo:             rereads(layout.EncodeExEnchantSkillInfo, layout.DecodeExEnchantSkillInfo),
		OpcodeExRedSky:                       rereads(layout.EncodeExRedSky, layout.DecodeExRedSky),
		OpcodeExShowSellCropList:             rereads(layout.EncodeExShowSellCropList, layout.DecodeExShowSellCropList),
		OpcodeExShowProcureCropDetail:        rereads(layout.EncodeExShowProcureCropDetail, layout.DecodeExShowProcureCropDetail),
		OpcodeExShowSeedInfo:                 rereads(layout.EncodeExShowSeedInfo, layout.DecodeExShowSeedInfo),
		OpcodeExShowCropInfo:                 rereads(layout.EncodeExShowCropInfo, layout.DecodeExShowCropInfo),
		OpcodeExShowManorDefaultInfo:         rereads(layout.EncodeExShowManorDefaultInfo, layout.DecodeExShowManorDefaultInfo),
		OpcodeExShowSeedSetting:              rereads(layout.EncodeExShowSeedSetting, layout.DecodeExShowSeedSetting),
		OpcodeExShowCropSetting:              rereads(layout.EncodeExShowCropSetting, layout.DecodeExShowCropSetting),
		OpcodeExStorageMaxCount:              rereads(layout.EncodeExStorageMaxCount, layout.DecodeExStorageMaxCount),
		OpcodeExPlayScene:                    rereadsBare(layout.EncodeExPlayScene, layout.DecodeExPlayScene),
		OpcodeExServerPrimitive:              rereads(layout.EncodeExServerPrimitive, layout.DecodeExServerPrimitive),
	}
	// A packet laid out differently from the others under its opcode is told
	// apart by the name of its golden row.
	named := map[string]reread{
		"BoatSay":           rereads(layout.EncodeBoatSay, layout.DecodeBoatSay),
		"SSQStatus/page2/0": rereads(layout.EncodeSSQStatusFestival, layout.DecodeSSQStatusFestival),
		"SSQStatus/page2/1": rereads(layout.EncodeSSQStatusFestival, layout.DecodeSSQStatusFestival),
		"SSQStatus/page2/2": rereads(layout.EncodeSSQStatusFestival, layout.DecodeSSQStatusFestival),
		"SSQStatus/page2/3": rereads(layout.EncodeSSQStatusFestival, layout.DecodeSSQStatusFestival),
	}

	f, err := os.Open("testdata/packets.golden")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	read := map[byte]int{}
	readExtended := map[uint16]int{}
	readNamed := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		name, hexBytes, ok := strings.Cut(sc.Text(), " ")
		if !ok {
			t.Fatalf("malformed golden line %q", sc.Text())
		}
		want, err := hex.DecodeString(hexBytes)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		decodeAndEncode, ok := layouts[want[0]]
		if byName, isNamed := named[name]; isNamed {
			decodeAndEncode, ok = byName, true
			readNamed[name]++
		} else if ok {
			read[want[0]]++
		} else if want[0] == OpcodeExtended && len(want) >= 3 {
			sub := binary.LittleEndian.Uint16(want[1:])
			if decodeAndEncode, ok = extended[sub]; ok {
				readExtended[sub]++
			}
		}
		if !ok {
			continue
		}
		if got, err := decodeAndEncode(want); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: read back as %x, %v; want %x", name, got, err, want)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	for op := range layouts {
		if read[op] == 0 {
			t.Errorf("no golden packet has opcode %#02x", op)
		}
	}
	for name := range named {
		if readNamed[name] == 0 {
			t.Errorf("no golden packet is named %s", name)
		}
	}
	for sub := range extended {
		if readExtended[sub] == 0 {
			t.Errorf("no golden packet has extended sub-opcode %#04x", sub)
		}
	}
}

// goldenEquipable is the item table the golden warehouse views were written
// from.
func goldenEquipable(itemID int32) bool {
	tmpl, ok := oracleItemTable(oracleRows[0].v).Get(itemID)
	return ok && tmpl.Equipable()
}

// byValue adapts an encoder that takes its packet by pointer, as those of
// the large packets built for every viewer do.
func byValue[T any](encode func(*wire.Writer, *T)) func(*wire.Writer, T) {
	return func(w *wire.Writer, p T) { encode(w, &p) }
}
