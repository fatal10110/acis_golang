package dialog

import (
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
)

// ChamberlainCommand is one of the castle chamberlain dialog's own commands,
// read into the type that holds its arguments. A command's Malformed is set
// when an argument it needs is missing or does not parse: the handling then
// stops where the command first uses its arguments, past its privilege gate.
type ChamberlainCommand interface{ chamberlainCommand() }

type (
	// ChamberlainPage opens the chamberlain page File for a talker holding
	// Need.
	ChamberlainPage struct {
		Need clan.Privilege
		File string
	}
	// BanishForeigners throws the players of other clans out of the castle's
	// grounds.
	BanishForeigners struct{}
	// SiegeClans opens the castle's siege window.
	SiegeClans struct{}
	// CastleReport opens the castle report to the lord.
	CastleReport struct{}
	// ProductList opens buylist ListID, 0 when the command names none.
	ProductList struct {
		ListID    int
		Malformed bool
	}
	// Vault makes Move of Amount, when positive, then opens the vault page.
	Vault struct {
		Move      VaultMove
		Amount    int
		Malformed bool
	}
	// OperateDoors opens the castle's door page when Page is set; otherwise
	// it opens or closes each gate of DoorIDs, those named before the fault
	// when Malformed is set.
	OperateDoors struct {
		Page      bool
		Open      bool
		DoorIDs   []int
		Malformed bool
	}
	// TaxPage opens the tax page.
	TaxPage struct{}
	// TaxRate sets the next tax rate to Percent.
	TaxRate struct {
		Percent   int
		Malformed bool
	}
	// ManorPage opens the chamberlain page File while the manor is on; its
	// arguments, Malformed or not, are not used while it is off.
	ManorPage struct {
		File      string
		Malformed bool
	}
	// ManorWindow opens the manor window Menu asks for.
	ManorWindow struct{ Menu ManorMenu }
	// SiegeDate opens the siege date page.
	SiegeDate struct{}
	// SiegeHour moves the siege to Hour when Chosen is set, else opens the
	// hour choice.
	SiegeHour struct {
		Chosen    bool
		Hour      int
		Malformed bool
	}
	// GiveCrown hands the lord the Lord's Crown.
	GiveCrown struct{}
	// Certificates opens the certificate sale page, or sells a bundle when
	// Buy is set.
	Certificates struct{ Buy bool }
	// DoorUpgradePage opens the castle's gate upgrade page, or with a Gate
	// the page of its upgrades, Type being its price class as typed.
	DoorUpgradePage struct {
		Gate, Type string
		Malformed  bool
	}
	// DoorUpgradeOffer shows the price of upgrading Gate, of price class
	// Type, to Ratio.
	DoorUpgradeOffer struct {
		Gate        string
		Type, Ratio Number
		Malformed   bool
	}
	// DoorUpgradeOrder buys the upgrade its DoorUpgradeOffer prices, for the
	// gate GateID. BadGate is set when Gate is no number, which stops the
	// handling only once the upgrade has a price.
	DoorUpgradeOrder struct {
		DoorUpgradeOffer
		GateID  int
		BadGate bool
	}
	// TrapUpgradePage opens the castle's trap upgrade page, or with a Trap
	// the page of its upgrades.
	TrapUpgradePage struct{ Trap string }
	// TrapUpgradeOffer shows the price of upgrading Trap to Level.
	TrapUpgradeOffer struct {
		Trap      string
		Level     Number
		Malformed bool
	}
	// TrapUpgradeOrder buys the upgrade its TrapUpgradeOffer prices, for the
	// trap TrapID. BadTrap is set when Trap is no number, which stops the
	// handling only once the upgrade has a price.
	TrapUpgradeOrder struct {
		TrapUpgradeOffer
		TrapID  int
		BadTrap bool
	}
)

// Number is a numeric argument: its Value, and the Text it was typed as,
// which the pages show.
type Number struct {
	Text  string
	Value int
}

// VaultMove is what a manage_vault command does to the castle's treasury.
type VaultMove int

