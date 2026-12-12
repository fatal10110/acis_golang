package serverpackets

import (
	"bytes"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/multisell"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
)

// Every field of a row holds its own value, so a decoder reading two fields
// in the wrong order is caught.
var (
	itemInfo = ItemInfo{
		Category: 1, ObjectID: 268435456, ItemID: 2369, Count: 3, SubCategory: 2,
		CustomType1: 4, Equipped: true, BodyPart: 128, Enchant: 5, CustomType2: 6,
	}
	itemRow   = ItemRow{ItemInfo: itemInfo, Augmentation: -7, ManaLeft: 8}
	tradeItem = TradeItem{
		Category: 1, ObjectID: 268435457, ItemID: 57, Count: 9, SubCategory: 2,
		CustomType1: 3, BodyPart: 16384, Enchant: 10, CustomType2: 11,
	}
	warehouseItem = WarehouseItem{TradeItem: tradeItem, Augmentation: -65000}
	shopItem      = ShopItem{TradeItem: tradeItem, Price: 1500}
	storeSell     = StoreSellItem{SubCategory: 1, ObjectID: 2, ItemID: 3, Count: 4, Enchant: 5, BodyPart: 6, Price: 7}
	storeListing  = StoreSellListing{StoreSellItem: storeSell, ReferencePrice: 8}
	storeBuy      = StoreBuyItem{ItemID: 1, Enchant: 2, Count: 3, ReferencePrice: 4, BodyPart: 5, SubCategory: 6}
	manufacture   = []ManufactureRecipe{{RecipeID: 1, Cost: 500}, {RecipeID: 2, Cost: 0}}
	seedRewards   = ManorSeedRewards{Level: 10, Reward1: 1864, Reward2: 1878}
	hennaOffers   = []HennaOffer{{SymbolID: 1, DyeID: 4445, DyeAmount: 10, Price: 37000}, {SymbolID: 2, DyeID: 4446, DyeAmount: 5, Price: 2}}
	hennaDetail   = HennaDetails{
		HennaOffer: hennaOffers[0], Adena: 5000,
		INT: HennaStat{Now: 21, After: 22}, STR: HennaStat{Now: 40, After: 41}, CON: HennaStat{Now: 43, After: 40},
		MEN: HennaStat{Now: 25, After: 255}, DEX: HennaStat{Now: 30, After: 31}, WIT: HennaStat{Now: 11, After: 12},
	}
	hennaDyes = HennaSummary{
		INT: 1, STR: 2, CON: 3, MEN: 4, DEX: 5, WIT: 6, MaxSlots: 3,
		Equipped: []HennaSlot{{SymbolID: 1, ActiveSymbolID: 1}, {SymbolID: 7}},
	}
)

