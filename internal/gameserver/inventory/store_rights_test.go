package inventory

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
)

// TestStoreTransfersRefuseForbiddenRights pins that a deposit, withdrawal
// and package refuse an access level without the transaction right first,
// on a shared store only: a private warehouse is open to every level.
func TestStoreTransfersRefuseForbiddenRights(t *testing.T) {
	svc := NewService(&testIDs{next: 900})
	forbidden := admin.AccessLevel{AllowTransaction: false}
	fits := func(int) bool { return true }
	for _, tc := range []struct {
		name string
		run  func(rights admin.AccessLevel) StoreOutcome
		gate bool
	}{
		{"private deposit", func(r admin.AccessLevel) StoreOutcome {
			_, out, _ := svc.Deposit(nil, nil, nil, Holder{}, true, 0, fits, r)
			return out
		}, false},
		{"shared deposit", func(r admin.AccessLevel) StoreOutcome {
			_, out, _ := svc.Deposit(nil, nil, nil, Holder{}, false, 0, fits, r)
			return out
		}, true},
		{"private withdrawal", func(r admin.AccessLevel) StoreOutcome {
			_, out, _ := svc.Withdraw(nil, nil, nil, true, r)
			return out
		}, false},
		{"shared withdrawal", func(r admin.AccessLevel) StoreOutcome {
			_, out, _ := svc.Withdraw(nil, nil, nil, false, r)
			return out
		}, true},
		{"package", func(r admin.AccessLevel) StoreOutcome {
			_, out, _ := svc.SendPackage(nil, nil, nil, Holder{}, 0, fits, true, r)
			return out
		}, true},
	} {
		want := StoreDropped // nil inventory and store: dropped past the gate
		if tc.gate {
			want = StoreNotAuthorized
		}
		if got := tc.run(forbidden); got != want {
			t.Errorf("%s without the transaction right = %v, want %v", tc.name, got, want)
		}
		if got := tc.run(admin.AccessLevel{AllowTransaction: true}); got != StoreDropped {
			t.Errorf("%s with the transaction right = %v, want the dropped nil request", tc.name, got)
		}
	}
}