const (
	// VaultShow only shows the treasury.
	VaultShow VaultMove = iota
	// VaultDeposit moves the talker's adena in.
	VaultDeposit
	// VaultWithdraw moves adena out to the talker.
	VaultWithdraw
)

func (ChamberlainPage) chamberlainCommand()  {}
func (BanishForeigners) chamberlainCommand() {}
func (SiegeClans) chamberlainCommand()       {}
func (CastleReport) chamberlainCommand()     {}
func (ProductList) chamberlainCommand()      {}
func (Vault) chamberlainCommand()            {}
func (OperateDoors) chamberlainCommand()     {}
func (TaxPage) chamberlainCommand()          {}
func (TaxRate) chamberlainCommand()          {}
func (ManorPage) chamberlainCommand()        {}
func (ManorWindow) chamberlainCommand()      {}
func (SiegeDate) chamberlainCommand()        {}
func (SiegeHour) chamberlainCommand()        {}
func (GiveCrown) chamberlainCommand()        {}
func (Certificates) chamberlainCommand()     {}
func (DoorUpgradePage) chamberlainCommand()  {}
func (DoorUpgradeOffer) chamberlainCommand() {}
func (TrapUpgradePage) chamberlainCommand()  {}
func (TrapUpgradeOffer) chamberlainCommand() {}

// parseChamberlainCommand reads command as one of the chamberlain dialog's
// own commands: by its first word, around runs of spaces, matched in any
// case but for give_crown and the certificate commands, which match exactly;
// or by the prefix manor_menu_select. It returns nil for any other command,
// which reaches the merchant's.
func parseChamberlainCommand(command string) ChamberlainCommand {
	words := strings.FieldsFunc(command, func(r rune) bool { return r == ' ' })
	if len(words) == 0 {
		return nil
	}
	switch words[0] {
	case "give_crown":
		return GiveCrown{}
	case "manor_certificate":
		return Certificates{}
	case "validate_certificate":
		return Certificates{Buy: true}
	}
	args := words[1:]
	is := func(name string) bool { return strings.EqualFold(words[0], name) }
	switch {
	case is("banish_foreigner"):
		return BanishForeigners{}
	case is("banish_foreigner_show"):
		return ChamberlainPage{Need: clan.PrivCastleDismiss, File: "banishfore.htm"}
	case is("manage_functions"):
		return ChamberlainPage{Need: clan.PrivCastleSetFuncs, File: "manage.htm"}
	case is("products"):
		return ChamberlainPage{Need: clan.PrivCastleFunctions, File: "products.htm"}
	case is("castle_devices"):
		return ChamberlainPage{Need: clan.PrivCastleSetFuncs, File: "devices.htm"}
	case is("list_siege_clans"):
		return SiegeClans{}
	case is("receive_report"):
		return CastleReport{}
	case is("items"):
		return parseProductList(args)
	case is("manage_vault"):
		return parseVault(args)
	case is("operate_door"):
		return parseOperateDoors(args)
	case is("tax_set"):
		return TaxPage{}
	case is("tax_adjust"):
		return parseTaxRate(args)
	case is("manor"):
		return parseManorPage(args)
	case is("siege_change"):
		return SiegeDate{}
	case is("siege_time_set"):
		return parseSiegeHour(args)
	case is("doors_update"):
		return parseDoorUpgradePage(args)
	case is("doors_choose_upgrade"):
		return parseDoorUpgrade(args)
	case is("doors_confirm_upgrade"):
		order := DoorUpgradeOrder{DoorUpgradeOffer: parseDoorUpgrade(args)}
		id, ok := parseInt(order.Gate)
		order.GateID, order.BadGate = id, !ok
		return order
	case is("traps_update"):
		return TrapUpgradePage{Trap: word(args, 0)}
	case is("traps_choose_upgrade"):
		return parseTrapUpgrade(args)
	case is("traps_confirm_upgrade"):
		order := TrapUpgradeOrder{TrapUpgradeOffer: parseTrapUpgrade(args)}
		id, ok := parseInt(order.Trap)
		order.TrapID, order.BadTrap = id, !ok
		return order
	case strings.HasPrefix(command, "manor_menu_select"):
		return ManorWindow{Menu: ChamberlainManorMenu(command)}
	}
	return nil
}

