package inventory

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
)

// TestDiscardRefusesForbiddenRights pins that a drop the holder asks for
// refuses an access level without the transaction right before anything
// moves, while the same drop goes through with the right.
func TestDiscardRefusesForbiddenRights(t *testing.T) {
	templates := item.NewTable([]*item.Template{
		{ID: item.AdenaID, Kind: item.KindEtcItem, Stackable: true, Dropable: true, Tradable: true, Destroyable: true, Duration: -1, EtcItem: &item.EtcItemDetail{}},
	})
	inv := itemcontainer.NewPlayerInventory(1, templates)
	adena := inv.AddNew(item.AdenaID, 100, 500)
	inv.DrainUpdates()
	svc := NewService(&testIDs{next: 900})

	res, failure, err := svc.Discard(inv, adena.ObjectID, 40, admin.AccessLevel{})
	if err != nil || failure != DropNotAuthorized || res.Dropped != nil {
		t.Fatalf("Discard without the transaction right = %+v, %v, %v; want DropNotAuthorized", res, failure, err)
	}
	if got := inv.ItemByObjectID(adena.ObjectID).Snapshot().Count; got != 100 {
		t.Fatalf("refused discard left %d adena, want 100", got)
	}
	if updates := inv.DrainUpdates(); len(updates) != 0 {
		t.Fatalf("refused discard queued updates %+v", updates)
	}

	res, failure, err = svc.Discard(inv, adena.ObjectID, 40, admin.AccessLevel{AllowTransaction: true})
	if err != nil || failure != DropOK || res.Dropped == nil || res.Dropped.Count != 40 {
		t.Fatalf("Discard with the transaction right = %+v, %v, %v; want 40 dropped", res, failure, err)
	}
	if _, failure, _ := svc.Discard(inv, 999, 1, admin.AccessLevel{AllowTransaction: true}); failure != DropNoop {
		t.Fatalf("Discard of an item not held = %v, want DropNoop", failure)
	}
}

// TestMayDiscardLetsGMDropWhenDiscardsAreOff pins the server discard rule:
// with discards allowed anyone drops; with them off only a game master does.
func TestMayDiscardLetsGMDropWhenDiscardsAreOff(t *testing.T) {
	user, gm := admin.AccessLevel{AllowTransaction: true}, admin.AccessLevel{IsGM: true, AllowTransaction: true}
	for _, tc := range []struct {
		name     string
		rights   admin.AccessLevel
		disabled bool
		want     bool
	}{
		{"player, discards on", user, false, true},
		{"game master, discards on", gm, false, true},
		{"player, discards off", user, true, false},
		{"game master, discards off", gm, true, true},
	} {
		if got := MayDiscard(tc.rights, tc.disabled); got != tc.want {
			t.Errorf("%s: MayDiscard = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestSendPackageOutOfReachNeedsGM pins that a package sent away from a
// warehouse keeper is dropped unless the holder is a game master, ahead of
// the transaction right.
func TestSendPackageOutOfReachNeedsGM(t *testing.T) {
	svc := NewService(&testIDs{next: 900})
	fits := func(int) bool { return true }
	for _, tc := range []struct {
		name     string
		atKeeper bool
		rights   admin.AccessLevel
		want     StoreOutcome
	}{
		{"player away from a keeper", false, admin.AccessLevel{AllowTransaction: true}, StoreDropped},
		{"restricted player away from a keeper", false, admin.AccessLevel{}, StoreDropped},
		{"restricted game master away from a keeper", false, admin.AccessLevel{IsGM: true}, StoreNotAuthorized},
		{"restricted player at a keeper", true, admin.AccessLevel{}, StoreNotAuthorized},
	} {
		if _, got, _ := svc.SendPackage(nil, nil, nil, Holder{}, 0, fits, tc.atKeeper, tc.rights); got != tc.want {
			t.Errorf("%s: SendPackage = %v, want %v", tc.name, got, tc.want)
		}
	}
}
