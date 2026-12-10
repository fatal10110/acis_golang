package clientpackets

import (
	"bytes"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/wire"
)

// roundTrip is one value of a client packet, to be encoded and decoded back.
type roundTrip struct {
	// name is the packet's name in gameDecoders.
	name    string
	want    any
	payload []byte
	decode  func([]byte) (any, error)
	// reencode decodes a payload and encodes what it read.
	reencode func([]byte) ([]byte, error)
}

func encoded[T any](encode func(*wire.Writer, T), v T) []byte {
	var w wire.Writer
	encode(&w, v)
	return w.Bytes()
}

func trip[T any](name string, v T, encode func(*wire.Writer, T), decode func([]byte) (T, error)) roundTrip {
	return roundTrip{
		name:    name,
		want:    v,
		payload: encoded(encode, v),
		decode:  func(p []byte) (any, error) { return decode(p) },
		reencode: func(p []byte) ([]byte, error) {
			got, err := decode(p)
			if err != nil {
				return nil, err
			}
			return encoded(encode, got), nil
		},
	}
}

func listTrip[T any](name string, v T, encode func(*wire.Writer, T), decode func([]byte, int) (T, error)) roundTrip {
	return trip(name, v, encode, func(p []byte) (T, error) { return decode(p, fuzzMaxItems) })
}

// as binds the opcode of an encoder that serves more than one packet.
func as[T any, O byte | uint16](op O, encode func(*wire.Writer, T, O)) func(*wire.Writer, T) {
	return func(w *wire.Writer, v T) { encode(w, v, op) }
}

// numbered adapts a tutorial encoder that takes the number its decoder
// spells into the event name.
func numbered(prefix string, encode func(*wire.Writer, int32)) func(*wire.Writer, TutorialEvent) {
	return func(w *wire.Writer, e TutorialEvent) {
		n, err := strconv.ParseInt(strings.TrimPrefix(e.Name, prefix), 10, 32)
		if err != nil {
			panic(err)
		}
		encode(w, int32(n))
	}
}

func memberName(op uint16) func([]byte) (RequestPledgeMemberName, error) {
	return func(p []byte) (RequestPledgeMemberName, error) { return DecodeRequestPledgeMemberName(p, op) }
}

