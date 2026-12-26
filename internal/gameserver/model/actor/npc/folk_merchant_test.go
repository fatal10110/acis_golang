package npc

import "testing"

// TestFolkMerchantKinds pins the civilian types a buylist purchase or
// try-on may target: the merchant and every type built on it, the wyvern
// manager included through the castle chamberlain. A mercenary manager is no
// merchant but trades too, and a warehouse keeper does neither. Players may
// sell to whoever trades.
func TestFolkMerchantKinds(t *testing.T) {
	for _, tc := range []struct {
		kind      string
		merchant  bool
		mercenary bool
	}{
		{"Merchant", true, false},
		{"Fisherman", true, false},
		{"CastleChamberlain", true, false},
		{"ClanHallManagerNpc", true, false},
		{"ManorManagerNpc", true, false},
		{"WyvernManagerNpc", true, false},
		{"MercenaryManagerNpc", false, true},
		{"WarehouseKeeper", false, false},
	} {
		inst, err := NewInstance(1, &Template{ID: 30001, TemplateID: 30001, Type: tc.kind, Level: 1, HPMax: 100})
		if err != nil {
			t.Fatalf("%s: new instance: %v", tc.kind, err)
		}
		f, err := NewFolk(inst)
		if err != nil {
			t.Fatalf("%s: new folk: %v", tc.kind, err)
		}
		if got := f.Merchant(); got != tc.merchant {
			t.Errorf("%s: Merchant() = %v, want %v", tc.kind, got, tc.merchant)
		}
		if got := f.MercenaryManager(); got != tc.mercenary {
			t.Errorf("%s: MercenaryManager() = %v, want %v", tc.kind, got, tc.mercenary)
		}
		if got, want := f.BuysItems(), tc.merchant || tc.mercenary; got != want {
			t.Errorf("%s: BuysItems() = %v, want %v", tc.kind, got, want)
		}
	}
}
