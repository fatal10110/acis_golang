package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The wire sizes of one row of each private store and workshop list.
const (
	storeSellItemSize     = 30
	storeSellListingSize  = storeSellItemSize + 4
	storeBuyItemSize      = 22
	storeBuyListingSize   = storeBuyItemSize + 8
	storeBuyOfferSize     = storeBuyItemSize + 12
	recipeEntrySize       = 8
	manufactureRecipeSize = 12
)

// StoreSellItem is an item a sell store may list: its subcategory, object and
// item ids, count, enchant level, body part and price.
type StoreSellItem struct {
	SubCategory int32
	ObjectID    int32
	ItemID      int32
	Count       int32
	Enchant     uint16
	BodyPart    int32
	Price       int32
}

// EncodeStoreSellItem writes one unlisted sell store row.
func EncodeStoreSellItem(w *wire.Writer, it *StoreSellItem) {
	w.WriteInt32(it.SubCategory)
	w.WriteInt32(it.ObjectID)
	w.WriteInt32(it.ItemID)
	w.WriteInt32(it.Count)
	w.WriteUint16(0)
	w.WriteUint16(it.Enchant)
	w.WriteUint16(0)
	w.WriteInt32(it.BodyPart)
	w.WriteInt32(it.Price)
}

func (r *reader) storeSellItem() StoreSellItem {
	it := StoreSellItem{SubCategory: r.ReadInt32(), ObjectID: r.ReadInt32(), ItemID: r.ReadInt32(), Count: r.ReadInt32()}
	r.fixed16(0)
	it.Enchant = r.ReadUint16()
	r.fixed16(0)
	it.BodyPart, it.Price = r.ReadInt32(), r.ReadInt32()
	return it
}

// StoreSellListing is a listed sell store row: the item at its asked price,
// and the item's reference price.
type StoreSellListing struct {
	StoreSellItem
	ReferencePrice int32
}

// EncodeStoreSellListing writes one listed sell store row.
func EncodeStoreSellListing(w *wire.Writer, it *StoreSellListing) {
	w.WriteInt32(it.SubCategory)
	w.WriteInt32(it.ObjectID)
	w.WriteInt32(it.ItemID)
	w.WriteInt32(it.Count)
	w.WriteUint16(0)
	w.WriteUint16(it.Enchant)
	w.WriteUint16(0)
	w.WriteInt32(it.BodyPart)
	w.WriteInt32(it.Price)
	w.WriteInt32(it.ReferencePrice)
}

func (r *reader) storeSellListing() StoreSellListing {
	return StoreSellListing{StoreSellItem: r.storeSellItem(), ReferencePrice: r.ReadInt32()}
}

// PrivateStoreManageListSell is the sell store's manage window: the owner,
// whether it sells as one package, its adena, the items it may still list and
// the rows already listed.
type PrivateStoreManageListSell struct {
	OwnerID    int32
	Packaged   bool
	Adena      int32
	Candidates []StoreSellItem
	Listed     []StoreSellListing
}

// EncodePrivateStoreManageListSell writes a PrivateStoreManageListSell payload.
func EncodePrivateStoreManageListSell(w *wire.Writer, p PrivateStoreManageListSell) {
	offset := EncodePrivateStoreManageListSellHead(w, p.OwnerID, p.Packaged, p.Adena)
	w.PatchInt32(offset, int32(len(p.Candidates)))
	for i := range p.Candidates {
		EncodeStoreSellItem(w, &p.Candidates[i])
	}
	encodeRows(w, p.Listed, EncodeStoreSellListing)
}

// EncodePrivateStoreManageListSellHead writes a PrivateStoreManageListSell up
// to its candidate rows and returns the offset of their count, which the
// sender patches with PatchInt32 once it has written them with
// EncodeStoreSellItem. The listed rows follow their own count, from
// EncodeRowCount.
func EncodePrivateStoreManageListSellHead(w *wire.Writer, ownerID int32, packaged bool, adena int32) int {
	w.WriteUint8(opcode.GameServerPrivateStoreManageListSell)
	w.WriteInt32(ownerID)
	w.WriteInt32(wire.BoolInt32(packaged))
	w.WriteInt32(adena)
	return EncodeRowCount(w)
}