// roundTrips holds at least one value of every packet gameDecoders lists,
// except those in refusedSeeds, and one of each shape of a layout that
// depends on a field. Values differ field by field, so a swapped pair shows.
var roundTrips = []roundTrip{
	trip("ProtocolVersion", ProtocolVersion{Revision: 746}, EncodeProtocolVersion, DecodeProtocolVersion),
	trip("MoveBackwardToLocation", MoveBackwardToLocation{TargetX: 1, TargetY: 2, TargetZ: -3, OriginX: 4, OriginY: 5, OriginZ: -6, MoveMovement: 1}, EncodeMoveBackwardToLocation, DecodeMoveBackwardToLocation),
	trip("MoveBackwardToLocation", MoveBackwardToLocation{TargetX: 1, TargetY: 2, TargetZ: -3, OriginX: 4, OriginY: 5, OriginZ: -6, MovementMissing: true}, EncodeMoveBackwardToLocation, DecodeMoveBackwardToLocation),
	trip("Appearing", Appearing{}, EncodeAppearing, DecodeAppearing),
	trip("ObserverReturn", ObserverReturn{}, EncodeObserverReturn, DecodeObserverReturn),
	trip("Action", Action{ObjectID: 1, OriginX: 2, OriginY: 3, OriginZ: -4}, EncodeAction, DecodeAction),
	trip("Action", Action{ObjectID: 1, OriginX: 2, OriginY: 3, OriginZ: -4, Shift: true}, EncodeAction, DecodeAction),
	trip("AttackRequest", AttackRequest{ObjectID: 1, OriginX: 2, OriginY: 3, OriginZ: -4, Shift: true}, EncodeAttackRequest, DecodeAttackRequest),
	trip("AuthLogin", AuthLogin{LoginName: "account", PlayKey1: 1, PlayKey2: 2, LoginKey1: 3, LoginKey2: 4}, EncodeAuthLogin, DecodeAuthLogin),
	trip("RequestCharacterCreate", RequestCharacterCreate{Name: "Newbie", Race: 1, Sex: -1, ClassID: 18, HairStyle: 4, HairColor: 3, Face: 2}, EncodeRequestCharacterCreate, DecodeRequestCharacterCreate),
	trip("RequestCharacterDelete", RequestCharacterDelete{Slot: 3}, EncodeRequestCharacterDelete, DecodeRequestCharacterDelete),
	trip("RequestGameStart", RequestGameStart{Slot: 3}, EncodeRequestGameStart, DecodeRequestGameStart),
	trip("CharacterRestore", CharacterRestore{Slot: 3}, EncodeCharacterRestore, DecodeCharacterRestore),
	trip("UnequipItem", UnequipItem{BodySlot: 0x4000}, EncodeUnequipItem, DecodeUnequipItem),
	trip("RequestDropItem", RequestDropItem{ObjectID: 1, Count: 2, X: 3, Y: 4, Z: -5}, EncodeRequestDropItem, DecodeRequestDropItem),
	trip("UseItem", UseItem{ObjectID: 1}, EncodeUseItem, DecodeUseItem),
	trip("UseItem", UseItem{ObjectID: 1, CtrlPressed: true}, EncodeUseItem, DecodeUseItem),
	trip("TradeRequest", TradeRequest{ObjectID: 1}, EncodeTradeRequest, DecodeTradeRequest),
	trip("AddTradeItem", AddTradeItem{TradeID: 1, ObjectID: 2, Count: 3}, EncodeAddTradeItem, DecodeAddTradeItem),
	trip("TradeDone", TradeDone{Response: 1}, EncodeTradeDone, DecodeTradeDone),
	trip("AnswerTradeRequest", AnswerTradeRequest{Response: 1}, EncodeAnswerTradeRequest, DecodeAnswerTradeRequest),
	trip("RequestSocialAction", RequestSocialAction{ActionID: 2}, EncodeRequestSocialAction, DecodeRequestSocialAction),
	trip("RequestChangeMoveType", RequestChangeMoveType{}, EncodeRequestChangeMoveType, DecodeRequestChangeMoveType),
	trip("RequestChangeMoveType", RequestChangeMoveType{Run: true}, EncodeRequestChangeMoveType, DecodeRequestChangeMoveType),
	trip("RequestChangeWaitType", RequestChangeWaitType{}, EncodeRequestChangeWaitType, DecodeRequestChangeWaitType),
	trip("RequestChangeWaitType", RequestChangeWaitType{Stand: true}, EncodeRequestChangeWaitType, DecodeRequestChangeWaitType),
	listTrip("RequestSellItem", RequestSellItem{ListID: 1, Items: []SellItemRequest{{ObjectID: 2, ItemID: 3, Count: 4}, {ObjectID: 5, ItemID: 6, Count: 7}}}, EncodeRequestSellItem, DecodeRequestSellItem),
	listTrip("RequestBuyItem", RequestBuyItem{ListID: 1, Items: []BuyItemRequest{{ItemID: 2, Count: 3}, {ItemID: 4, Count: 5}}}, EncodeRequestBuyItem, DecodeRequestBuyItem),
	trip("RequestPreviewItem", RequestPreviewItem{ListID: 1, Items: []int32{2, 3}}, EncodeRequestPreviewItem, DecodeRequestPreviewItem),
	trip("RequestPreviewItem", RequestPreviewItem{ListID: 1, Items: []int32{}}, EncodeRequestPreviewItem, DecodeRequestPreviewItem),
	trip("RequestLinkHtml", RequestLinkHTML{Link: "default/30001-1.htm"}, EncodeRequestLinkHTML, DecodeRequestLinkHTML),
	trip("RequestBypassToServer", RequestBypassToServer{Command: "npc_1_Shop 1"}, EncodeRequestBypassToServer, DecodeRequestBypassToServer),
	trip("SendBypassBuildCmd", SendBypassBuildCmd{Command: "admin"}, EncodeSendBypassBuildCmd, DecodeSendBypassBuildCmd),
	trip("RequestGMCommand", RequestGMCommand{TargetName: "Player", Command: 6}, EncodeRequestGMCommand, DecodeRequestGMCommand),
	trip("RequestMagicSkillUse", RequestMagicSkillUse{SkillID: 1177, CtrlPressed: true}, EncodeRequestMagicSkillUse, DecodeRequestMagicSkillUse),
	trip("RequestMagicSkillUse", RequestMagicSkillUse{SkillID: 1177, ShiftPressed: true}, EncodeRequestMagicSkillUse, DecodeRequestMagicSkillUse),
	trip("RequestExMagicSkillUseGround", RequestExMagicSkillUseGround{X: 1, Y: 2, Z: -3, SkillID: 4, CtrlPressed: true}, EncodeRequestExMagicSkillUseGround, DecodeRequestExMagicSkillUseGround),
	trip("RequestExMagicSkillUseGround", RequestExMagicSkillUseGround{X: 1, Y: 2, Z: -3, SkillID: 4, ShiftPressed: true}, EncodeRequestExMagicSkillUseGround, DecodeRequestExMagicSkillUseGround),
	trip("RequestActionUse", RequestActionUse{ActionID: 1, CtrlPressed: true}, EncodeRequestActionUse, DecodeRequestActionUse),
	trip("RequestActionUse", RequestActionUse{ActionID: 1, ShiftPressed: true}, EncodeRequestActionUse, DecodeRequestActionUse),
	listTrip("SendWarehouseDepositList", SendWarehouseDepositList{Items: []ItemRequest{{ObjectID: 1, Count: 2}, {ObjectID: 3, Count: 4}}}, EncodeSendWarehouseDepositList, DecodeSendWarehouseDepositList),
	listTrip("SendWarehouseWithdrawList", SendWarehouseWithdrawList{Items: []ItemRequest{{ObjectID: 1, Count: 2}}}, EncodeSendWarehouseWithdrawList, DecodeSendWarehouseWithdrawList),
	trip("RequestPackageSendableItemList", RequestPackageSendableItemList{ObjectID: 1}, EncodeRequestPackageSendableItemList, DecodeRequestPackageSendableItemList),
	listTrip("RequestPackageSend", RequestPackageSend{ObjectID: 1, Items: []ItemRequest{{ObjectID: 2, Count: 3}}}, EncodeRequestPackageSend, DecodeRequestPackageSend),
	listTrip("RequestPackageSend", RequestPackageSend{ObjectID: 1, Items: []ItemRequest{}}, EncodeRequestPackageSend, DecodeRequestPackageSend),
	trip("RequestShortCutReg", RequestShortCutReg{Type: 1, Slot: 2, Page: 3, ID: 4, CharacterType: 5}, EncodeRequestShortCutReg, DecodeRequestShortCutReg),
	trip("RequestShortCutDel", RequestShortCutDel{Slot: 2, Page: 3}, EncodeRequestShortCutDel, DecodeRequestShortCutDel),
	trip("RequestMakeMacro", RequestMakeMacro{ID: 1, Name: "Heal", Description: "self heal", Acronym: "H", Icon: 2, Commands: []MacroCommand{{Type: 3, D1: 1011, D2: 4, Text: "/heal"}, {Type: 5, D1: 6, D2: 7, Text: ""}}}, EncodeRequestMakeMacro, DecodeRequestMakeMacro),
	trip("RequestMakeMacro", RequestMakeMacro{ID: 1, Name: "Empty"}, EncodeRequestMakeMacro, DecodeRequestMakeMacro),
	trip("RequestDeleteMacro", RequestDeleteMacro{ID: 1000}, EncodeRequestDeleteMacro, DecodeRequestDeleteMacro),
	trip("RequestEvaluate", RequestEvaluate{TargetID: 1}, EncodeRequestEvaluate, DecodeRequestEvaluate),
	trip("CannotMoveAnymore", CannotMoveAnymore{X: 1, Y: 2, Z: -3, Heading: 4}, EncodeCannotMoveAnymore, DecodeCannotMoveAnymore),
	trip("RequestTargetCancel", RequestTargetCancel{Unselect: 1}, EncodeRequestTargetCancel, DecodeRequestTargetCancel),
	trip("ValidatePosition", ValidatePosition{X: 1, Y: 2, Z: -3, Heading: 4, BoatID: 5}, EncodeValidatePosition, DecodeValidatePosition),
	trip("StartRotating", StartRotating{Degree: 1, Side: 2}, EncodeStartRotating, DecodeStartRotating),
	trip("FinishRotating", FinishRotating{Degree: 1, Side: 2}, EncodeFinishRotating, DecodeFinishRotating),
	trip("RequestEnchantItem", RequestEnchantItem{ObjectID: 1}, EncodeRequestEnchantItem, DecodeRequestEnchantItem),
	trip("RequestDestroyItem", RequestDestroyItem{ObjectID: 1, Count: 2}, EncodeRequestDestroyItem, DecodeRequestDestroyItem),
	trip("RequestCrystallizeItem", RequestCrystallizeItem{ObjectID: 1, Count: 2}, EncodeRequestCrystallizeItem, DecodeRequestCrystallizeItem),
	trip("RequestPledgeCrest", RequestPledgeCrest{CrestID: 1}, EncodeRequestPledgeCrest, DecodeRequestPledgeCrest),
	trip("RequestAllyCrest", RequestAllyCrest{CrestID: 1}, EncodeRequestAllyCrest, DecodeRequestAllyCrest),
	trip("RequestExPledgeCrestLarge", RequestExPledgeCrestLarge{CrestID: 1}, EncodeRequestExPledgeCrestLarge, DecodeRequestExPledgeCrestLarge),
	trip("RequestSetPledgeCrest", CrestUpload{Length: 4, Data: []byte{1, 2, 3, 4}}, EncodeRequestSetPledgeCrest, DecodeRequestSetPledgeCrest),
	trip("RequestSetPledgeCrest", CrestUpload{Length: PledgeCrestMaxLength + 1}, EncodeRequestSetPledgeCrest, DecodeRequestSetPledgeCrest),
	trip("RequestSetAllyCrest", CrestUpload{Length: 4, Data: []byte{1, 2, 3, 4}}, EncodeRequestSetAllyCrest, DecodeRequestSetAllyCrest),
	trip("RequestExSetPledgeCrestLarge", CrestUpload{Length: 4, Data: []byte{1, 2, 3, 4}}, EncodeRequestExSetPledgeCrestLarge, DecodeRequestExSetPledgeCrestLarge),
	trip("RequestGiveNickName", RequestGiveNickName{Name: "Member", Title: "Knight"}, EncodeRequestGiveNickName, DecodeRequestGiveNickName),
	trip("RequestAcquireSkillInfo", RequestAcquireSkillInfo{SkillID: 1, Level: 2, SkillType: 3}, EncodeRequestAcquireSkillInfo, DecodeRequestAcquireSkillInfo),
	trip("RequestAcquireSkill", RequestAcquireSkill{SkillID: 1, Level: 2, SkillType: 3}, EncodeRequestAcquireSkill, DecodeRequestAcquireSkill),
	trip("RequestRestartPoint", RequestRestartPoint{RequestType: 2}, EncodeRequestRestartPoint, DecodeRequestRestartPoint),
	trip("RequestRecipeBookOpen", RequestRecipeBookOpen{}, EncodeRequestRecipeBookOpen, DecodeRequestRecipeBookOpen),
	trip("RequestRecipeBookOpen", RequestRecipeBookOpen{Dwarven: true}, EncodeRequestRecipeBookOpen, DecodeRequestRecipeBookOpen),
	trip("RequestRecipeBookDestroy", RequestRecipeBookDestroy{RecipeID: 686}, EncodeRequestRecipeBookDestroy, DecodeRequestRecipeBookDestroy),
	trip("RequestRecipeItemMakeInfo", RequestRecipeItemMakeInfo{RecipeID: 686}, EncodeRequestRecipeItemMakeInfo, DecodeRequestRecipeItemMakeInfo),
	trip("RequestRecipeItemMakeSelf", RequestRecipeItemMakeSelf{RecipeID: 686}, EncodeRequestRecipeItemMakeSelf, DecodeRequestRecipeItemMakeSelf),
	trip("RequestHennaItemList", RequestHennaItemList{}, EncodeRequestHennaItemList, DecodeRequestHennaItemList),
	trip("RequestHennaItemInfo", RequestHennaSymbol{SymbolID: 1}, EncodeRequestHennaItemInfo, DecodeRequestHennaItemInfo),
	trip("RequestHennaEquip", RequestHennaSymbol{SymbolID: 1}, EncodeRequestHennaEquip, DecodeRequestHennaEquip),
	trip("RequestHennaUnequipList", RequestHennaUnequipList{}, EncodeRequestHennaUnequipList, DecodeRequestHennaUnequipList),
	trip("RequestHennaUnequipInfo", RequestHennaSymbol{SymbolID: 1}, EncodeRequestHennaUnequipInfo, DecodeRequestHennaUnequipInfo),
	trip("RequestHennaUnequip", RequestHennaSymbol{SymbolID: 1}, EncodeRequestHennaUnequip, DecodeRequestHennaUnequip),
	listTrip("SetPrivateStoreListSell", SetPrivateStoreListSell{Packaged: true, Items: []StoreSellRow{{ObjectID: 1, Count: 2, Price: 3}}}, EncodeSetPrivateStoreListSell, DecodeSetPrivateStoreListSell),
	listTrip("SetPrivateStoreListSell", SetPrivateStoreListSell{}, EncodeSetPrivateStoreListSell, DecodeSetPrivateStoreListSell),
	listTrip("SetPrivateStoreListBuy", SetPrivateStoreListBuy{Items: []StoreBuyRow{{ItemID: 1, Enchant: 2, Count: 3, Price: 4}, {ItemID: 5, Enchant: 6, Count: 7, Price: 8}}}, EncodeSetPrivateStoreListBuy, DecodeSetPrivateStoreListBuy),
	listTrip("SetPrivateStoreListBuy", SetPrivateStoreListBuy{}, EncodeSetPrivateStoreListBuy, DecodeSetPrivateStoreListBuy),
	listTrip("RequestPrivateStoreBuy", RequestPrivateStoreBuy{StoreID: 1, Items: []StorePurchaseRow{{ObjectID: 2, Count: 3, Price: 4}}}, EncodeRequestPrivateStoreBuy, DecodeRequestPrivateStoreBuy),
	listTrip("RequestPrivateStoreBuy", RequestPrivateStoreBuy{StoreID: 1}, EncodeRequestPrivateStoreBuy, DecodeRequestPrivateStoreBuy),
	listTrip("RequestPrivateStoreSell", RequestPrivateStoreSell{StoreID: 1, Items: []StoreSaleRow{{ObjectID: 2, ItemID: 3, Enchant: 4, Count: 5, Price: 6}}}, EncodeRequestPrivateStoreSell, DecodeRequestPrivateStoreSell),
	listTrip("RequestPrivateStoreSell", RequestPrivateStoreSell{StoreID: 1}, EncodeRequestPrivateStoreSell, DecodeRequestPrivateStoreSell),
	trip("SetPrivateStoreMsgSell", StoreMessage{Text: "cheap potions"}, as(OpcodeSetPrivateStoreMsgSell, EncodeStoreMessage), DecodeStoreMessage),
	listTrip("RequestRecipeShopListSet", RequestRecipeShopListSet{Items: []RecipeShopRow{{RecipeID: 1, Cost: 2}}}, EncodeRequestRecipeShopListSet, DecodeRequestRecipeShopListSet),
	listTrip("RequestRecipeShopListSet", RequestRecipeShopListSet{Items: []RecipeShopRow{}}, EncodeRequestRecipeShopListSet, DecodeRequestRecipeShopListSet),
	trip("RequestRecipeShopMakeInfo", RequestRecipeShopMakeInfo{CrafterID: 1, RecipeID: 2}, EncodeRequestRecipeShopMakeInfo, DecodeRequestRecipeShopMakeInfo),
	trip("RequestRecipeShopMakeItem", RequestRecipeShopMakeItem{CrafterID: 1, RecipeID: 2}, EncodeRequestRecipeShopMakeItem, DecodeRequestRecipeShopMakeItem),
	trip("MultiSellChoose", MultiSellChoose{ListID: 1, EntryID: 2, Amount: 3}, EncodeMultiSellChoose, DecodeMultiSellChoose),
	trip("RequestSiegeAttackerList", RequestSiegeList{ID: 1}, as(OpcodeRequestSiegeAttackerList, EncodeRequestSiegeList), DecodeRequestSiegeList),
	trip("RequestSiegeDefenderList", RequestSiegeList{ID: 1}, as(OpcodeRequestSiegeDefenderList, EncodeRequestSiegeList), DecodeRequestSiegeList),
	trip("RequestJoinSiege", RequestJoinSiege{ID: 1, IsAttacker: 2, IsJoining: 3}, EncodeRequestJoinSiege, DecodeRequestJoinSiege),
	trip("RequestConfirmSiegeWaitingList", RequestConfirmSiegeWaitingList{CastleID: 1, ClanID: 2, Approved: 3}, EncodeRequestConfirmSiegeWaitingList, DecodeRequestConfirmSiegeWaitingList),
	trip("RequestChangePetName", RequestChangePetName{Name: "Kookaburra"}, EncodeRequestChangePetName, DecodeRequestChangePetName),
	trip("RequestFriendInvite", RequestFriendInvite{Name: "Kookaburra"}, EncodeRequestFriendInvite, DecodeRequestFriendInvite),
	trip("RequestAnswerFriendInvite", RequestAnswerFriendInvite{Response: 1}, EncodeRequestAnswerFriendInvite, DecodeRequestAnswerFriendInvite),
	trip("RequestFriendDel", RequestFriendDel{Name: "Kookaburra"}, EncodeRequestFriendDel, DecodeRequestFriendDel),
	trip("RequestBlock", RequestBlock{Type: BlockAdd, Name: "Kookaburra"}, EncodeRequestBlock, DecodeRequestBlock),
	trip("RequestBlock", RequestBlock{Type: BlockRemove, Name: "Kookaburra"}, EncodeRequestBlock, DecodeRequestBlock),
	trip("RequestBlock", RequestBlock{Type: BlockList}, EncodeRequestBlock, DecodeRequestBlock),
	trip("RequestSendL2FriendSay", RequestSendL2FriendSay{Message: "hello", Recipient: "Kookaburra"}, EncodeRequestSendL2FriendSay, DecodeRequestSendL2FriendSay),
	trip("Say2", Say2{Text: "hello", Type: say2Tell, Target: "Kookaburra"}, EncodeSay2, DecodeSay2),
	trip("Say2", Say2{Text: "hello", Type: 1}, EncodeSay2, DecodeSay2),
	trip("RequestShowBoard", struct{}{}, EncodeRequestShowBoard, DecodeRequestShowBoard),
	trip("RequestBBSwrite", RequestBBSWrite{URL: "Mail", Args: [5]string{"a", "b", "c", "d", "e"}}, EncodeRequestBBSWrite, DecodeRequestBBSWrite),
	trip("RequestPetUseItem", RequestPetUseItem{ObjectID: 1}, EncodeRequestPetUseItem, DecodeRequestPetUseItem),
	trip("RequestGiveItemToPet", RequestGiveItemToPet{ObjectID: 1, Count: 2}, EncodeRequestGiveItemToPet, DecodeRequestGiveItemToPet),
	trip("RequestGetItemFromPet", RequestGetItemFromPet{ObjectID: 1, Count: 2, Unknown: 3}, EncodeRequestGetItemFromPet, DecodeRequestGetItemFromPet),
	trip("RequestPetGetItem", RequestPetGetItem{ObjectID: 1}, EncodeRequestPetGetItem, DecodeRequestPetGetItem),
	trip("SendTimeCheck", SendTimeCheck{RequestID: 1, ResponseID: 2}, EncodeSendTimeCheck, DecodeSendTimeCheck),
	trip("DlgAnswer", DlgAnswer{MessageID: 1, Answer: 2, RequesterID: 3}, EncodeDlgAnswer, DecodeDlgAnswer),
	trip("RequestAutoSoulShot", RequestAutoSoulShot{ItemID: 1, Type: 2}, EncodeRequestAutoSoulShot, DecodeRequestAutoSoulShot),
	trip("RequestExEnchantSkillInfo", RequestExEnchantSkillInfo{SkillID: 1, SkillLevel: 2}, EncodeRequestExEnchantSkillInfo, DecodeRequestExEnchantSkillInfo),
	trip("RequestExEnchantSkill", RequestExEnchantSkill{SkillID: 1, SkillLevel: 2}, EncodeRequestExEnchantSkill, DecodeRequestExEnchantSkill),
	trip("RequestConfirmTargetItem", RequestConfirmTargetItem{ObjectID: 1}, EncodeRequestConfirmTargetItem, DecodeRequestConfirmTargetItem),
	trip("RequestConfirmRefinerItem", RequestConfirmRefinerItem{TargetObjectID: 1, RefinerObjectID: 2}, EncodeRequestConfirmRefinerItem, DecodeRequestConfirmRefinerItem),
	trip("RequestConfirmGemStone", RequestConfirmGemStone{TargetObjectID: 1, RefinerObjectID: 2, GemstoneObjectID: 3, GemstoneCount: 4}, EncodeRequestConfirmGemStone, DecodeRequestConfirmGemStone),
	trip("RequestRefine", RequestRefine{TargetObjectID: 1, RefinerObjectID: 2, GemstoneObjectID: 3, GemstoneCount: 4}, EncodeRequestRefine, DecodeRequestRefine),
	trip("RequestConfirmCancelItem", RequestConfirmCancelItem{ObjectID: 1}, EncodeRequestConfirmCancelItem, DecodeRequestConfirmCancelItem),
	trip("RequestRefineCancel", RequestRefineCancel{ObjectID: 1}, EncodeRequestRefineCancel, DecodeRequestRefineCancel),
	listTrip("RequestSetSeed", RequestSetSeed{ManorID: 1, Items: []ManorSeedSetting{{SeedID: 2, Sales: 3, Price: 4}, {SeedID: 5, Sales: 6, Price: 7}}}, EncodeRequestSetSeed, DecodeRequestSetSeed),
	listTrip("RequestSetCrop", RequestSetCrop{ManorID: 1, Items: []ManorCropSetting{{CropID: 2, Sales: 3, Price: 4, Reward: 1}, {CropID: 5, Sales: 6, Price: 7, Reward: 2}}}, EncodeRequestSetCrop, DecodeRequestSetCrop),
	listTrip("RequestBuySeed", RequestBuySeed{ManorID: 1, Items: []SeedOrder{{SeedID: 2, Count: 3}}}, EncodeRequestBuySeed, DecodeRequestBuySeed),
	listTrip("RequestBuySeed", RequestBuySeed{ManorID: 1}, EncodeRequestBuySeed, DecodeRequestBuySeed),
	listTrip("RequestProcureCropList", RequestProcureCropList{Items: []CropSale{{ObjectID: 1, CropID: 2, ManorID: 3, Count: 4}}}, EncodeRequestProcureCropList, DecodeRequestProcureCropList),
	listTrip("RequestProcureCropList", RequestProcureCropList{}, EncodeRequestProcureCropList, DecodeRequestProcureCropList),
	trip("RequestWriteHeroWords", RequestWriteHeroWords{Message: "Glory"}, EncodeRequestWriteHeroWords, DecodeRequestWriteHeroWords),
	trip("RequestDuelStart", RequestDuelStart{Target: "Rival"}, EncodeRequestDuelStart, DecodeRequestDuelStart),
	trip("RequestDuelStart", RequestDuelStart{Target: "Rival", Party: true}, EncodeRequestDuelStart, DecodeRequestDuelStart),
	trip("RequestDuelAnswerStart", RequestDuelAnswerStart{Party: true}, EncodeRequestDuelAnswerStart, DecodeRequestDuelAnswerStart),
	trip("RequestDuelAnswerStart", RequestDuelAnswerStart{Accepted: true}, EncodeRequestDuelAnswerStart, DecodeRequestDuelAnswerStart),
	trip("AllyDismiss", AllyDismiss{Name: "Allies"}, EncodeAllyDismiss, DecodeAllyDismiss),
	trip("AnswerJoinPartyRoom", Response{Response: 1}, EncodeAnswerJoinPartyRoom, DecodeAnswerJoinPartyRoom),
	trip("CannotMoveAnymoreInVehicle", CannotMoveAnymoreInVehicle{BoatID: 1, X: 2, Y: 3, Z: -4, Heading: 5}, EncodeCannotMoveAnymoreInVehicle, DecodeCannotMoveAnymoreInVehicle),
	trip("PetitionVote", PetitionVote{Rate: 5, Feedback: "Well helped"}, EncodePetitionVote, DecodePetitionVote),
	trip("RequestAnswerJoinAlly", RequestAnswerJoinAlly{Answer: 1}, EncodeRequestAnswerJoinAlly, DecodeRequestAnswerJoinAlly),
	trip("RequestAnswerJoinParty", Response{Response: 1}, EncodeRequestAnswerJoinParty, DecodeRequestAnswerJoinParty),
	trip("RequestAnswerJoinPledge", RequestAnswerJoinPledge{Answer: 1}, EncodeRequestAnswerJoinPledge, DecodeRequestAnswerJoinPledge),
	trip("RequestAskJoinPartyRoom", TargetName{Name: "Friend"}, EncodeRequestAskJoinPartyRoom, DecodeRequestAskJoinPartyRoom),
	trip("RequestChangePartyLeader", TargetName{Name: "Friend"}, EncodeRequestChangePartyLeader, DecodeRequestChangePartyLeader),
	trip("RequestDismissPartyRoom", PartyRoomRef{RoomID: 1}, EncodeRequestDismissPartyRoom, DecodeRequestDismissPartyRoom),
	trip("RequestExAcceptJoinMPCC", Response{Response: 1}, EncodeRequestExAcceptJoinMPCC, DecodeRequestExAcceptJoinMPCC),
	trip("RequestExAskJoinMPCC", TargetName{Name: "Friend"}, EncodeRequestExAskJoinMPCC, DecodeRequestExAskJoinMPCC),
	trip("RequestExMPCCShowPartyMembersInfo", RequestExMPCCShowPartyMembersInfo{PartyLeaderID: 1}, EncodeRequestExMPCCShowPartyMembersInfo, DecodeRequestExMPCCShowPartyMembersInfo),
	trip("RequestExOustFromMPCC", TargetName{Name: "Friend"}, EncodeRequestExOustFromMPCC, DecodeRequestExOustFromMPCC),
	trip("RequestGetBossRecord", RequestGetBossRecord{BossID: 1}, EncodeRequestGetBossRecord, DecodeRequestGetBossRecord),
	trip("RequestGetOffVehicle", RequestGetOffVehicle{BoatID: 1, X: 2, Y: 3, Z: -4}, EncodeRequestGetOffVehicle, DecodeRequestGetOffVehicle),
	trip("RequestGetOnVehicle", RequestGetOnVehicle{BoatID: 1, X: 2, Y: 3, Z: -4}, EncodeRequestGetOnVehicle, DecodeRequestGetOnVehicle),
	trip("RequestJoinAlly", RequestJoinAlly{TargetID: 1}, EncodeRequestJoinAlly, DecodeRequestJoinAlly),
	trip("RequestJoinParty", RequestJoinParty{Target: "Friend", LootRule: 2}, EncodeRequestJoinParty, DecodeRequestJoinParty),
	trip("RequestJoinPartyRoom", RequestJoinPartyRoom{RoomID: 1, Location: -1, LevelMode: 2}, EncodeRequestJoinPartyRoom, DecodeRequestJoinPartyRoom),
	trip("RequestJoinPledge", RequestJoinPledge{TargetID: 1, PledgeType: 2}, EncodeRequestJoinPledge, DecodeRequestJoinPledge),
	trip("RequestListPartyMatchingWaitingRoom", RequestListPartyMatchingWaitingRoom{Page: 1, MinLevel: 2, MaxLevel: 3, Mode: 4}, EncodeRequestListPartyMatchingWaitingRoom, DecodeRequestListPartyMatchingWaitingRoom),
	trip("RequestListPartyWaiting", RequestListPartyWaiting{Auto: 1, Location: -1, LevelMode: 2}, EncodeRequestListPartyWaiting, DecodeRequestListPartyWaiting),
	trip("RequestManagePartyRoom", RequestManagePartyRoom{RoomID: 1, MaxMembers: 2, MinLevel: 3, MaxLevel: 4, Loot: 5, Title: "Hunting"}, EncodeRequestManagePartyRoom, DecodeRequestManagePartyRoom),
	trip("RequestMoveToLocationInVehicle", RequestMoveToLocationInVehicle{BoatID: 1, TargetX: 2, TargetY: 3, TargetZ: -4, OriginX: 5, OriginY: 6, OriginZ: -7}, EncodeRequestMoveToLocationInVehicle, DecodeRequestMoveToLocationInVehicle),
	trip("RequestOustFromPartyRoom", ObjectTarget{ObjectID: 1}, EncodeRequestOustFromPartyRoom, DecodeRequestOustFromPartyRoom),
	trip("RequestOustPartyMember", TargetName{Name: "Friend"}, EncodeRequestOustPartyMember, DecodeRequestOustPartyMember),
	trip("RequestOustPledgeMember", RequestOustPledgeMember{Name: "Friend"}, EncodeRequestOustPledgeMember, DecodeRequestOustPledgeMember),
	trip("RequestPCCafeCouponUse", struct{}{}, EncodeRequestPCCafeCouponUse, DecodeRequestPCCafeCouponUse),
	trip("RequestPetition", RequestPetition{Content: "I am stuck", Type: 2}, EncodeRequestPetition, DecodeRequestPetition),
	trip("RequestPledgeInfo", RequestPledgeInfo{ClanID: 1}, EncodeRequestPledgeInfo, DecodeRequestPledgeInfo),
	trip("RequestPledgeMemberPower", RequestPledgeMemberName{Name: "Friend"}, as(OpcodeRequestPledgeMemberPower, EncodeRequestPledgeMemberName), memberName(OpcodeRequestPledgeMemberPower)),
	trip("RequestPledgeMemberDetail", RequestPledgeMemberName{Name: "Friend"}, as(OpcodeRequestPledgeMemberDetail, EncodeRequestPledgeMemberName), memberName(OpcodeRequestPledgeMemberDetail)),
	trip("RequestPledgePower", RequestPledgePower{Rank: 1, Action: pledgePowerSetPrivilegesAction, Privs: 0xff}, EncodeRequestPledgePower, DecodeRequestPledgePower),
	trip("RequestPledgePower", RequestPledgePower{Rank: 1, Action: 1}, EncodeRequestPledgePower, DecodeRequestPledgePower),
	trip("RequestPledgeReorganizeMember", RequestPledgeReorganizeMember{Selected: 1, MemberName: "Friend", NewPledgeType: 100, SelectedMemberName: "Mate"}, EncodeRequestPledgeReorganizeMember, DecodeRequestPledgeReorganizeMember),
	trip("RequestPledgeSetAcademyMaster", RequestPledgeSetAcademyMaster{Set: 1, CurrentName: "Master", TargetName: "Pupil"}, EncodeRequestPledgeSetAcademyMaster, DecodeRequestPledgeSetAcademyMaster),
	trip("RequestPledgeSetMemberPowerGrade", RequestPledgeSetMemberPowerGrade{Name: "Friend", PowerGrade: 3}, EncodeRequestPledgeSetMemberPowerGrade, DecodeRequestPledgeSetMemberPowerGrade),
	trip("RequestPledgeWarList", RequestPledgeWarList{Page: 1, Tab: 2}, EncodeRequestPledgeWarList, DecodeRequestPledgeWarList),
	trip("RequestPledgeWarName", RequestPledgeWarName{PledgeName: "Rivals"}, as(OpcodeRequestStartPledgeWar, EncodeRequestPledgeWarName), DecodeRequestPledgeWarName),
	trip("RequestPledgeWarReply", RequestPledgeWarReply{Answer: 1}, as(OpcodeRequestReplyStartPledgeWar, EncodeRequestPledgeWarReply), DecodeRequestPledgeWarReply),
	trip("RequestQuestAbort", RequestQuestAbort{QuestID: 255}, EncodeRequestQuestAbort, DecodeRequestQuestAbort),
	trip("RequestSSQStatus", RequestSSQStatus{Page: 1}, EncodeRequestSSQStatus, DecodeRequestSSQStatus),
	trip("RequestTutorialClientEvent", TutorialEvent{Name: "CE-8"}, numbered("CE", EncodeRequestTutorialClientEvent), DecodeRequestTutorialClientEvent),
	trip("RequestTutorialLinkHTML", TutorialEvent{Name: "tutorial_01.htm"}, EncodeRequestTutorialLinkHTML, DecodeRequestTutorialLinkHTML),
	trip("RequestTutorialPassCmdToServer", TutorialEvent{Name: "close"}, EncodeRequestTutorialPassCmdToServer, DecodeRequestTutorialPassCmdToServer),
	trip("RequestTutorialQuestionMark", TutorialEvent{Name: "QM7"}, numbered("QM", EncodeRequestTutorialQuestionMark), DecodeRequestTutorialQuestionMark),
	trip("RequestUserCommand", RequestUserCommand{CommandID: 1}, EncodeRequestUserCommand, DecodeRequestUserCommand),
	trip("RequestWithdrawPartyRoom", PartyRoomRef{RoomID: 1}, EncodeRequestWithdrawPartyRoom, DecodeRequestWithdrawPartyRoom),
	trip("SnoopQuit", struct{}{}, EncodeSnoopQuit, DecodeSnoopQuit),
}

