package admin

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
)

// eventLevel is a lower game master tier: the shipped level 5, which the
// tiered table gives the commands the access hierarchy guards.
const eventLevel = 5

// tieredAdminData is the shipped tables with //set, //ban, //jail, //kick and
// //debug open from eventLevel, and admin_set_access at setAccess when it is
// positive; without it //set access falls back to admin_set.
func tieredAdminData(t *testing.T, setAccess int) *admin.Data {
	t.Helper()
	shipped := shippedAdminData(t)
	var levels []admin.AccessLevel
	for level := -1; level <= masterLevel; level++ {
		if shipped.DefinesLevel(level) {
			levels = append(levels, shipped.Resolve(level))
		}
	}
	commands := shipped.Commands()
	for i := range commands {
		switch commands[i].Name {
		case "admin_set", "admin_ban", "admin_jail", "admin_kick", "admin_debug":
			commands[i].AccessLevel = eventLevel
		case "admin_set_access":
			t.Fatal("the shipped table lists admin_set_access; the fallback is no longer pinned against it")
		}
	}
	if setAccess > 0 {
		commands = append(commands, admin.Command{Name: "admin_set_access", AccessLevel: setAccess})
	}
	data, err := admin.NewData(levels, commands)
	if err != nil {
		t.Fatalf("tiered admin data: %v", err)
	}
	return data
}

// TestAdminHierarchySetAccess pins the owner ruling of #5155 on //set access,
// which the shipped table leaves to admin_set: a game master grants no level
// above its own, to itself or to another, and changes no online or offline
// character above its own level; equal and lower levels keep working.
func TestAdminHierarchySetAccess(t *testing.T) {
	t.Parallel()
	srv, gmID := bootAdmin(t, eventLevel, gameservertest.WithAdmin(tieredAdminData(t, 0)))
	gm := srv.Client
	enterWorld(t, gm)
	higher, higherID := addPlayer(t, srv, "player2", "Higher", adminLevel)
	addPlayer(t, srv, "player3", "Equal", eventLevel)
	addPlayer(t, srv, "player4", "Lower", userLevel)
	boss := srv.SeedCharacterFor(t, "bossacct", "Boss", 1, 0)
	setAccessLevel(t, srv, boss.ID, masterLevel)
	peer := srv.SeedCharacterFor(t, "peeracct", "Peer", 1, 0)
	setAccessLevel(t, srv, peer.ID, eventLevel)
	drain(t, gm)
	drain(t, higher)

	const above = "You can't grant an access level above your own (5)."
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access 6"))), above)
	storedAccessLevel(t, srv, gmID, eventLevel)
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access Lower 6"))), above)
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access Peer 8"))), above)
	storedAccessLevel(t, srv, peer.ID, eventLevel)

	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access Higher 0"))), "Higher's access level is higher than yours.")
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access Boss 0"))), "Boss's access level is higher than yours.")
	storedAccessLevel(t, srv, boss.ID, masterLevel)
	// The selected player is the target of the one-argument form.
	exchange(t, gm, encodeAction(higherID))
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access 0"))), "Higher's access level is higher than yours.")
	// Higher kept its level and its session.
	assertListedGM(t, exchange(t, higher, encodeGmList()), "Higher")

	// Equal and lower levels, online and offline, still change.
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access Equal 0"))), "Equal's access level is now set to 0.")
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access Lower 5"))), "Lower's access level is now set to 5.")
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access Peer 3"))), "Peer's access level is now set to 3.")
	storedAccessLevel(t, srv, peer.ID, 3)
}

// TestAdminHierarchySetAccessOwnWord pins the command word //set access
// answers to (#5155): with admin_set_access above admin_set, a game master
// with only admin_set still sets other fields but not access, and one with
// admin_set_access sets it.
func TestAdminHierarchySetAccessOwnWord(t *testing.T) {
	t.Parallel()
	srv, gmID := bootAdmin(t, eventLevel, gameservertest.WithAdmin(tieredAdminData(t, adminLevel)),
		gameservertest.WithHTMLPages(shippedAdminPages(t, "charinfo.htm")))
	gm := srv.Client
	enterWorld(t, gm)
	head, _ := addPlayer(t, srv, "player2", "Head", adminLevel)
	_, lowerID := addPlayer(t, srv, "player3", "Lower", userLevel)
	drain(t, gm)
	drain(t, head)

	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set karma 0"))), "You successfully set Admin's karma to 0.")
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access Lower 1"))), "You don't have the access right to use this command.")
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("set access 1"))), "You don't have the access right to use this command.")
	storedAccessLevel(t, srv, gmID, eventLevel)
	storedAccessLevel(t, srv, lowerID, userLevel)

	// The character page's admin_set link, set to access, is refused with
	// a clicked link's own answer.
	exchange(t, gm, encodeBuildCmd("debug Lower"))
	assertTexts(t, messages(exchange(t, gm, clientwire.Bypass("admin_set access 1"))), "You don't have the access rights to use this command.")
	storedAccessLevel(t, srv, gmID, eventLevel)

	assertTexts(t, messages(exchange(t, head, encodeBuildCmd("set access Lower 1"))), "Lower's access level is now set to 1.")
}