// DecodePrivateStoreManageListSell parses a PrivateStoreManageListSell payload.
func DecodePrivateStoreManageListSell(payload []byte) (PrivateStoreManageListSell, error) {
	r := newReader("PrivateStoreManageListSell", opcode.GameServerPrivateStoreManageListSell, payload)
	p := PrivateStoreManageListSell{OwnerID: r.ReadInt32(), Packaged: r.flag(), Adena: r.ReadInt32()}
	p.Candidates = rows(&r, storeSellItemSize, r.storeSellItem)
	p.Listed = rows(&r, storeSellListingSize, r.storeSellListing)
	return decoded(&r, p)
}

// PrivateStoreListSell is a sell store's window as a buyer sees it.
type PrivateStoreListSell struct {
	OwnerID    int32
	Packaged   bool
	BuyerAdena int32
	Items      []StoreSellListing
}

// EncodePrivateStoreListSell writes a PrivateStoreListSell payload.
func EncodePrivateStoreListSell(w *wire.Writer, p PrivateStoreListSell) {
	offset := EncodePrivateStoreListSellHead(w, p.OwnerID, p.Packaged, p.BuyerAdena)
	w.PatchInt32(offset, int32(len(p.Items)))
	for i := range p.Items {
		EncodeStoreSellListing(w, &p.Items[i])
	}
}

// EncodePrivateStoreListSellHead writes a PrivateStoreListSell up to its rows
// and returns the offset of the row count, which the sender patches with
// PatchInt32 once it has written the rows with EncodeStoreSellListing.
func EncodePrivateStoreListSellHead(w *wire.Writer, ownerID int32, packaged bool, buyerAdena int32) int {
	w.WriteUint8(opcode.GameServerPrivateStoreListSell)
	w.WriteInt32(ownerID)
	w.WriteInt32(wire.BoolInt32(packaged))
	w.WriteInt32(buyerAdena)
	return EncodeRowCount(w)
}

// DecodePrivateStoreListSell parses a PrivateStoreListSell payload.
func DecodePrivateStoreListSell(payload []byte) (PrivateStoreListSell, error) {
	r := newReader("PrivateStoreListSell", opcode.GameServerPrivateStoreListSell, payload)
	p := PrivateStoreListSell{OwnerID: r.ReadInt32(), Packaged: r.flag(), BuyerAdena: r.ReadInt32()}
	p.Items = rows(&r, storeSellListingSize, r.storeSellListing)
	return decoded(&r, p)
}

// StoreBuyItem is an item a buy store wants or may want: its item id, enchant
// level, count, reference price, body part and subcategory.
type StoreBuyItem struct {
	ItemID         int32
	Enchant        uint16
	Count          int32
	ReferencePrice int32
	BodyPart       int32
	SubCategory    uint16
}

// EncodeStoreBuyItem writes one unlisted buy store row.
func EncodeStoreBuyItem(w *wire.Writer, it *StoreBuyItem) {
	w.WriteInt32(it.ItemID)
	w.WriteUint16(it.Enchant)
	w.WriteInt32(it.Count)
	w.WriteInt32(it.ReferencePrice)
	w.WriteUint16(0)
	w.WriteInt32(it.BodyPart)
	w.WriteUint16(it.SubCategory)
}

func (r *reader) storeBuyItem() StoreBuyItem {
	it := StoreBuyItem{ItemID: r.ReadInt32(), Enchant: r.ReadUint16(), Count: r.ReadInt32(), ReferencePrice: r.ReadInt32()}
	r.fixed16(0)
	it.BodyPart, it.SubCategory = r.ReadInt32(), r.ReadUint16()
	return it
}

// StoreBuyListing is a wanted row of the buy store's manage window: the item
// and the price offered for it. The wire repeats the reference price after
// the price.
type StoreBuyListing struct {
	StoreBuyItem
	Price int32
}

// EncodeStoreBuyListing writes one wanted buy store row.
func EncodeStoreBuyListing(w *wire.Writer, it *StoreBuyListing) {
	w.WriteInt32(it.ItemID)
	w.WriteUint16(it.Enchant)
	w.WriteInt32(it.Count)
	w.WriteInt32(it.ReferencePrice)
	w.WriteUint16(0)
	w.WriteInt32(it.BodyPart)
	w.WriteUint16(it.SubCategory)
	w.WriteInt32(it.Price)
	w.WriteInt32(it.ReferencePrice)
}

func (r *reader) storeBuyListing() StoreBuyListing {
	it := StoreBuyListing{StoreBuyItem: r.storeBuyItem(), Price: r.ReadInt32()}
	r.fixed(it.ReferencePrice)
	return it
}