func TestClientPacketRoundTrip(t *testing.T) {
	for _, rt := range roundTrips {
		got, err := rt.decode(rt.payload)
		if err != nil || !reflect.DeepEqual(got, rt.want) {
			t.Errorf("%s: decode(% x) = %#v, %v; want %#v", rt.name, rt.payload, got, err, rt.want)
		}
	}
}

// canonicalSeeds replaces, in TestEncodersWriteTheClientLayout, the fuzz
// seeds that carry something their decoder does not keep: a name it
// lower-cases, or a field it drops, which an encoder writes as zero.
var canonicalSeeds = map[string][]byte{
	"AuthLogin":              seedPacket(OpcodeAuthLogin, "testaccount", int32(0x2a2b2c2d), int32(0x1a1b1c1d), int32(0x0a0b0c0d), int32(0x3a3b3c3d)),
	"RequestCharacterCreate": seedPacket(OpcodeRequestCharacterCreate, "Newbie", int32(0), int32(0), int32(0), int32(0), int32(0), int32(0), int32(0), int32(0), int32(0), int32(1), int32(2), int32(0)),
	"RequestPCCafeCouponUse": seedExtended(OpcodeRequestPCCafeCouponUse, ""),
	"SnoopQuit":              seedPacket(OpcodeSnoopQuit, int32(0)),
}