func init() {
	// A merchant's rows and a castle's seeds run to the packet's end.
	openEnded["BuyList"] = true
	openEnded["BuyListSeed"] = true

	roundTrips = append(roundTrips,
		trip("ItemList", ItemList{ShowWindow: true, Items: []ItemRow{itemRow, {}}}, EncodeItemList, DecodeItemList),
		trip("ItemList", ItemList{}, EncodeItemList, DecodeItemList),
		trip("InventoryUpdate", InventoryUpdate{Changes: []ItemChange{{State: uint16(wireconst.InventoryUpdateModified), ItemRow: itemRow}}}, EncodeInventoryUpdate, DecodeInventoryUpdate),
		trip("GMViewItemList", GMViewItemList{Owner: "Fighter", Limit: 80, Items: []ItemRow{itemRow}}, EncodeGMViewItemList, DecodeGMViewItemList),
		trip("PackageToList", PackageToList{Recipients: []PackageRecipient{{ObjectID: 5, Name: "Alt"}, {ObjectID: 6}}}, EncodePackageToList, DecodePackageToList),
		trip("PackageSendableList", PackageSendableList{ObjectID: 5, Adena: 100, Items: []TradeItem{tradeItem}}, EncodePackageSendableList, DecodePackageSendableList),
		trip("WarehouseDepositList", WarehouseDepositList{Type: wireconst.WarehouseClan, Adena: 100, Items: []WarehouseItem{warehouseItem, {TradeItem: tradeItem, Augmentation: 0x7fffffff}}}, EncodeWarehouseDepositList, DecodeWarehouseDepositList),
		trip("WarehouseWithdrawList", WarehouseWithdrawList{Type: wireconst.WarehouseFreight, Adena: 100, Items: []WarehouseItem{warehouseItem, {TradeItem: tradeItem, Augmentation: -0x80000000}}}, EncodeWarehouseWithdrawList, DecodeWarehouseWithdrawList),
		trip("BuyList", BuyList{Money: 100, ListID: 30001, Count: 3, Items: []ShopItem{shopItem, shopItem}}, EncodeBuyList, DecodeBuyList),
		trip("BuyList", BuyList{Money: 100, ListID: 30001, Count: 1}, EncodeBuyList, DecodeBuyList),
		trip("SellList", SellList{Money: 100, Items: []ShopItem{shopItem}}, EncodeSellList, DecodeSellList),
		trip("SendTradeRequest", SendTradeRequest{SenderID: 5}, EncodeSendTradeRequest, DecodeSendTradeRequest),
		trip("SendTradeDone", SendTradeDone{Success: true}, EncodeSendTradeDone, DecodeSendTradeDone),
		bare("TradePressOwnOk", EncodeTradePressOwnOk, DecodeTradePressOwnOk),
		bare("TradePressOtherOk", EncodeTradePressOtherOk, DecodeTradePressOtherOk),
		trip("TradeStart", TradeStart{PartnerID: 5, Items: []TradeItem{tradeItem}}, EncodeTradeStart, DecodeTradeStart),
		trip("TradeOwnAdd", TradeOwnAdd{Item: tradeItem}, EncodeTradeOwnAdd, DecodeTradeOwnAdd),
		trip("TradeOtherAdd", TradeOtherAdd{Item: tradeItem}, EncodeTradeOtherAdd, DecodeTradeOtherAdd),
		trip("TradeItemUpdate", TradeItemUpdate{Changes: []TradeChange{{Mode: 2, Item: tradeItem}, {Mode: 3, Item: tradeItem}}}, EncodeTradeItemUpdate, DecodeTradeItemUpdate),
		trip("ShopPreviewList", ShopPreviewList{Money: 100, ListID: 30001, Items: []PreviewItem{{ItemID: 1, SubCategory: 2, Slot: 3, Price: 4}}}, EncodeShopPreviewList, DecodeShopPreviewList),
		trip("ShopPreviewInfo", ShopPreviewInfo{Items: [item.PaperdollSlots]int32{0: 1, 1: 2, 2: 3, 3: 4, 16: 17}}, EncodeShopPreviewInfo, DecodeShopPreviewInfo),

		trip("PrivateStoreManageListSell", PrivateStoreManageListSell{OwnerID: 5, Packaged: true, Adena: 100, Candidates: []StoreSellItem{storeSell}, Listed: []StoreSellListing{storeListing}}, EncodePrivateStoreManageListSell, DecodePrivateStoreManageListSell),
		trip("PrivateStoreListSell", PrivateStoreListSell{OwnerID: 5, BuyerAdena: 100, Items: []StoreSellListing{storeListing}}, EncodePrivateStoreListSell, DecodePrivateStoreListSell),
		trip("PrivateStoreManageListBuy", PrivateStoreManageListBuy{OwnerID: 5, Adena: 100, Candidates: []StoreBuyItem{storeBuy}, Listed: []StoreBuyListing{{StoreBuyItem: storeBuy, Price: 9}}}, EncodePrivateStoreManageListBuy, DecodePrivateStoreManageListBuy),
		trip("PrivateStoreListBuy", PrivateStoreListBuy{OwnerID: 5, SellerAdena: 100, Offers: []StoreBuyOffer{{ObjectID: 7, StoreBuyItem: storeBuy, Price: 8, Wanted: 9}}}, EncodePrivateStoreListBuy, DecodePrivateStoreListBuy),
		trip("PrivateStoreMsgSell", PrivateStoreMsgSell{OwnerID: 5, Title: "Selling"}, EncodePrivateStoreMsgSell, DecodePrivateStoreMsgSell),
		trip("PrivateStoreMsgBuy", PrivateStoreMsgBuy{OwnerID: 5, Title: "Buying"}, EncodePrivateStoreMsgBuy, DecodePrivateStoreMsgBuy),
		trip("RecipeShopMsg", RecipeShopMsg{OwnerID: 5, Name: "Workshop"}, EncodeRecipeShopMsg, DecodeRecipeShopMsg),
		trip("RecipeShopManageList", RecipeShopManageList{OwnerID: 5, Adena: 100, Common: true, Book: []int32{11, 12}, Offered: manufacture}, EncodeRecipeShopManageList, DecodeRecipeShopManageList),
		trip("RecipeShopSellList", RecipeShopSellList{CrafterID: 5, MP: 30, MaxMP: 60, Adena: 100, Recipes: manufacture}, EncodeRecipeShopSellList, DecodeRecipeShopSellList),
		trip("RecipeShopItemInfo", RecipeShopItemInfo{CrafterID: 5, RecipeID: 11, MP: 30, MaxMP: 60}, EncodeRecipeShopItemInfo, DecodeRecipeShopItemInfo),
		trip("RecipeBookItemList", RecipeBookItemList{Common: true, MaxMP: 60, Recipes: []int32{11, 12}}, EncodeRecipeBookItemList, DecodeRecipeBookItemList),
		trip("RecipeItemMakeInfo", RecipeItemMakeInfo{RecipeID: 11, MP: 30, MaxMP: 60, Status: wireconst.RecipeMakeInfoSuccess}, EncodeRecipeItemMakeInfo, DecodeRecipeItemMakeInfo),

		trip("MultiSellList", MultiSellList{ListID: 1, Page: 2, Last: true, Entries: []MultiSellEntry{
			{
				Number: 41, Stackable: true,
				Products:    []MultiSellProduct{{ItemID: 57, BodyPart: 1, SubCategory: 4, Count: 100, Enchant: 2}},
				Ingredients: []MultiSellIngredient{{ItemID: 1864, SubCategory: 5, Count: 3, Enchant: 1}, {ItemID: 65535, SubCategory: 65535, Count: 1}},
			},
			{Number: 42},
		}}, EncodeMultiSellList, DecodeMultiSellList),

		trip("BuyListSeed", BuyListSeed{Money: 100, ManorID: 1, Seeds: []SeedOffer{{ID: 5016, Amount: 10, Price: 20}, {ID: 5017, Amount: 1, Price: 2}}}, EncodeBuyListSeed, DecodeBuyListSeed),
		trip("BuyListSeed", BuyListSeed{Money: 100, ManorID: 1}, EncodeBuyListSeed, DecodeBuyListSeed),
		trip("ExShowSellCropList", ExShowSellCropList{ManorID: 2, Crops: []SellCrop{
			{ObjectID: 5, CropID: 5073, Level: 10, Reward1: 1864, Reward2: 1878, Buying: true, Amount: 3, Price: 4, RewardType: 2, Count: 6},
			{ObjectID: 7, CropID: 5068, Level: 10, Reward1: 1864, Reward2: 1878, Count: 8},
		}}, EncodeExShowSellCropList, DecodeExShowSellCropList),
		trip("ExShowProcureCropDetail", ExShowProcureCropDetail{CropID: 5073, Castles: []CropBuyer{{CastleID: 1, Amount: 2, Price: 3, RewardType: 1}}}, EncodeExShowProcureCropDetail, DecodeExShowProcureCropDetail),
		trip("SellListProcure", SellListProcure{Money: 100, Items: []ProcureItem{{Category: 4, ObjectID: 5, ItemID: 5073, Amount: 6, SubCategory: 5}}}, EncodeSellListProcure, DecodeSellListProcure),
		trip("ExShowSeedInfo", ExShowSeedInfo{ManorID: 1, HideButtons: true, Seeds: []SeedInfo{{ID: 5016, Amount: 1, StartAmount: 2, Price: 3, Rewards: seedRewards}}}, EncodeExShowSeedInfo, DecodeExShowSeedInfo),
		trip("ExShowCropInfo", ExShowCropInfo{ManorID: 1, Crops: []CropInfo{{ID: 5073, Amount: 1, StartAmount: 2, Price: 3, RewardType: 2, Rewards: seedRewards}}}, EncodeExShowCropInfo, DecodeExShowCropInfo),
		trip("ExShowManorDefaultInfo", ExShowManorDefaultInfo{HideButtons: true, Crops: []ManorCrop{{CropID: 5073, Level: 10, SeedReferencePrice: 1, CropReferencePrice: 2, Reward1: 3, Reward2: 4}}}, EncodeExShowManorDefaultInfo, DecodeExShowManorDefaultInfo),
		trip("ExShowSeedSetting", ExShowSeedSetting{ManorID: 1, Seeds: []SeedSetting{{
			SeedID: 5016, Rewards: seedRewards, Limit: 1, ReferencePrice: 2, MinPrice: 3, MaxPrice: 4,
			Current: SeedPeriod{StartAmount: 5, Price: 6}, Next: SeedPeriod{StartAmount: 7, Price: 8},
		}}}, EncodeExShowSeedSetting, DecodeExShowSeedSetting),
		trip("ExShowCropSetting", ExShowCropSetting{ManorID: 1, Crops: []CropSetting{{
			CropID: 5073, Rewards: seedRewards, Limit: 1, MinPrice: 3, MaxPrice: 4,
			Current: CropPeriod{StartAmount: 5, Price: 6, RewardType: 1}, Next: CropPeriod{StartAmount: 7, Price: 8, RewardType: 2},
		}}}, EncodeExShowCropSetting, DecodeExShowCropSetting),

		trip("HennaEquipList", HennaEquipList{Adena: 100, MaxSlots: 3, Hennas: hennaOffers}, EncodeHennaEquipList, DecodeHennaEquipList),
		trip("HennaUnequipList", HennaUnequipList{Adena: 100, EmptySlots: 2, Hennas: hennaOffers}, EncodeHennaUnequipList, DecodeHennaUnequipList),
		trip("HennaItemInfo", HennaItemInfo{HennaDetails: hennaDetail}, EncodeHennaItemInfo, DecodeHennaItemInfo),
		trip("HennaItemUnequipInfo", HennaItemUnequipInfo{HennaDetails: hennaDetail}, EncodeHennaItemUnequipInfo, DecodeHennaItemUnequipInfo),
		trip("HennaInfo", HennaInfo{HennaSummary: hennaDyes}, EncodeHennaInfo, DecodeHennaInfo),
		trip("GMHennaInfo", GMHennaInfo{HennaSummary: hennaDyes}, EncodeGMHennaInfo, DecodeGMHennaInfo),
		trip("ExStorageMaxCount", ExStorageMaxCount{Inventory: 80, Warehouse: 100, Freight: 20, PrivateSell: 4, PrivateBuy: 5, DwarfRecipe: 50, CommonRecipe: 51}, EncodeExStorageMaxCount, DecodeExStorageMaxCount),
		trip("SendMacroList", SendMacroList{Revision: 3}, EncodeSendMacroList, DecodeSendMacroList),
		trip("SendMacroList", SendMacroList{Revision: 3, Count: 2, HasMacro: true, Macro: Macro{
			ID: 1000, Name: "Heal", Description: "d", Acronym: "H", Icon: 4,
			Commands: []MacroCommand{{Type: 1, D1: 1011, D2: 2, Text: "/useskill"}, {Type: 3}},
		}}, EncodeSendMacroList, DecodeSendMacroList),
	)
}