// PrivateStoreManageListBuy is the buy store's manage window: the owner, its
// adena, the items it may want and the rows already wanted.
type PrivateStoreManageListBuy struct {
	OwnerID    int32
	Adena      int32
	Candidates []StoreBuyItem
	Listed     []StoreBuyListing
}

// EncodePrivateStoreManageListBuy writes a PrivateStoreManageListBuy payload.
func EncodePrivateStoreManageListBuy(w *wire.Writer, p PrivateStoreManageListBuy) {
	offset := EncodePrivateStoreManageListBuyHead(w, p.OwnerID, p.Adena)
	w.PatchInt32(offset, int32(len(p.Candidates)))
	for i := range p.Candidates {
		EncodeStoreBuyItem(w, &p.Candidates[i])
	}
	encodeRows(w, p.Listed, EncodeStoreBuyListing)
}

// EncodePrivateStoreManageListBuyHead writes a PrivateStoreManageListBuy up to
// its candidate rows and returns the offset of their count, which the sender
// patches with PatchInt32 once it has written them with EncodeStoreBuyItem.
// The wanted rows follow their own count, from EncodeRowCount.
func EncodePrivateStoreManageListBuyHead(w *wire.Writer, ownerID, adena int32) int {
	w.WriteUint8(opcode.GameServerPrivateStoreManageListBuy)
	w.WriteInt32(ownerID)
	w.WriteInt32(adena)
	return EncodeRowCount(w)
}

// DecodePrivateStoreManageListBuy parses a PrivateStoreManageListBuy payload.
func DecodePrivateStoreManageListBuy(payload []byte) (PrivateStoreManageListBuy, error) {
	r := newReader("PrivateStoreManageListBuy", opcode.GameServerPrivateStoreManageListBuy, payload)
	p := PrivateStoreManageListBuy{OwnerID: r.ReadInt32(), Adena: r.ReadInt32()}
	p.Candidates = rows(&r, storeBuyItemSize, r.storeBuyItem)
	p.Listed = rows(&r, storeBuyListingSize, r.storeBuyListing)
	return decoded(&r, p)
}

// StoreBuyOffer is a wanted row as a seller sees it: the seller's own item
// that can fill it, the item with the count it takes, the price and the units
// still wanted.
type StoreBuyOffer struct {
	ObjectID int32
	StoreBuyItem
	Price  int32
	Wanted int32
}

// EncodeStoreBuyOffer writes one PrivateStoreListBuy row.
func EncodeStoreBuyOffer(w *wire.Writer, o *StoreBuyOffer) {
	w.WriteInt32(o.ObjectID)
	w.WriteInt32(o.ItemID)
	w.WriteUint16(o.Enchant)
	w.WriteInt32(o.Count)
	w.WriteInt32(o.ReferencePrice)
	w.WriteUint16(0)
	w.WriteInt32(o.BodyPart)
	w.WriteUint16(o.SubCategory)
	w.WriteInt32(o.Price)
	w.WriteInt32(o.Wanted)
}

// PrivateStoreListBuy is a buy store's window as a seller sees it.
type PrivateStoreListBuy struct {
	OwnerID     int32
	SellerAdena int32
	Offers      []StoreBuyOffer
}

// EncodePrivateStoreListBuy writes a PrivateStoreListBuy payload.
func EncodePrivateStoreListBuy(w *wire.Writer, p PrivateStoreListBuy) {
	offset := EncodePrivateStoreListBuyHead(w, p.OwnerID, p.SellerAdena)
	w.PatchInt32(offset, int32(len(p.Offers)))
	for i := range p.Offers {
		EncodeStoreBuyOffer(w, &p.Offers[i])
	}
}

// EncodePrivateStoreListBuyHead writes a PrivateStoreListBuy up to its rows
// and returns the offset of the row count, which the sender patches with
// PatchInt32 once it has written the rows with EncodeStoreBuyOffer.
func EncodePrivateStoreListBuyHead(w *wire.Writer, ownerID, sellerAdena int32) int {
	w.WriteUint8(opcode.GameServerPrivateStoreListBuy)
	w.WriteInt32(ownerID)
	w.WriteInt32(sellerAdena)
	return EncodeRowCount(w)
}

// DecodePrivateStoreListBuy parses a PrivateStoreListBuy payload.
func DecodePrivateStoreListBuy(payload []byte) (PrivateStoreListBuy, error) {
	r := newReader("PrivateStoreListBuy", opcode.GameServerPrivateStoreListBuy, payload)
	p := PrivateStoreListBuy{OwnerID: r.ReadInt32(), SellerAdena: r.ReadInt32()}
	p.Offers = rows(&r, storeBuyOfferSize, func() StoreBuyOffer {
		return StoreBuyOffer{ObjectID: r.ReadInt32(), StoreBuyItem: r.storeBuyItem(), Price: r.ReadInt32(), Wanted: r.ReadInt32()}
	})
	return decoded(&r, p)
}