// TestEncodersWriteTheClientLayout checks every encoder against bytes no
// encoder produced: the hand-built seed of its packet, decoded and written
// again, must come back byte for byte.
func TestEncodersWriteTheClientLayout(t *testing.T) {
	byName := map[string]roundTrip{}
	for _, rt := range roundTrips {
		byName[rt.name] = rt
	}
	seeds := map[string]bool{}
	for _, d := range gameDecoders {
		seeds[d.name] = true
		if _, refused := refusedSeeds[d.name]; refused {
			continue
		}
		rt, ok := byName[d.name]
		if !ok {
			t.Errorf("%s has no entry in roundTrips: add its encoder and a value", d.name)
			continue
		}
		seed := d.seed
		if canonical, ok := canonicalSeeds[d.name]; ok {
			seed = canonical
		}
		got, err := rt.reencode(seed)
		if err != nil || !bytes.Equal(got, seed) {
			t.Errorf("%s: encoded % x, %v; want % x", d.name, got, err, seed)
		}
	}
	for name := range byName {
		if !seeds[name] {
			t.Errorf("roundTrips entry %s is not in gameDecoders", name)
		}
	}
}

// DecodeRequestBuyProcure refuses every frame (see refusedSeeds), so its
// encoder has no round trip: only the layout it writes can be checked.
func TestEncodeRequestBuyProcure(t *testing.T) {
	got := encoded(EncodeRequestBuyProcure, RequestBuyProcure{ManorID: 1, Items: []ProcureOrder{{ItemID: 5073, Count: 20}}})
	want := seedPacket(OpcodeRequestBuyProcure, int32(1), int32(1), int32(0), int32(5073), int32(20))
	if !bytes.Equal(got, want) {
		t.Fatalf("encoded % x, want % x", got, want)
	}
	if _, err := DecodeRequestBuyProcure(got, fuzzMaxItems); err == nil {
		t.Fatal("decoded, want the row length check to refuse it")
	}
}

