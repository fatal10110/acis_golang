package npcs

import (
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
)

// TestChamberlainRefusesEveryRightItLacks pins the refusal of each
// chamberlain command needing a clan right, to a member of the owning clan
// holding none: noprivs.htm and the dispatcher's ActionFailed, and for the
// tax commands the rates page after the refusal.
func TestChamberlainRefusesEveryRightItLacks(t *testing.T) {
	t.Parallel()
	w := bootChamberlain(t, commandSetup{residenceSetup: residenceSetup{rank: 5}})
	w.giveAdena(t, chamberlainAdena)
	for _, command := range []string{
		"banish_foreigner", "banish_foreigner_show", "manage_functions", "products", "list_siege_clans",
		"items 35100", "items", "manage_vault deposit 1", "operate_door", "manor 0",
		"manor_menu_select?ask=3&state=-1&time=0", "siege_change", "siege_time_set 1",
		"manor_certificate", "validate_certificate", "castle_devices", "doors_update 1",
		"doors_choose_upgrade 1 2", "doors_confirm_upgrade 1 2", "traps_update 1",
		"traps_choose_upgrade 1 2", "traps_confirm_upgrade 1 2",
	} {
		assertAnswer(t, w.run(t, command), pageThenFinal, w.f, w.want("noprivs.htm"))
	}
	twoPages := []byte{serverpackets.OpcodeNpcHtmlMessage, serverpackets.OpcodeNpcHtmlMessage, serverpackets.OpcodeActionFailed}
	rates := w.want("tax-member.htm", "%currentTaxRate%", strconv.Itoa(taxCastleTax), "%nextTaxRate%", strconv.Itoa(taxCastleTax), "%objectId%", w.oid())
	for _, command := range []string{"tax_set", "tax_adjust 10"} {
		frames := w.run(t, command)
		assertAnswer(t, frames, twoPages, w.f, w.want("noprivs.htm"))
		assertAnswer(t, frames[1:], pageThenFinal, w.f, rates)
	}
}

// revokeRank has the clan's offline leader take every right from power
// grade rank.
func (w *folkWorld) revokeRank(t *testing.T, rank int) {
	t.Helper()
	leader, err := player.NewCharacter(residenceFounderID, gameservertest.ClassTemplate(), "founder", "Founder", 0, 0, 0, player.SexMale)
	if err != nil {
		t.Fatal(err)
	}
	leader.SetClanID(taxClanID)
	if _, ok := w.srv.Clans.SetRankPrivileges(leader, rank, 0); !ok {
		t.Fatalf("rank %d privileges not revoked", rank)
	}
}

// TestResidenceRightRevokedAfterTheDialogOpened pins that a castle gate
// reads the talker's clan right at the moment of the action: a member whose
// right is revoked after its dialog opened is refused.
func TestResidenceRightRevokedAfterTheDialogOpened(t *testing.T) {
	t.Parallel()
	member := func(priv clan.Privilege) residenceSetup { return residenceSetup{rank: 5, privs: int(priv)} }
	final := []byte{serverpackets.OpcodeActionFailed}

	t.Run("chamberlain products and purchase", func(t *testing.T) {
		t.Parallel()
		products := buylist.NewList(351001, castleChamberlainID, []buylist.Product{{ItemID: certificateID, Price: 10, MaxCount: -1}})
		w := bootChamberlain(t, commandSetup{
			residenceSetup: member(clan.PrivCastleFunctions),
			extra:          []gameservertest.Option{gameservertest.WithBuyLists(products)},
		})
		w.giveAdena(t, chamberlainAdena)
		assertAnswer(t, w.run(t, "products"), pageThenFinal, w.f, w.filledFile(t, "products.htm"))
		w.revokeRank(t, 5)
		// The buy packet of the window already open buys nothing.
		if frames := w.send(t, encodeRequestBuyItem(351001, buyRow{certificateID, 1})); len(frames) != 0 {
			t.Fatalf("purchase after the revocation = % x, want nothing", opcodes(frames))
		}
		if got := w.held(t, certificateID); got != 0 {
			t.Fatalf("certificates bought = %d, want 0", got)
		}
		assertAnswer(t, w.run(t, "items 35100"), pageThenFinal, w.f, w.want("noprivs.htm"))
	})

	t.Run("castle doorman", func(t *testing.T) {
		t.Parallel()
		w := bootResidenceCommands(t, commandSetup{residenceSetup: member(clan.PrivCastleEntryExit), gates: true})
		f := w.spawnKeeper(t, "CastleDoorman", castleDoormanID, 30)
		assertGates(t, w.command(t, f, "open_doors "+strconv.Itoa(castleGateA)), []int32{castleGateA}, true, true)
		w.revokeRank(t, 5)
		assertGates(t, w.command(t, f, "close_doors "+strconv.Itoa(castleGateA)), nil, false, true)
	})

	t.Run("castle blacksmith", func(t *testing.T) {
		t.Parallel()
		w := bootResidenceCommands(t, commandSetup{residenceSetup: member(clan.PrivCastleManor)})
		f := w.spawnKeeper(t, "CastleBlacksmith", castleBlacksmithID, 30)
		assertAnswer(t, w.command(t, f, "Chat 1"), pageThenFinal, f,
			filled("castleblacksmith/castleblacksmith-1.htm", f, "%npcname%", "Keeper", "%castleid%", strconv.Itoa(taxCastleID)))
		w.revokeRank(t, 5)
		assertAnswer(t, w.command(t, f, "Chat 1"), final, f, "")
	})

	t.Run("mercenary manager", func(t *testing.T) {
		t.Parallel()
		w := bootResidenceCommands(t, commandSetup{
			residenceSetup: member(clan.PrivCastleMercenary), period: sevensigns.SealValidation,
			extra: []gameservertest.Option{gameservertest.WithItemTemplates(merchantItems()), gameservertest.WithBuyLists(mercenaryList())},
		})
		f := w.spawnKeeper(t, "MercenaryManagerNpc", castleMercenaryID, 30)
		assertAnswer(t, w.command(t, f, "back"), pageThenFinal, f, filled("mercmanager/mseller001.htm", f))
		w.revokeRank(t, 5)
		assertAnswer(t, w.command(t, f, "hire 1"), final, f, "")
	})
}
