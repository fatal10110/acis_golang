package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network"
)

// linkConfigFields are the fields of network.GameClientLinkConfig.
//
// The test harness replaces the whole configuration production builds
// (app.NewGameClientLinkConfig) with one built from its options
// (gameservertest's bootLink.config). It does not patch production's: that
// mapping computes values Boot must not get (a cipher-less flow, the nil NPC
// table without WithNPCs, the ID allocator that scans the database), and
// reaching it would build what Boot swaps out. A field added to the
// configuration therefore reaches production only, unless Boot's mapping
// gets a matching line, so this list fails until someone has decided the
// field for both.
var linkConfigFields = []string{
	"Flow", "Belongings", "Combat", "Summoning", "Enchanting", "LoginLink", "Roster", "Subclasses", "Recipes", "Merchant",
	"Multisells", "Templates", "ItemTemplates", "HTML", "Crests", "Skills", "Spellbooks", "SkillTrees", "CursedWeapons",
	"CursedRuntime", "World", "NPCs", "Doors", "Geo", "GeoBugs", "Zones", "IDs", "Fences", "Effects", "Positions", "GameClock",
	"SevenSigns", "Festival", "SignsPriest", "Water", "ShadowItems", "Persist", "ItemWrites", "PersistWait", "CharacterSaves",
	"Olympiad", "Heroes", "RaidPoints", "Queues", "Restarts", "ClanHallData", "CastleData", "Observers", "Levels", "Admin",
	"PlayerConfig", "DisableRaidCurse", "ShowNPCCrest", "ShowSummonCrest", "Wyvern", "Teleports", "InstantTeleports",
	"FreeTeleport", "TeleportClock", "Log", "Now", "ReadIdleTimeout", "TradeClock", "Relations", "Characters", "AccessLevels",
	"CharacterEdits", "Punishments", "Petitions", "CraftRoll", "OlympiadDraw", "Fish", "FishingRoll", "Augmentations",
	"AugmentationChances", "AugmentRoll", "Manor", "Macros", "Bookmarks", "Recommendations", "Quests", "Scripts", "Journals",
	"Memos", "GMAudit", "ItemLog", "Chat", "Clans", "Castles", "CastleManor", "Sieges", "Board", "Mailbox", "Forums",
	"Favorites", "ShowServerNews", "Announcements", "ClassMaster", "SchemeBuffer", "Wedding", "Lottery", "ClanHallFunctions",
	"ClanHalls", "FishingChampionship", "Derby", "Boats", "Reloads", "KillRewards", "Events", "QuestRates", "BossZones",
	"Shutdown", "LoginStatus",
}

// TestLinkConfigFieldsAreDecidedForBoot fails when network.GameClientLinkConfig
// gains or loses a field. Set a new field in app.NewGameClientLinkConfig and
// in gameservertest's bootLink.config (or leave Boot's zero on purpose, and
// say why there), then list it above (#4709).
func TestLinkConfigFieldsAreDecidedForBoot(t *testing.T) {
	typ := reflect.TypeFor[network.GameClientLinkConfig]()
	var got []string
	for i := range typ.NumField() {
		got = append(got, typ.Field(i).Name)
	}
	slices.Sort(got)
	want := slices.Sorted(slices.Values(linkConfigFields))
	if !slices.Equal(got, want) {
		t.Errorf("network.GameClientLinkConfig fields differ from linkConfigFields:\n  have %s\n  want %s\nmap a new field in app.NewGameClientLinkConfig and gameservertest's bootLink.config, then update linkConfigFields",
			strings.Join(got, " "), strings.Join(want, " "))
	}
}