// word is argument i of args, "" when there are fewer.
func word(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

// parseInt reads s as a decimal int32, 0 when it is none.
func parseInt(s string) (int, bool) {
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, false
	}
	return int(n), true
}

// parseNumber reads s as parseInt does, keeping its text.
func parseNumber(s string) (Number, bool) {
	n, ok := parseInt(s)
	return Number{Text: s, Value: n}, ok
}

// parseProductList reads "items <n>", which names buylist <n>1.
func parseProductList(args []string) ProductList {
	if len(args) == 0 {
		return ProductList{}
	}
	id, ok := parseInt(args[0] + "1")
	return ProductList{ListID: id, Malformed: !ok}
}

// parseVault reads "manage_vault [deposit|withdraw] <amount>", amount 0
// when it names none.
func parseVault(args []string) Vault {
	var v Vault
	switch move := word(args, 0); {
	case strings.EqualFold(move, "deposit"):
		v.Move = VaultDeposit
	case strings.EqualFold(move, "withdraw"):
		v.Move = VaultWithdraw
	}
	if len(args) > 1 {
		n, ok := parseInt(args[1])
		v.Amount, v.Malformed = n, !ok
	}
	return v
}

// parseOperateDoors reads "operate_door [<choice> <door>...]", choice 1
// opening the doors and any other closing them.
func parseOperateDoors(args []string) OperateDoors {
	if len(args) == 0 {
		return OperateDoors{Page: true}
	}
	choice, ok := parseInt(args[0])
	if !ok {
		return OperateDoors{Malformed: true}
	}
	ids, malformed := parseDoorIDs(args[1:])
	return OperateDoors{Open: choice == 1, DoorIDs: ids, Malformed: malformed}
}

// parseTaxRate reads "tax_adjust <rate>", 0 when it names none.
func parseTaxRate(args []string) TaxRate {
	if len(args) == 0 {
		return TaxRate{}
	}
	n, ok := parseInt(args[0])
	return TaxRate{Percent: n, Malformed: !ok}
}

// parseManorPage reads "manor 0", the manor page, and "manor 4 <n>", its
// help page n; any other choice names no.htm.
func parseManorPage(args []string) ManorPage {
	choice, ok := parseInt(word(args, 0))
	switch {
	case !ok, choice == 4 && len(args) < 2:
		return ManorPage{Malformed: true}
	case choice == 0:
		return ManorPage{File: "manor/manor.htm"}
	case choice == 4:
		return ManorPage{File: "manor/manor_help00" + args[1] + ".htm"}
	}
	return ManorPage{File: "no.htm"}
}

// parseSiegeHour reads "siege_time_set 1 <hour>", which chooses hour; any
// other choice chooses none.
func parseSiegeHour(args []string) SiegeHour {
	choice, ok := parseInt(word(args, 0))
	if !ok {
		return SiegeHour{Malformed: true}
	}
	if choice != 1 {
		return SiegeHour{}
	}
	hour, ok := parseInt(word(args, 1))
	return SiegeHour{Chosen: true, Hour: hour, Malformed: !ok}
}

// parseDoorUpgradePage reads "doors_update [<gate> <type>]".
func parseDoorUpgradePage(args []string) DoorUpgradePage {
	return DoorUpgradePage{Gate: word(args, 0), Type: word(args, 1), Malformed: len(args) == 1}
}

// parseDoorUpgrade reads the "<gate> <type> <ratio>" of a gate upgrade.
func parseDoorUpgrade(args []string) DoorUpgradeOffer {
	gateType, typeOK := parseNumber(word(args, 1))
	ratio, ratioOK := parseNumber(word(args, 2))
	return DoorUpgradeOffer{Gate: word(args, 0), Type: gateType, Ratio: ratio, Malformed: !typeOK || !ratioOK}
}

// parseTrapUpgrade reads the "<trap> <level>" of a trap upgrade.
func parseTrapUpgrade(args []string) TrapUpgradeOffer {
	level, ok := parseNumber(word(args, 1))
	return TrapUpgradeOffer{Trap: word(args, 0), Level: level, Malformed: !ok}
}
