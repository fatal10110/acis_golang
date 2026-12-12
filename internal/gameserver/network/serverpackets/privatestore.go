package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/privatestore"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/recipe"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Private store and workshop opcodes.
const (
	OpcodePrivateStoreManageListSell = opcode.GameServerPrivateStoreManageListSell
	OpcodePrivateStoreListSell       = opcode.GameServerPrivateStoreListSell
	OpcodePrivateStoreMsgSell        = opcode.GameServerPrivateStoreMsgSell
	OpcodePrivateStoreManageListBuy  = opcode.GameServerPrivateStoreManageListBuy
	OpcodePrivateStoreListBuy        = opcode.GameServerPrivateStoreListBuy
	OpcodePrivateStoreMsgBuy         = opcode.GameServerPrivateStoreMsgBuy
	OpcodeRecipeShopManageList       = opcode.GameServerRecipeShopManageList
	OpcodeRecipeShopSellList         = opcode.GameServerRecipeShopSellList
	OpcodeRecipeShopItemInfo         = opcode.GameServerRecipeShopItemInfo
	OpcodeRecipeShopMsg              = opcode.GameServerRecipeShopMsg
)

// FramePrivateStoreManageListSell builds the sell store's manage window:
// the owner's adena, the items it may still list (each at its reference
// price) and the rows already listed. A row whose template templates no
// longer holds (one a reload removed) is left out.
func FramePrivateStoreManageListSell(ownerID int32, packaged bool, adena int, candidates []privatestore.SellCandidate, listed []privatestore.SellItem, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	countOffset := layout.EncodePrivateStoreManageListSellHead(w, ownerID, packaged, int32(adena))
	writeInt32Rows(w, countOffset, candidates, func(c privatestore.SellCandidate) bool {
		tmpl, ok := templates.Get(c.Item.TemplateID)
		if ok {
			row := storeSellItem(tmpl, c.Item.ObjectID, c.Count, c.Item.EnchantLevel, tmpl.ReferencePrice)
			layout.EncodeStoreSellItem(w, &row)
		}
		return ok
	})
	writeListedSellRows(w, layout.EncodeRowCount(w), listed, templates)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FramePrivateStoreListSell builds a sell store's window as buyer sees it:
// the store's owner, whether it sells as one package, the buyer's adena and
// every listed row with its price and reference price. A row whose template
// templates no longer holds (one a reload removed) is left out.
func FramePrivateStoreListSell(ownerID int32, packaged bool, buyerAdena int, listed []privatestore.SellItem, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	countOffset := layout.EncodePrivateStoreListSellHead(w, ownerID, packaged, int32(buyerAdena))
	writeListedSellRows(w, countOffset, listed, templates)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// writeListedSellRows writes the rows of a sell store's listed items, each
// with its price and reference price, and patches their count at
// countOffset.
func writeListedSellRows(w *wire.Writer, countOffset int, listed []privatestore.SellItem, templates *item.Table) {
	writeInt32Rows(w, countOffset, listed, func(row privatestore.SellItem) bool {
		tmpl, ok := templates.Get(row.TemplateID)
		if ok {
			layout.EncodeStoreSellListing(w, &layout.StoreSellListing{
				StoreSellItem:  storeSellItem(tmpl, row.ObjectID, row.Count, row.Enchant, int32(row.Price)),
				ReferencePrice: tmpl.ReferencePrice,
			})
		}
		return ok
	})
}

// writeInt32Rows writes each row write accepts and patches the 32-bit row
// count at countOffset with the rows it reported written.
func writeInt32Rows[T any](w *wire.Writer, countOffset int, rows []T, write func(T) bool) {
	var written int32
	for _, row := range rows {
		if write(row) {
			written++
		}
	}
	w.PatchInt32(countOffset, written)
}

// storeSellItem is the item fields every sell-store row shares: its type,
// object, item, count, enchant, body part and price.
func storeSellItem(tmpl *item.Template, objectID int32, count, enchant int, price int32) layout.StoreSellItem {
	_, type2 := tmpl.Category()
	return layout.StoreSellItem{
		SubCategory: int32(type2),
		ObjectID:    objectID,
		ItemID:      tmpl.ID,
		Count:       int32(count),
		Enchant:     uint16(enchant),
		BodyPart:    int32(tmpl.Slot),
		Price:       price,
	}
}

// FramePrivateStoreManageListBuy builds the buy store's manage window: the
// owner's adena, the items it may want (one per item that does not stack)
// and the rows already wanted. A row whose template templates no longer
// holds (one a reload removed) is left out.
func FramePrivateStoreManageListBuy(ownerID int32, adena int, candidates []item.InstanceState, listed []privatestore.BuyItem, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	countOffset := layout.EncodePrivateStoreManageListBuyHead(w, ownerID, int32(adena))
	writeInt32Rows(w, countOffset, candidates, func(st item.InstanceState) bool {
		tmpl, ok := templates.Get(st.TemplateID)
		if ok {
			wanted := storeBuyItem(tmpl, st.EnchantLevel, st.Count)
			layout.EncodeStoreBuyItem(w, &wanted)
		}
		return ok
	})
	writeInt32Rows(w, layout.EncodeRowCount(w), listed, func(row privatestore.BuyItem) bool {
		tmpl, ok := templates.Get(row.TemplateID)
		if ok {
			layout.EncodeStoreBuyListing(w, &layout.StoreBuyListing{StoreBuyItem: storeBuyItem(tmpl, row.Enchant, row.Quantity), Price: int32(row.Price)})
		}
		return ok
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FramePrivateStoreListBuy builds a buy store's window as seller sees it:
// the store's owner, the seller's adena and every wanted row, showing the
// seller's own instance that can fill it, how many units of it the row
// takes, the price and the units still wanted. A row whose template
// templates no longer holds (one a reload removed) is left out.
func FramePrivateStoreListBuy(ownerID int32, sellerAdena int, offers []privatestore.BuyOffer, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	countOffset := layout.EncodePrivateStoreListBuyHead(w, ownerID, int32(sellerAdena))
	writeInt32Rows(w, countOffset, offers, func(offer privatestore.BuyOffer) bool {
		tmpl, ok := templates.Get(offer.TemplateID)
		if ok {
			layout.EncodeStoreBuyOffer(w, &layout.StoreBuyOffer{
				ObjectID:     offer.ObjectID,
				StoreBuyItem: storeBuyItem(tmpl, offer.Enchant, offer.Count),
				Price:        int32(offer.Price),
				Wanted:       int32(offer.Quantity),
			})
		}
		return ok
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// storeBuyItem is the item fields every buy-store row shares: its item,
// enchant, count, reference price, body part and type.
func storeBuyItem(tmpl *item.Template, enchant, count int) layout.StoreBuyItem {
	_, type2 := tmpl.Category()
	return layout.StoreBuyItem{
		ItemID:         tmpl.ID,
		Enchant:        uint16(enchant),
		Count:          int32(count),
		ReferencePrice: tmpl.ReferencePrice,
		BodyPart:       int32(tmpl.Slot),
		SubCategory:    uint16(type2),
	}
}

// FramePrivateStoreMsgSell builds the sell store title shown over its
// owner.
func FramePrivateStoreMsgSell(ownerID int32, title string) wire.Frame {
	w := newWriter()
	layout.EncodePrivateStoreMsgSell(w, layout.PrivateStoreMsgSell{OwnerID: ownerID, Title: title})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePrivateStoreMsgBuy builds the buy store title shown over its owner.
func FramePrivateStoreMsgBuy(ownerID int32, title string) wire.Frame {
	w := newWriter()
	layout.EncodePrivateStoreMsgBuy(w, layout.PrivateStoreMsgBuy{OwnerID: ownerID, Title: title})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameRecipeShopMsg builds the workshop name shown over its owner.
func FrameRecipeShopMsg(ownerID int32, name string) wire.Frame {
	w := newWriter()
	layout.EncodeRecipeShopMsg(w, layout.RecipeShopMsg{OwnerID: ownerID, Name: name})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameRecipeShopManageList builds the workshop's manage window: the
// owner's adena, the page it is set up from (0 dwarven, 1 common), every
// recipe of the shown book page with its 1-based position, and the
// workshop's recipes on that page with their costs.
func FrameRecipeShopManageList(ownerID int32, adena int, dwarven bool, book []recipe.Recipe, offered []privatestore.ManufactureItem) wire.Frame {
	w := newWriter()
	layout.EncodeRecipeShopManageListHead(w, ownerID, int32(adena), !dwarven, len(book))
	for i, r := range book {
		layout.EncodeRecipeEntry(w, int32(r.ID), int32(i+1))
	}
	countOffset := layout.EncodeRowCount(w)
	writeManufactureItems(w, offered)
	w.PatchInt32(countOffset, int32(len(offered)))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameRecipeShopSellList builds a workshop's window as a customer sees it:
// the crafter, its current and max MP, the customer's adena and every
// recipe the workshop offers with its cost.
func FrameRecipeShopSellList(crafterID int32, mp, maxMP float64, customerAdena int, offered []privatestore.ManufactureItem) wire.Frame {
	w := newWriter()
	layout.EncodeRecipeShopSellListHead(w, layout.RecipeShopSellList{
		CrafterID: crafterID, MP: statInt32(mp), MaxMP: statInt32(maxMP), Adena: int32(customerAdena),
	}, len(offered))
	writeManufactureItems(w, offered)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func writeManufactureItems(w *wire.Writer, offered []privatestore.ManufactureItem) {
	for _, m := range offered {
		layout.EncodeManufactureRecipe(w, &layout.ManufactureRecipe{RecipeID: int32(m.RecipeID), Cost: int32(m.Cost)})
	}
}

// FrameRecipeShopItemInfo builds a workshop's craft window for recipeID:
// the crafter and its current and max MP.
func FrameRecipeShopItemInfo(crafterID, recipeID int32, mp, maxMP float64) wire.Frame {
	w := newWriter()
	layout.EncodeRecipeShopItemInfo(w, layout.RecipeShopItemInfo{CrafterID: crafterID, RecipeID: recipeID, MP: statInt32(mp), MaxMP: statInt32(maxMP)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
