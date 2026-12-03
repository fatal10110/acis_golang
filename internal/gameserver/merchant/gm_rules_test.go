package merchant

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/buylist"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/rs/zerolog"
)

type seqIDs struct{ next int32 }

func (s *seqIDs) NextID() (int32, error) { s.next++; return s.next, nil }

// TestBuyFromListNoNPCSellsNeedsGM pins that a list no NPC sells refuses a
// buyer who is not a game master, silently and before anything moves, and
// sells to one who is.
func TestBuyFromListNoNPCSellsNeedsGM(t *testing.T) {
	const itemID int32 = 1000
	templates := item.NewTable([]*item.Template{
		{ID: itemID, Kind: item.KindEtcItem, Stackable: true, Tradable: true, Destroyable: true, Duration: -1, EtcItem: &item.EtcItemDetail{}},
	})
	lists := buylist.NewTable([]buylist.List{{ID: 1, NPCID: 0, Products: []buylist.Product{{BuyListID: 1, ItemID: itemID, MaxCount: -1}}}})
	svc := NewService(lists, NewStock(lists, nil, nil, time.Now, zerolog.Nop()), &seqIDs{next: 500}, DefaultConfig())
	list, _ := svc.List(1)
	rows := []BuyRow{{ItemID: itemID, Count: 2}}

	inv := itemcontainer.NewPlayerInventory(1, templates)
	if res, err := svc.Buy(inv, list, rows, 0, false); err != nil || res.Outcome != BuyDropped {
		t.Fatalf("non-GM purchase from a list no NPC sells = %+v, %v; want dropped", res, err)
	}
	if inv.ItemByTemplateID(itemID) != nil {
		t.Fatal("a refused purchase created the item")
	}
	if res, err := svc.Buy(inv, list, rows, 0, true); err != nil || res.Outcome != BuyDone {
		t.Fatalf("GM purchase from a list no NPC sells = %+v, %v; want done", res, err)
	}
}

// TestTryOnOutOfReachNeedsGM pins that a try-on with the merchant out of
// interaction reach is refused silently unless the player is a game master.
func TestTryOnOutOfReachNeedsGM(t *testing.T) {
	lists := buylist.NewTable([]buylist.List{{ID: 1, NPCID: 30001}})
	svc := NewService(lists, NewStock(lists, nil, nil, time.Now, zerolog.Nop()), &seqIDs{}, DefaultConfig())
	list, _ := svc.List(1)
	inv := itemcontainer.NewPlayerInventory(1, item.NewTable(nil))
	user, gm := admin.AccessLevel{}, admin.AccessLevel{IsGM: true}

	for _, tc := range []struct {
		name    string
		inReach bool
		rights  admin.AccessLevel
		want    TryOnOutcome
	}{
		{"player out of reach", false, user, TryOnDropped},
		{"game master out of reach", false, gm, TryOnDone},
		{"player in reach", true, user, TryOnDone},
	} {
		if got := svc.TryOn(inv, list, nil, tc.inReach, tc.rights).Outcome; got != tc.want {
			t.Errorf("%s: try-on = %v, want %v", tc.name, got, tc.want)
		}
	}
}