// The opcodes an encoder takes as an argument are the only ones the seeds do
// not cover: one seed each stands for the group.
func TestEncodersWriteTheGivenOpcode(t *testing.T) {
	for _, op := range []byte{OpcodeSetPrivateStoreMsgSell, OpcodeSetPrivateStoreMsgBuy, OpcodeRequestRecipeShopMessageSet} {
		if got, want := encoded(as(op, EncodeStoreMessage), StoreMessage{Text: "a"}), seedPacket(op, "a"); !bytes.Equal(got, want) {
			t.Errorf("StoreMessage = % x, want % x", got, want)
		}
	}
	for _, op := range []byte{OpcodeRequestStartPledgeWar, OpcodeRequestStopPledgeWar, OpcodeRequestSurrenderPledgeWar, OpcodeRequestSurrenderPersonally} {
		if got, want := encoded(as(op, EncodeRequestPledgeWarName), RequestPledgeWarName{PledgeName: "a"}), seedPacket(op, "a"); !bytes.Equal(got, want) {
			t.Errorf("RequestPledgeWarName = % x, want % x", got, want)
		}
	}
	for _, op := range []byte{OpcodeRequestReplyStartPledgeWar, OpcodeRequestReplyStopPledgeWar, OpcodeRequestReplySurrenderPledgeWar} {
		if got, want := encoded(as(op, EncodeRequestPledgeWarReply), RequestPledgeWarReply{Answer: 1}), seedPacket(op, int32(1)); !bytes.Equal(got, want) {
			t.Errorf("RequestPledgeWarReply = % x, want % x", got, want)
		}
	}
}

// EnterWorld and Logout are their opcode alone and have no decoder.
func TestEncodeOpcodeOnlyPackets(t *testing.T) {
	var enter, logout wire.Writer
	EncodeEnterWorld(&enter)
	EncodeLogout(&logout)
	if !bytes.Equal(enter.Bytes(), []byte{OpcodeEnterWorld}) || !bytes.Equal(logout.Bytes(), []byte{OpcodeLogout}) {
		t.Fatalf("EnterWorld = % x, Logout = % x", enter.Bytes(), logout.Bytes())
	}
}
