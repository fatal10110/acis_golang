package privatestore

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
)

// forbidden is an access level without the transaction right.
var forbidden = admin.AccessLevel{}

// TestListsRefuseForbiddenRights pins that a sell or buy list refuses an
// owner whose access level forbids running a store before anything else:
// nothing is listed and the package flag is left alone.
func TestListsRefuseForbiddenRights(t *testing.T) {
	w := newDealWorld()
	ownerInv := w.inventory(t, [2]int32{potionID, 4}, [2]int32{item.AdenaID, 500})
	potion := ownerInv.ItemByTemplateID(potionID)

	var s Store
	if got := s.FillSell(ownerInv, []SellRow{{ObjectID: potion.ObjectID, Count: 4, Price: 1}}, true, 0, forbidden); got != FillNotAuthorized {
		t.Fatalf("FillSell without the transaction right = %d, want FillNotAuthorized", got)
	}
	if list, packaged := s.SellList(); len(list) != 0 || packaged {
		t.Fatalf("refused sell list left %+v, packaged %v; want nothing listed", list, packaged)
	}
	if got := s.FillBuy(w.templates, []BuyRow{{TemplateID: potionID, Count: 2, Price: 1}}, 500, forbidden); got != FillNotAuthorized {
		t.Fatalf("FillBuy without the transaction right = %d, want FillNotAuthorized", got)
	}
	if list := s.BuyList(); len(list) != 0 {
		t.Fatalf("refused buy list left %+v, want nothing listed", list)
	}
}

// TestDealsRefuseForbiddenRights pins that a buy from a sell store or a sale
// into a buy store refuses a requester whose access level forbids dealing:
// nothing changes hands, the lists keep every row and the store stays open.
// A store no longer open refuses silently first, as the request reads it.
func TestDealsRefuseForbiddenRights(t *testing.T) {
	w := newDealWorld()
	ownerInv := w.inventory(t, [2]int32{potionID, 4}, [2]int32{item.AdenaID, 500})
	potion := ownerInv.ItemByTemplateID(potionID)
	buyerInv := w.inventory(t, [2]int32{item.AdenaID, 500})
	sellerInv := w.inventory(t, [2]int32{potionID, 2})

	var sell Store
	sell.FillSell(ownerInv, []SellRow{{ObjectID: potion.ObjectID, Count: 4, Price: 1}}, false, 0, allowed)
	sell.SetOperateType(OperateSell)
	deal, err := sell.Buy(w.svc, Trader{Inv: ownerInv}, Trader{Inv: buyerInv}, []PurchaseRow{{ObjectID: potion.ObjectID, Count: 4, Price: 1}}, forbidden)
	if err != nil || deal.Status != DealNotAuthorized || len(deal.Rows) != 0 || len(deal.Persist) != 0 {
		t.Fatalf("buy without the transaction right = %+v, %v; want DealNotAuthorized moving nothing", deal, err)
	}
	if list, _ := sell.SellList(); len(list) != 1 || list[0].Count != 4 || sell.OperateType() != OperateSell {
		t.Fatalf("refused buy left sell list %+v, operate %d", list, sell.OperateType())
	}

	var buy Store
	buy.FillBuy(w.templates, []BuyRow{{TemplateID: potionID, Count: 2, Price: 1}}, 500, allowed)
	buy.SetOperateType(OperateBuy)
	stack := sellerInv.ItemByTemplateID(potionID)
	deal, err = buy.Sell(w.svc, Trader{Inv: ownerInv}, Trader{Inv: sellerInv}, []SaleRow{{ObjectID: stack.ObjectID, ItemID: potionID, Count: 2, Price: 1}}, forbidden)
	if err != nil || deal.Status != DealNotAuthorized || len(deal.Rows) != 0 || len(deal.Persist) != 0 {
		t.Fatalf("sale without the transaction right = %+v, %v; want DealNotAuthorized moving nothing", deal, err)
	}
	if list := buy.BuyList(); len(list) != 1 || list[0].Quantity != 2 || buy.OperateType() != OperateBuy {
		t.Fatalf("refused sale left buy list %+v, operate %d", list, buy.OperateType())
	}

	if held(buyerInv, potionID) != 0 || held(sellerInv, potionID) != 2 || held(ownerInv, potionID) != 4 || held(ownerInv, item.AdenaID) != 500 {
		t.Fatal("a refused deal moved items")
	}

	sell.SetOperateType(OperateSellManage)
	if deal, _ := sell.Buy(w.svc, Trader{Inv: ownerInv}, Trader{Inv: buyerInv}, []PurchaseRow{{ObjectID: potion.ObjectID, Count: 4, Price: 1}}, forbidden); deal.Status != DealRefused {
		t.Fatalf("buy from a closed store without the transaction right = %d, want the silent DealRefused", deal.Status)
	}
	buy.SetOperateType(OperateBuyManage)
	if deal, _ := buy.Sell(w.svc, Trader{Inv: ownerInv}, Trader{Inv: sellerInv}, []SaleRow{{ObjectID: stack.ObjectID, ItemID: potionID, Count: 2, Price: 1}}, forbidden); deal.Status != DealRefused {
		t.Fatalf("sale to a closed store without the transaction right = %d, want the silent DealRefused", deal.Status)
	}
}