// PrivateStoreMsgSell is the sell store title shown over its owner.
type PrivateStoreMsgSell struct {
	OwnerID int32
	Title   string
}

// EncodePrivateStoreMsgSell writes a PrivateStoreMsgSell payload.
func EncodePrivateStoreMsgSell(w *wire.Writer, p PrivateStoreMsgSell) {
	encodeStoreMessage(w, opcode.GameServerPrivateStoreMsgSell, p.OwnerID, p.Title)
}

// DecodePrivateStoreMsgSell parses a PrivateStoreMsgSell payload.
func DecodePrivateStoreMsgSell(payload []byte) (PrivateStoreMsgSell, error) {
	r := newReader("PrivateStoreMsgSell", opcode.GameServerPrivateStoreMsgSell, payload)
	return decoded(&r, PrivateStoreMsgSell{OwnerID: r.ReadInt32(), Title: r.ReadString()})
}

// PrivateStoreMsgBuy is the buy store title shown over its owner.
type PrivateStoreMsgBuy struct {
	OwnerID int32
	Title   string
}

// EncodePrivateStoreMsgBuy writes a PrivateStoreMsgBuy payload.
func EncodePrivateStoreMsgBuy(w *wire.Writer, p PrivateStoreMsgBuy) {
	encodeStoreMessage(w, opcode.GameServerPrivateStoreMsgBuy, p.OwnerID, p.Title)
}

// DecodePrivateStoreMsgBuy parses a PrivateStoreMsgBuy payload.
func DecodePrivateStoreMsgBuy(payload []byte) (PrivateStoreMsgBuy, error) {
	r := newReader("PrivateStoreMsgBuy", opcode.GameServerPrivateStoreMsgBuy, payload)
	return decoded(&r, PrivateStoreMsgBuy{OwnerID: r.ReadInt32(), Title: r.ReadString()})
}

// RecipeShopMsg is the workshop name shown over its owner.
type RecipeShopMsg struct {
	OwnerID int32
	Name    string
}

// EncodeRecipeShopMsg writes a RecipeShopMsg payload.
func EncodeRecipeShopMsg(w *wire.Writer, p RecipeShopMsg) {
	encodeStoreMessage(w, opcode.GameServerRecipeShopMsg, p.OwnerID, p.Name)
}

// DecodeRecipeShopMsg parses a RecipeShopMsg payload.
func DecodeRecipeShopMsg(payload []byte) (RecipeShopMsg, error) {
	r := newReader("RecipeShopMsg", opcode.GameServerRecipeShopMsg, payload)
	return decoded(&r, RecipeShopMsg{OwnerID: r.ReadInt32(), Name: r.ReadString()})
}

func encodeStoreMessage(w *wire.Writer, op byte, ownerID int32, text string) {
	w.WriteUint8(op)
	w.WriteInt32(ownerID)
	w.WriteString(text)
}

// ManufactureRecipe is one recipe a workshop crafts and what a craft costs.
type ManufactureRecipe struct {
	RecipeID int32
	Cost     int32
}

// EncodeManufactureRecipe writes one workshop recipe row.
func EncodeManufactureRecipe(w *wire.Writer, m *ManufactureRecipe) {
	w.WriteInt32(m.RecipeID)
	w.WriteInt32(0)
	w.WriteInt32(m.Cost)
}

func (r *reader) manufactureRecipe() ManufactureRecipe {
	m := ManufactureRecipe{RecipeID: r.ReadInt32()}
	r.fixed(0)
	m.Cost = r.ReadInt32()
	return m
}

// RecipeShopManageList is the workshop's manage window: the owner, its adena,
// the page it is set up from (Common for the common book, else the dwarven),
// the recipe ids of that book page and the workshop's recipes on it. The
// wire numbers the book's recipes from 1 in order.
type RecipeShopManageList struct {
	OwnerID int32
	Adena   int32
	Common  bool
	Book    []int32
	Offered []ManufactureRecipe
}