// TestAdminHierarchyRank pins how the access hierarchy of #5155 ranks an
// online character: //kick all passes over every player ranked above the
// game master, not only game masters, and a game master inside a //gmoff
// window is still ranked at the level the window gives back.
func TestAdminHierarchyRank(t *testing.T) {
	t.Parallel()
	srv, _ := bootAdmin(t, eventLevel, gameservertest.WithAdmin(tieredAdminData(t, 0)))
	gm := srv.Client
	enterWorld(t, gm)
	head, _ := addPlayer(t, srv, "player2", "Head", eventLevel+1)
	off, offID := addPlayer(t, srv, "player3", "Off", adminLevel)
	lower, _ := addPlayer(t, srv, "player4", "Lower", userLevel)
	drain(t, gm)
	drain(t, head)
	drain(t, off)

	assertTexts(t, messages(exchange(t, off, encodeBuildCmd("gmoff 5"))), "You no longer have GM status, but will be rehabilitated after 5 minutes.")
	drain(t, gm)
	for _, line := range []string{"ban player Off", "jail Off", "kick Off", "set access Off 0"} {
		assertTexts(t, messages(exchange(t, gm, encodeBuildCmd(line))), "Off's access level is higher than yours.")
	}
	if level, _ := storedPunishment(t, srv, offID); level != 0 {
		t.Fatalf("Off's stored punishment = %d, want none", level)
	}
	storedAccessLevel(t, srv, offID, adminLevel)

	// Head (no game master, above gm) and Off (user level for now, ranked
	// above gm) stay; Lower and gm itself, neither a game master, go.
	gm.Send(encodeBuildCmd("kick all"))
	expectKicked(t, gm)
	expectKicked(t, lower)
	exchange(t, head, encodeGmList())
	exchange(t, off, encodeGmList())
}

// TestAdminHierarchyPunish pins the owner ruling of #5155 on //ban, //jail
// and //kick: a character above the game master's level, online or not, or
// an account holding one, is refused and keeps its level, punishment and
// session; equal and lower levels are still punished.
func TestAdminHierarchyPunish(t *testing.T) {
	t.Parallel()
	srv, _ := bootAdmin(t, eventLevel, gameservertest.WithAdmin(tieredAdminData(t, 0)))
	gm := srv.Client
	enterWorld(t, gm)
	higher, higherID := addPlayer(t, srv, "player2", "Higher", adminLevel)
	equal, _ := addPlayer(t, srv, "player3", "Equal", eventLevel)
	lower, _ := addPlayer(t, srv, "player4", "Lower", userLevel)
	boss := srv.SeedCharacterFor(t, "bossacct", "Boss", 1, 0)
	setAccessLevel(t, srv, boss.ID, masterLevel)
	peer := srv.SeedCharacterFor(t, "peeracct", "Peer", 1, 0)
	setAccessLevel(t, srv, peer.ID, eventLevel)
	seedAccount(t, srv, "peeracct")
	drain(t, gm)
	drain(t, higher)

	const refused = "Higher's access level is higher than yours."
	for _, line := range []string{"ban player Higher", "ban chat Higher", "ban account Higher", "jail Higher", "kick Higher"} {
		assertTexts(t, messages(exchange(t, gm, encodeBuildCmd(line))), refused)
	}
	exchange(t, gm, encodeAction(higherID))
	for _, line := range []string{"ban player", "ban account", "jail", "kick Nobody"} {
		assertTexts(t, messages(exchange(t, gm, encodeBuildCmd(line))), refused)
	}
	assertListedGM(t, exchange(t, higher, encodeGmList()), "Higher")
	if level, _ := storedPunishment(t, srv, higherID); level != 0 {
		t.Fatalf("Higher's stored punishment = %d, want none", level)
	}
	storedAccessLevel(t, srv, higherID, adminLevel)

	for _, line := range []string{"ban player Boss", "ban chat Boss", "jail Boss"} {
		assertTexts(t, messages(exchange(t, gm, encodeBuildCmd(line))), "Boss's access level is higher than yours.")
	}
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("ban account bossacct"))), "Account bossacct holds a character whose access level is higher than yours.")
	storedAccessLevel(t, srv, boss.ID, masterLevel)
	if level, _ := storedPunishment(t, srv, boss.ID); level != 0 {
		t.Fatalf("Boss's stored punishment = %d, want none", level)
	}

	// Equal and lower levels are still punished.
	exchange(t, gm, encodeBuildCmd("kick Equal"))
	expectKicked(t, equal)
	exchange(t, gm, encodeBuildCmd("ban player Lower"))
	expectKicked(t, lower)
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("ban player Peer"))), "Peer now has an access level of -1.")
	storedAccessLevel(t, srv, peer.ID, -1)
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("ban account peeracct"))), "Ban request sent for account peeracct."+mayBeRefused)
}

// assertListedGM requires frames to be a /gmlist answer naming name: the
// player asking is still connected.
func assertListedGM(t *testing.T, frames [][]byte, name string) {
	t.Helper()
	var names []string
	for _, f := range frames {
		if systemMessageID(f) == serverpackets.SystemMessageGMS1 {
			_, text := systemText(t, f)
			names = append(names, text)
		}
	}
	if !slices.Contains(names, name) {
		t.Fatalf("/gmlist names = %q, want %q among them", names, name)
	}
}
