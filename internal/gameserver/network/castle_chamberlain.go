package network

import (
	"strconv"
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc/dialog"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/residence"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
	"github.com/fatal10110/acis_golang/shared/commons/textfmt"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// The chamberlain dialog's pages, and what its certificate sale and crown
// hand over.
const (
	chamberlainPages = "data/html/chamberlain/"
	// certificateBundle certificates of approval sell together,
	// at certificatePrice adena each.
	certificateBundle = 10
	certificatePrice  = 1000
	lordCrownItemID   = 6841
	// castleBanishOffset is the random offset of a player thrown out of a
	// castle's grounds.
	castleBanishOffset = 20
	// chamberlainDateLayout is how the siege date reads on the chamberlain's
	// pages.
	chamberlainDateLayout = "Mon Jan 02 15:04:05 MST 2006"
)

// chamberlainDialog is one command of the castle chamberlain dialog: the
// talker live, of standing at the castle c that f serves, seeing r.
type chamberlainDialog struct {
	l        *GameClientLink
	live     *livePlayer
	f        *npc.Folk
	c        *castle.Castle
	r        dialog.ResidenceTalk
	standing dialog.ChamberlainStanding
}

// chamberlainBypass runs cmd, one of the castle chamberlain dialog's own
// commands, for live, of standing, at f. A command needing a clan
// privilege live lacks opens the refusal page alone, and a malformed one
// stops the handling past that gate. It reports false when the command
// aborted, so that nothing more is sent.
func (l *GameClientLink) chamberlainBypass(live *livePlayer, f *npc.Folk, cmd dialog.ChamberlainCommand, standing dialog.ChamberlainStanding) bool {
	c, _ := l.npcResidence(f.Instance)
	if c == nil {
		return false
	}
	d := chamberlainDialog{l: l, live: live, f: f, c: c, r: l.residenceTalk(live, f), standing: standing}
	switch cmd := cmd.(type) {
	case dialog.ChamberlainPage:
		if d.allowed(cmd.Need) {
			d.sendFile(cmd.File)
		}
	case dialog.BanishForeigners:
		if d.allowed(clan.PrivCastleDismiss) {
			l.banishFromCastleGrounds(c)
			d.sendFile("banishafter.htm")
		}
	case dialog.SiegeClans:
		if d.allowed(clan.PrivCastleSiege) {
			live.SendFrame(l.frameSiegeInfo(live, c))
		}
	case dialog.CastleReport:
		d.receiveReport()
	case dialog.ProductList:
		return d.items(cmd)
	case dialog.Vault:
		return d.manageVault(cmd)
	case dialog.OperateDoors:
		return d.operateDoor(cmd)
	case dialog.TaxPage:
		d.taxSet()
	case dialog.TaxRate:
		return d.taxAdjust(cmd)
	case dialog.ManorPage:
		return d.manor(cmd)
	case dialog.ManorWindow:
		if d.allowed(clan.PrivCastleManor) {
			l.chamberlainManorWindows(live, d.r, cmd.Menu)
		}
	case dialog.SiegeDate:
		d.siegeChange()
	case dialog.SiegeHour:
		return d.siegeTimeSet(cmd)
	case dialog.GiveCrown:
		d.giveCrown()
	case dialog.Certificates:
		d.certificates(cmd.Buy)
	case dialog.DoorUpgradePage:
		return d.doorsUpdate(cmd)
	case dialog.DoorUpgradeOffer:
		return d.doorsChooseUpgrade(cmd)
	case dialog.DoorUpgradeOrder:
		return d.doorsConfirmUpgrade(cmd)
	case dialog.TrapUpgradePage:
		d.trapsUpdate(cmd.Trap)
	case dialog.TrapUpgradeOffer:
		return d.trapsChooseUpgrade(cmd)
	case dialog.TrapUpgradeOrder:
		return d.trapsConfirmUpgrade(cmd)
	}
	return true
}

// allowed reports whether the talker holds privilege p, opening the
// refusal page when it does not.
func (d chamberlainDialog) allowed(p clan.Privilege) bool {
	if d.r.Holds(p) {
		return true
	}
	d.l.sendFilePage(d.live, d.f.ObjectID(), chamberlainPages+"noprivs.htm", d.l.setPage(chamberlainPages+"noprivs.htm"), 0)
	return false
}

// sendFile opens the chamberlain page file naming the NPC, its template
// and the castle's siege date.
func (d chamberlainDialog) sendFile(file string) {
	d.send(file, "%npcId%", strconv.Itoa(d.f.NpcID()), "%time%", time.UnixMilli(d.c.SiegeDate()).Format(chamberlainDateLayout))
}

// send opens the chamberlain page file, %objectId% naming the NPC, then
// pairs filled in order.
func (d chamberlainDialog) send(file string, pairs ...string) {
	page := fillPage(d.l.setPage(chamberlainPages+file), "%objectId%", objID(d.f))
	d.l.sendFilePage(d.live, d.f.ObjectID(), chamberlainPages+file, fillPage(page, pairs...), 0)
}

// sendRaw opens the chamberlain page file with only pairs filled.
func (d chamberlainDialog) sendRaw(file string, pairs ...string) {
	d.l.sendFilePage(d.live, d.f.ObjectID(), chamberlainPages+file, fillPage(d.l.setPage(chamberlainPages+file), pairs...), 0)
}

// parseInt reads s as a decimal int32.
func parseInt(s string) (int, bool) {
	n, err := strconv.ParseInt(s, 10, 32)
	return int(n), err == nil
}

// receiveReport opens the castle report to the lord: the owning clan, its
// leader, the castle, the Seven Signs period and each seal's owner. Another
// member gets the refusal page.
func (d chamberlainDialog) receiveReport() {
	if d.standing == dialog.StandingMember {
		d.sendFile("noprivs.htm")
		return
	}
	var period sevensigns.Period
	var seals [3]sevensigns.Cabal
	if d.l.sevenSigns != nil {
		period, seals = d.l.sevenSigns.CurrentPeriod(), d.l.sevenSigns.SealOwners()
	}
	d.send("report.htm",
		"%clanname%", d.r.OwnerName, "%clanleadername%", d.r.OwnerLeader, "%castlename%", d.c.Name,
		"%ss_event%", period.Name(),
		"%ss_avarice%", sealHolder(seals[0]), "%ss_gnosis%", sealHolder(seals[1]), "%ss_strife%", sealHolder(seals[2]))
}

// sealHolder is how the castle report names a seal's owner.
func sealHolder(c sevensigns.Cabal) string {
	switch c {
	case sevensigns.Dawn:
		return "Lords of Dawn"
	case sevensigns.Dusk:
		return "Revolutionaries of Dusk"
	case sevensigns.NoCabal:
	}
	return "Not in Possession"
}

// items opens the castle's product buy window "items <n>" names: buylist
// <n>1. A command naming no list answers nothing.
func (d chamberlainDialog) items(cmd dialog.ProductList) bool {
	switch {
	case !d.allowed(clan.PrivCastleFunctions):
	case cmd.Malformed:
		return false
	case cmd.ListID != 0:
		d.l.showBuyWindow(d.live, d.f, cmd.ListID)
	}
	return true
}

// manageVault answers "manage_vault [deposit|withdraw] <amount>", alone
// among the castle's purchases: a deposit
// the treasury takes below the int32 maximum moves the talker's adena in, a
// withdrawal the treasury covers moves it out, and one it does not cover
// opens vault-no.htm instead of the vault page. Both pages show the
// treasury, the tax revenue, the seed income and the amount asked.
func (d chamberlainDialog) manageVault(cmd dialog.Vault) bool {
	if !d.allowed(clan.PrivCastleTaxes) {
		return true
	}
	if cmd.Malformed {
		return false
	}
	file := "vault.htm"
	if cmd.Amount > 0 {
		switch cmd.Move {
		case dialog.VaultDeposit:
			d.c.Deposit(cmd.Amount, d.pay)
		case dialog.VaultWithdraw:
			enough, paid := d.c.Withdraw(cmd.Amount)
			if !enough {
				file = "vault-no.htm"
			} else if paid {
				d.live.AddRewardItem(item.AdenaID, cmd.Amount, false, d.l.nextObjectID)
			}
		case dialog.VaultShow:
		}
	}
	d.send(file,
		"%tax_income%", textfmt.FormatNumber(d.c.Treasury()),
		"%tax_income_reserved%", textfmt.FormatNumber(d.c.TaxRevenue()),
		"%seed_income%", textfmt.FormatNumber(d.c.SeedIncome()),
		"%withdraw_amount%", textfmt.FormatNumber(int64(cmd.Amount)))
	return true
}

// operateDoor answers "operate_door": the castle's door page <npcId>-d.htm,
// or, with "1" or "0" and door ids, each of those gates of the castle
// opened or closed in turn, then the page saying so. An id that does not
// parse stops the handling once the gates before it are done.
func (d chamberlainDialog) operateDoor(cmd dialog.OperateDoors) bool {
	if !d.allowed(clan.PrivCastleEntryExit) {
		return true
	}
	if cmd.Page {
		d.send(strconv.Itoa(d.f.NpcID()) + "-d.htm")
		return true
	}
	for _, id := range cmd.DoorIDs {
		if d.live.ClanID() == d.c.OwnerID() {
			d.l.setGateOfID(d.c.Gates, id, cmd.Open)
		}
	}
	if cmd.Malformed {
		return false
	}
	if cmd.Open {
		d.send("doors-open.htm")
	} else {
		d.send("doors-close.htm")
	}
	return true
}

// taxSet opens the tax page: tax-leader.htm, with the limit the Seal of
// Strife allows, to a talker allowed to set the taxes; tax-member.htm after
// the refusal page to anyone else. Both show the rate in force and the
// next one.
func (d chamberlainDialog) taxSet() {
	if !d.taxesAllowed() {
		return
	}
	d.sendRaw("tax-leader.htm", "%currentTaxRate%", strconv.Itoa(d.c.CurrentTaxPercent()), "%nextTaxRate%", strconv.Itoa(d.c.NextTaxPercent()),
		"%objectId%", objID(d.f), "%taxLimit%", strconv.Itoa(sevensigns.CastleTaxCap(d.r.StrifeOwner)))
}

// taxesAllowed reports whether the talker may set the taxes. When it may
// not, it opens the refusal page and then tax-member.htm with the rate in
// force and the next one.
func (d chamberlainDialog) taxesAllowed() bool {
	if d.allowed(clan.PrivCastleTaxes) {
		return true
	}
	d.sendRaw("tax-member.htm", "%currentTaxRate%", strconv.Itoa(d.c.CurrentTaxPercent()), "%nextTaxRate%", strconv.Itoa(d.c.NextTaxPercent()),
		"%objectId%", objID(d.f))
	return false
}

// taxAdjust answers "tax_adjust <rate>", 0 when it names none. A talker not
// allowed to set the taxes gets the tax_set refusal whatever the rate. For
// anyone else, a rate from 0 to the limit the Seal of Strife allows becomes
// the next tax rate, stored, with tax-after.htm; any other opens
// tax-toohigh.htm.
func (d chamberlainDialog) taxAdjust(cmd dialog.TaxRate) bool {
	if !d.taxesAllowed() {
		return true
	}
	if cmd.Malformed {
		return false
	}
	limit := sevensigns.CastleTaxCap(d.r.StrifeOwner)
	if cmd.Percent < 0 || cmd.Percent > limit {
		d.sendRaw("tax-toohigh.htm", "%objectId%", objID(d.f), "%taxLimit%", strconv.Itoa(limit))
		return true
	}
	d.c.SetNextTaxPercent(cmd.Percent, true)
	d.sendRaw("tax-after.htm", "%nextTaxRate%", strconv.Itoa(d.c.NextTaxPercent()), "%objectId%", objID(d.f))
	return true
}

// manor answers "manor 0" with the manor page and "manor 4 <n>" with its
// help page n; any other choice opens no.htm. While the manor is off, every
// choice opens the generic page.
func (d chamberlainDialog) manor(cmd dialog.ManorPage) bool {
	if !d.allowed(clan.PrivCastleManor) {
		return true
	}
	path := "data/html/npcdefault.htm"
	if d.l.chatRules().AllowManor {
		if cmd.Malformed {
			return false
		}
		path = chamberlainPages + cmd.File
	}
	d.l.sendFilePage(d.live, d.f.ObjectID(), path, fillPage(d.l.setPage(path), "%objectId%", objID(d.f)), 0)
	return true
}

// siegeChange opens the siege date page: siegetime1.htm once the
// registrations have ended, a day before the siege; siegetime2.htm once
// the date is closed to change; siegetime3.htm otherwise.
func (d chamberlainDialog) siegeChange() {
	if !d.allowed(clan.PrivCastleSiege) {
		return
	}
	if page := d.siegeDateClosedPage(); page != "" {
		d.sendFile(page)
		return
	}
	d.sendFile("siegetime3.htm")
}

// siegeDateClosedPage is the page refusing a siege date change:
// siegetime1.htm once the registrations have ended, a day before the
// siege; siegetime2.htm once the date is closed to change; "" while the
// date is open to change.
func (d chamberlainDialog) siegeDateClosedPage() string {
	switch d.l.sieges.DateState(d.c) {
	case siege.DateRegistrationsEnded:
		return "siegetime1.htm"
	case siege.DateClosed:
		return "siegetime2.htm"
	}
	return ""
}

// siegeTimeSet answers "siege_time_set 1 <hour>", which moves the siege to
// 12 hours past hour, closing the date to change, and the siege's calendar
// steps on from the new date, with siegetime8.htm; hour 6, which keeps the
// default, and any other "siege_time_set <choice>" open siegetime6.htm,
// the hour choice. The choice is never kept: each command carries its own
// hour, so no talker, castle owner or later cycle inherits another's
// (#5114). A date closed to change refuses the command with the page
// siege_change answers with, so a choice page kept open moves nothing
// once the window has passed (#5114).
func (d chamberlainDialog) siegeTimeSet(cmd dialog.SiegeHour) bool {
	if !d.allowed(clan.PrivCastleSiege) {
		return true
	}
	if cmd.Malformed {
		return false
	}
	hour := siege.HourKept
	if cmd.Chosen {
		hour = cmd.Hour
	}
	if page := d.siegeDateClosedPage(); page != "" {
		d.sendFile(page)
		return true
	}
	if hour == siege.HourKept {
		d.sendFile("siegetime6.htm")
		return true
	}
	// Another talker may have closed the date since the check above.
	if !d.l.sieges.SetHourChoice(d.c, hour) {
		d.sendFile("siegetime2.htm")
		return true
	}
	d.sendFile("siegetime8.htm")
	return true
}

// giveCrown hands the lord the Lord's Crown it does not hold yet, with
// gavecrown.htm naming it and the castle, or hascrown.htm when it holds
// one; another member gets the refusal page.
func (d chamberlainDialog) giveCrown() {
	if d.standing != dialog.StandingLord {
		d.l.sendFilePage(d.live, d.f.ObjectID(), chamberlainPages+"noprivs.htm", d.l.setPage(chamberlainPages+"noprivs.htm"), 0)
		return
	}
	if inv := d.live.Inventory(); inv != nil && inv.HasItem(lordCrownItemID) {
		d.l.sendFilePage(d.live, d.f.ObjectID(), chamberlainPages+"hascrown.htm", d.l.setPage(chamberlainPages+"hascrown.htm"), 0)
		return
	}
	d.live.AddCreatedItem(lordCrownItemID, 1, d.l.nextObjectID)
	d.sendRaw("gavecrown.htm", "%CharName%", d.live.CharacterName(), "%FeudName%", d.c.Name)
}

// certificates answers manor_certificate, the certificate sale page, and,
// with buy set, validate_certificate, which sells a bundle: during the seal
// validation period, to a talker not of the dusk, while the castle has
// certificates left. The sale takes the bundle's adena, opening
// not-enough-adena.htm to a talker short of it, and hands the bundle over;
// sell-dawn-ticket.htm then shows what is left.
func (d chamberlainDialog) certificates(buy bool) {
	if !d.allowed(clan.PrivCastleFunctions) {
		return
	}
	file, left := "not-dawn-or-event.htm", 0
	switch {
	case !d.r.SealValidation, d.l.sevenSigns != nil && d.l.sevenSigns.PlayerCabal(d.live.ObjectID()) == sevensigns.Dusk:
	case !buy:
		file, left = "sell-dawn-ticket.htm", d.c.LeftCertificates()
		if left == 0 {
			file = "not-enough-ticket.htm"
		}
	default:
		var out castle.PurchaseOutcome
		out, left = d.c.BuyCertificates(certificateBundle, certificateBundle*certificatePrice, d.pay)
		switch out {
		case castle.PurchaseNoneLeft:
			file = "not-enough-ticket.htm"
		case castle.PurchaseShortOfAdena:
			file = "not-enough-adena.htm"
		default:
			d.live.AddCreatedItem(sevensigns.CertificateOfApprovalID, certificateBundle, d.l.nextObjectID)
			file = "sell-dawn-ticket.htm"
		}
	}
	pairs := []string{"%objectId%", objID(d.f)}
	if file == "sell-dawn-ticket.htm" {
		pairs = append([]string{"%left%", strconv.Itoa(left), "%bundle%", strconv.Itoa(certificateBundle), "%price%", strconv.Itoa(certificatePrice)}, pairs...)
	}
	d.sendRaw(file, pairs...)
}

// pay takes adena from the talker for a castle purchase, reporting false
// when it holds less.
func (d chamberlainDialog) pay(adena int) bool { return reduceAdena(d.live, adena) }

// doorsUpdate opens the gate upgrade page <npcId>-gu.htm, or with a gate
// and its type doors-update.htm naming both.
func (d chamberlainDialog) doorsUpdate(cmd dialog.DoorUpgradePage) bool {
	if !d.allowed(clan.PrivCastleSetFuncs) {
		return true
	}
	if cmd.Malformed {
		return false
	}
	if cmd.Gate == "" {
		d.send(strconv.Itoa(d.f.NpcID()) + "-gu.htm")
		return true
	}
	d.sendRaw("doors-update.htm", "%id%", cmd.Gate, "%type%", cmd.Type, "%objectId%", objID(d.f))
	return true
}

// doorsChooseUpgrade answers "doors_choose_upgrade <gate> <type> <ratio>"
// with doors-confirm.htm naming them and the upgrade's price; a type that
// is not the gate's (see gateOfClass) answers nothing.
func (d chamberlainDialog) doorsChooseUpgrade(cmd dialog.DoorUpgradeOffer) bool {
	if !d.allowed(clan.PrivCastleSetFuncs) {
		return true
	}
	if cmd.Malformed {
		return false
	}
	if !d.gateOfClass(cmd.Gate, cmd.Type.Value) {
		return true
	}
	price := castle.DoorUpgradeCost(cmd.Type.Value, cmd.Ratio.Value, d.r.StrifeOwner)
	d.send("doors-confirm.htm", "%id%", cmd.Gate, "%level%", cmd.Ratio.Text, "%type%", cmd.Type.Text, "%price%", strconv.Itoa(price))
	return true
}

// doorsConfirmUpgrade answers "doors_confirm_upgrade <gate> <type>
// <ratio>": an unpriced upgrade, a door that is not one of the castle's
// gates, or a type that is not the gate's (see gateOfClass), answers
// nothing; a gate already at that ratio or above opens
// doors-already-updated.htm naming its ratio in percent; a talker short of
// the price not-enough-adena.htm; otherwise the price is paid, the gate
// upgraded and stored, and doors-success.htm opens.
func (d chamberlainDialog) doorsConfirmUpgrade(cmd dialog.DoorUpgradeOrder) bool {
	if !d.allowed(clan.PrivCastleSetFuncs) {
		return true
	}
	if cmd.Malformed {
		return false
	}
	price := castle.DoorUpgradeCost(cmd.Type.Value, cmd.Ratio.Value, d.r.StrifeOwner)
	if price == 0 {
		return true
	}
	if cmd.BadGate {
		return false
	}
	if !d.gateOfClass(cmd.Gate, cmd.Type.Value) {
		return true
	}
	switch out, current := d.c.BuyGateUpgrade(cmd.GateID, cmd.Ratio.Value, price, d.pay); out {
	case castle.PurchaseAlreadyUpgraded:
		d.send("doors-already-updated.htm", "%level%", strconv.Itoa(current*100))
	case castle.PurchaseShortOfAdena:
		d.send("not-enough-adena.htm")
	case castle.PurchaseDone:
		d.send("doors-success.htm")
	}
	return true
}

// gateOfClass reports whether gateType is the price class of gate on this
// NPC's gate upgrade page <npcId>-gu.htm, the class its link to the gate
// carries. The class a command names is checked against it, so a command
// typed by hand cannot price a gate in a cheaper class (#5148); a gate the
// page does not list has no class.
func (d chamberlainDialog) gateOfClass(gate string, gateType int) bool {
	page, ok := d.l.html.Get(chamberlainPages + strconv.Itoa(d.f.NpcID()) + "-gu.htm")
	if !ok {
		return false
	}
	link := "doors_update " + gate + " "
	i := strings.Index(page, link)
	if i < 0 {
		return false
	}
	class := page[i+len(link):]
	if end := strings.IndexFunc(class, func(r rune) bool { return r < '0' || r > '9' }); end >= 0 {
		class = class[:end]
	}
	n, ok := parseInt(class)
	return ok && n == gateType
}

// trapsUpdate opens the trap upgrade page <npcId>-tu.htm, or with a trap
// traps-update.htm naming it, traps-update1.htm at Aden.
func (d chamberlainDialog) trapsUpdate(trap string) {
	if !d.allowed(clan.PrivCastleSetFuncs) {
		return
	}
	if trap == "" {
		d.send(strconv.Itoa(d.f.NpcID()) + "-tu.htm")
		return
	}
	file := "traps-update.htm"
	if strings.EqualFold(d.c.Name, "aden") {
		file = "traps-update1.htm"
	}
	d.sendRaw(file, "%trapIndex%", trap, "%objectId%", objID(d.f))
}

// trapsChooseUpgrade answers "traps_choose_upgrade <trap> <level>" with
// traps-confirm.htm naming them and the upgrade's price.
func (d chamberlainDialog) trapsChooseUpgrade(cmd dialog.TrapUpgradeOffer) bool {
	if !d.allowed(clan.PrivCastleSetFuncs) {
		return true
	}
	if cmd.Malformed {
		return false
	}
	price := castle.TrapUpgradeCost(cmd.Level.Value, d.r.StrifeOwner)
	d.send("traps-confirm.htm", "%trapIndex%", cmd.Trap, "%level%", cmd.Level.Text, "%price%", strconv.Itoa(price))
	return true
}

// trapsConfirmUpgrade answers "traps_confirm_upgrade <trap> <level>": an
// unpriced level answers nothing and a trap naming no control tower stops
// the handling; a trap already at that level or above opens
// traps-already-updated.htm naming its level; a talker short of the price
// not-enough-adena.htm; otherwise the price is paid, the trap upgraded and
// stored, and traps-success.htm opens.
func (d chamberlainDialog) trapsConfirmUpgrade(cmd dialog.TrapUpgradeOrder) bool {
	if !d.allowed(clan.PrivCastleSetFuncs) {
		return true
	}
	if cmd.Malformed {
		return false
	}
	price := castle.TrapUpgradeCost(cmd.Level.Value, d.r.StrifeOwner)
	if price == 0 {
		return true
	}
	if cmd.BadTrap {
		return false
	}
	switch out, current := d.c.BuyTrapUpgrade(cmd.TrapID, cmd.Level.Value, price, d.pay); out {
	case castle.PurchaseUnknown:
		return false
	case castle.PurchaseAlreadyUpgraded:
		d.send("traps-already-updated.htm", "%level%", strconv.Itoa(current))
	case castle.PurchaseShortOfAdena:
		d.send("not-enough-adena.htm")
	case castle.PurchaseDone:
		d.send("traps-success.htm")
	}
	return true
}

// banishFromCastleGrounds throws every player who is not a member of the
// clan owning c out of its grounds: the castle zones naming it.
func (l *GameClientLink) banishFromCastleGrounds(c *castle.Castle) {
	if l.zones == nil {
		return
	}
	owner := c.OwnerID()
	for _, grounds := range zone.OfKind[*zone.Castle](l.zones) {
		if grounds.ResidenceID == c.ID {
			grounds.BanishForeigners(owner)
		}
	}
}

// banishFromCastle teleports a, a player thrown out of castle castleID's
// grounds, to a random banish point of the castle, within
// castleBanishOffset. The teleport runs on the player's own queue, after
// the zone lock the banishment ran under is released. A castle without a
// banish point leaves the player where it is.
func (l *GameClientLink) banishFromCastle(castleID int, a zone.Actor) {
	za, ok := a.(*playerZones)
	if !ok {
		return
	}
	c, ok := l.castles.Get(castleID)
	if !ok {
		return
	}
	spawns := c.Spawns[residence.SpawnBanish]
	if len(spawns) == 0 {
		l.log.Warn().Int("castle_id", castleID).Msg("castle: no banish point to throw a player out to")
		return
	}
	dest := spawns[rnd.Get(len(spawns))]
	live := za.live
	postLive(live, func() { l.teleportLivePlayer(live, dest, castleBanishOffset) })
}