// EncodeRecipeShopManageList writes a RecipeShopManageList payload.
func EncodeRecipeShopManageList(w *wire.Writer, p RecipeShopManageList) {
	EncodeRecipeShopManageListHead(w, p.OwnerID, p.Adena, p.Common, len(p.Book))
	for i, id := range p.Book {
		EncodeRecipeEntry(w, id, int32(i+1))
	}
	encodeRows(w, p.Offered, EncodeManufactureRecipe)
}

// EncodeRecipeShopManageListHead writes a RecipeShopManageList up to its book
// rows, which the sender then writes with EncodeRecipeEntry. The offered
// recipes follow their int32 count, from EncodeRowCount.
func EncodeRecipeShopManageListHead(w *wire.Writer, ownerID, adena int32, common bool, rows int) {
	w.WriteUint8(opcode.GameServerRecipeShopManageList)
	w.WriteInt32(ownerID)
	w.WriteInt32(adena)
	w.WriteInt32(wire.BoolInt32(common))
	w.WriteInt32(int32(rows))
}

// DecodeRecipeShopManageList parses a RecipeShopManageList payload.
func DecodeRecipeShopManageList(payload []byte) (RecipeShopManageList, error) {
	r := newReader("RecipeShopManageList", opcode.GameServerRecipeShopManageList, payload)
	p := RecipeShopManageList{OwnerID: r.ReadInt32(), Adena: r.ReadInt32(), Common: r.flag()}
	p.Book = r.recipeEntries()
	p.Offered = rows(&r, manufactureRecipeSize, r.manufactureRecipe)
	return decoded(&r, p)
}

// RecipeShopSellList is a workshop's window as a customer sees it: the
// crafter, its current and max MP, the customer's adena and the recipes
// offered.
type RecipeShopSellList struct {
	CrafterID int32
	MP        int32
	MaxMP     int32
	Adena     int32
	Recipes   []ManufactureRecipe
}

// EncodeRecipeShopSellList writes a RecipeShopSellList payload.
func EncodeRecipeShopSellList(w *wire.Writer, p RecipeShopSellList) {
	EncodeRecipeShopSellListHead(w, p, len(p.Recipes))
	for i := range p.Recipes {
		EncodeManufactureRecipe(w, &p.Recipes[i])
	}
}

// EncodeRecipeShopSellListHead writes a RecipeShopSellList up to its rows,
// which the sender then writes with EncodeManufactureRecipe; p.Recipes is not
// read.
func EncodeRecipeShopSellListHead(w *wire.Writer, p RecipeShopSellList, rows int) {
	w.WriteUint8(opcode.GameServerRecipeShopSellList)
	w.WriteInt32(p.CrafterID)
	w.WriteInt32(p.MP)
	w.WriteInt32(p.MaxMP)
	w.WriteInt32(p.Adena)
	w.WriteInt32(int32(rows))
}

// DecodeRecipeShopSellList parses a RecipeShopSellList payload.
func DecodeRecipeShopSellList(payload []byte) (RecipeShopSellList, error) {
	r := newReader("RecipeShopSellList", opcode.GameServerRecipeShopSellList, payload)
	p := RecipeShopSellList{CrafterID: r.ReadInt32(), MP: r.ReadInt32(), MaxMP: r.ReadInt32(), Adena: r.ReadInt32()}
	p.Recipes = rows(&r, manufactureRecipeSize, r.manufactureRecipe)
	return decoded(&r, p)
}

// RecipeShopItemInfo is a workshop's craft window for one recipe.
type RecipeShopItemInfo struct {
	CrafterID int32
	RecipeID  int32
	MP        int32
	MaxMP     int32
}

// EncodeRecipeShopItemInfo writes a RecipeShopItemInfo payload.
func EncodeRecipeShopItemInfo(w *wire.Writer, p RecipeShopItemInfo) {
	w.WriteUint8(opcode.GameServerRecipeShopItemInfo)
	w.WriteInt32(p.CrafterID)
	w.WriteInt32(p.RecipeID)
	w.WriteInt32(p.MP)
	w.WriteInt32(p.MaxMP)
	w.WriteInt32(-1)
}

// DecodeRecipeShopItemInfo parses a RecipeShopItemInfo payload.
func DecodeRecipeShopItemInfo(payload []byte) (RecipeShopItemInfo, error) {
	r := newReader("RecipeShopItemInfo", opcode.GameServerRecipeShopItemInfo, payload)
	p := RecipeShopItemInfo{CrafterID: r.ReadInt32(), RecipeID: r.ReadInt32(), MP: r.ReadInt32(), MaxMP: r.ReadInt32()}
	r.fixed(-1)
	return decoded(&r, p)
}
