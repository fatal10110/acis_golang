package dialog

import (
	"reflect"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
)

// TestParseChamberlainCommand pins how each command of the chamberlain
// dialog reads: words around runs of spaces, the first in any case but for
// the crown and certificate commands; a missing or unparsable argument is
// Malformed, the doors named before it kept.
func TestParseChamberlainCommand(t *testing.T) {
	t.Parallel()
	num := func(text string, value int) Number { return Number{Text: text, Value: value} }
	for _, tc := range []struct {
		command string
		want    ChamberlainCommand
	}{
		{"", nil},
		{"Chat 1", nil},
		{"Buy 1", nil},
		{"banish_foreigner", BanishForeigners{}},
		{"Banish_Foreigner_Show", ChamberlainPage{Need: clan.PrivCastleDismiss, File: "banishfore.htm"}},
		{"manage_functions", ChamberlainPage{Need: clan.PrivCastleSetFuncs, File: "manage.htm"}},
		{"products", ChamberlainPage{Need: clan.PrivCastleFunctions, File: "products.htm"}},
		{"castle_devices", ChamberlainPage{Need: clan.PrivCastleSetFuncs, File: "devices.htm"}},
		{"list_siege_clans", SiegeClans{}},
		{"receive_report", CastleReport{}},
		{"items", ProductList{}},
		{" ITEMS  35100", ProductList{ListID: 351001}},
		{"items x", ProductList{Malformed: true}},
		{"items 999999999", ProductList{Malformed: true}},
		{"manage_vault", Vault{}},
		{"manage_vault Deposit 50", Vault{Move: VaultDeposit, Amount: 50}},
		{"manage_vault withdraw 50", Vault{Move: VaultWithdraw, Amount: 50}},
		{"manage_vault withdraw", Vault{Move: VaultWithdraw}},
		{"manage_vault other 50", Vault{Amount: 50}},
		{"manage_vault deposit x", Vault{Move: VaultDeposit, Malformed: true}},
		{"operate_door", OperateDoors{Page: true}},
		{"operate_door 1 7 8", OperateDoors{Open: true, DoorIDs: []int{7, 8}}},
		{"operate_door 0 7", OperateDoors{DoorIDs: []int{7}}},
		{"operate_door 1 7 x 8", OperateDoors{Open: true, DoorIDs: []int{7}, Malformed: true}},
		{"operate_door x 7", OperateDoors{Malformed: true}},
		{"tax_set", TaxPage{}},
		{"tax_adjust", TaxRate{}},
		{"tax_adjust -5", TaxRate{Percent: -5}},
		{"tax_adjust x", TaxRate{Malformed: true}},
		{"manor", ManorPage{Malformed: true}},
		{"manor 0", ManorPage{File: "manor/manor.htm"}},
		{"manor 4 2", ManorPage{File: "manor/manor_help002.htm"}},
		{"manor 4", ManorPage{Malformed: true}},
		{"manor 3", ManorPage{File: "no.htm"}},
		{"manor_menu_select?ask=3&state=-1&time=1", ManorWindow{Menu: ManorMenu{Ask: 3, State: -1, Next: true}}},
		{"manor_menu_select", ManorWindow{}},
		{"manor_menu_select?ask=3&state=x&time=1", ManorWindow{}},
		{"Manor_menu_select?ask=3&state=-1&time=1", nil},
		{"siege_change", SiegeDate{}},
		{"siege_time_set 0", SiegeHour{}},
		{"siege_time_set 1 8", SiegeHour{Chosen: true, Hour: 8}},
		{"siege_time_set 1", SiegeHour{Chosen: true, Malformed: true}},
		{"siege_time_set", SiegeHour{Malformed: true}},
		{"give_crown", GiveCrown{}},
		{"Give_Crown", nil},
		{"manor_certificate", Certificates{}},
		{"validate_certificate", Certificates{Buy: true}},
		{"Validate_Certificate", nil},
		{"doors_update", DoorUpgradePage{}},
		{"doors_update 7", DoorUpgradePage{Gate: "7", Malformed: true}},
		{"doors_update 7 2", DoorUpgradePage{Gate: "7", Type: "2"}},
		{"doors_choose_upgrade 7 +2 3", DoorUpgradeOffer{Gate: "7", Type: num("+2", 2), Ratio: num("3", 3)}},
		{"doors_choose_upgrade 7 2", DoorUpgradeOffer{Gate: "7", Type: num("2", 2), Malformed: true}},
		{"doors_choose_upgrade 7 x 3", DoorUpgradeOffer{Gate: "7", Type: num("x", 0), Ratio: num("3", 3), Malformed: true}},
		{"doors_confirm_upgrade 7 2 3", DoorUpgradeOrder{DoorUpgradeOffer: DoorUpgradeOffer{Gate: "7", Type: num("2", 2), Ratio: num("3", 3)}, GateID: 7}},
		{"doors_confirm_upgrade x 2 3", DoorUpgradeOrder{DoorUpgradeOffer: DoorUpgradeOffer{Gate: "x", Type: num("2", 2), Ratio: num("3", 3)}, BadGate: true}},
		{"traps_update", TrapUpgradePage{}},
		{"traps_update 1", TrapUpgradePage{Trap: "1"}},
		{"traps_choose_upgrade 1 2", TrapUpgradeOffer{Trap: "1", Level: num("2", 2)}},
		{"traps_choose_upgrade 1", TrapUpgradeOffer{Trap: "1", Malformed: true}},
		{"traps_confirm_upgrade 1 2", TrapUpgradeOrder{TrapUpgradeOffer: TrapUpgradeOffer{Trap: "1", Level: num("2", 2)}, TrapID: 1}},
		{"traps_confirm_upgrade x 2", TrapUpgradeOrder{TrapUpgradeOffer: TrapUpgradeOffer{Trap: "x", Level: num("2", 2)}, BadTrap: true}},
	} {
		if got := parseChamberlainCommand(tc.command); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("parseChamberlainCommand(%q) = %#v, want %#v", tc.command, got, tc.want)
		}
	}
}