// set is payload with value written at offset.
func set(payload []byte, offset int, value ...byte) []byte {
	out := bytes.Clone(payload)
	copy(out[offset:], value)
	return out
}

// TestItemDecodersRefuseWhatNoEncoderWrites changes one field of an item
// packet to a value its encoder never puts there.
func TestItemDecodersRefuseWhatNoEncoderWrites(t *testing.T) {
	warehouse := encoded(EncodeWarehouseDepositList, WarehouseDepositList{Items: []WarehouseItem{warehouseItem}})
	// A warehouse row starts at byte 9 and is 40 bytes: the repeated object
	// id is at 28 of it, the augmentation halves at 32 and 36.
	buy := encoded(EncodeBuyList, BuyList{Count: 1, Items: []ShopItem{shopItem}})
	seeds := encoded(EncodeBuyListSeed, BuyListSeed{Money: 1, ManorID: 1})
	macro := encoded(EncodeSendMacroList, SendMacroList{HasMacro: true, Macro: Macro{Commands: []MacroCommand{{}}}})
	multi := encoded(EncodeMultiSellList, MultiSellList{Entries: []MultiSellEntry{{Number: 1}}})

	for name, tc := range map[string]struct {
		packet  string
		payload []byte
	}{
		"warehouse repeated object id":       {"WarehouseDepositList", set(warehouse, 9+28, 0)},
		"warehouse augmentation low half":    {"WarehouseDepositList", set(warehouse, 9+32+2, 1)},
		"warehouse augmentation high half":   {"WarehouseDepositList", set(warehouse, 9+36+2, 1, 0)},
		"buy list with more rows than count": {"BuyList", set(buy, 9, 0)},
		"seed list with a zero count":        {"BuyListSeed", append(seeds, 0, 0)},
		"macro line number":                  {"SendMacroList", set(macro, len(macro)-9, 2)},
		"multisell page size":                {"MultiSellList", set(multi, 13, multisell.PageSize+1)},
		"multisell rows that do not fit":     {"MultiSellList", set(multi, len(multi)-2, 1)},
	} {
		if _, err := decoders()[tc.packet].decode(tc.payload); err == nil {
			t.Errorf("%s: % x decoded", name, tc.payload)
		}
	}
}
