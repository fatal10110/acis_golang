package quest

import (
	"maps"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
)

// acceptSite is a quest's accept event, one per shape the accept takes:
// sent through the NPC npc, the quest otherwise in the journal state vars,
// it pays the item pays (0 for none) when it starts the quest.
type acceptSite struct {
	family string
	path   string
	npc    int
	event  string
	vars   []string
	pays   int32
	// pages are the pages the accept answers with besides event's own.
	pages []string
	// fresh tells the normal accept from a new state can be played here
	// too.
	fresh bool
}

var acceptSites = []acceptSite{
	{family: "if", path: "quest.Q001_LettersOfLove", npc: 30048, event: "30048-06.htm", vars: []string{"<state>=COMPLETED"}, pays: 687, fresh: true},
	{family: "switch", path: "quest.Q002_WhatWomenWant", npc: 30223, event: "30223-04.htm", vars: []string{"<state>=COMPLETED"}, pays: 1092, fresh: true},
	{family: "gift", path: "quest.Q233_TestOfTheWarSpirit", npc: 30510, event: "30510-05.htm", vars: []string{"<state>=COMPLETED"}, pays: 7562},
	{family: "repeatable", path: "quest.Q258_BringWolfPelts", npc: 30001, event: "30001-03.htm", vars: []string{"<state>=STARTED", "<cond>=1"}, fresh: true},
	{family: "commander", path: "quest.Q607_ProveYourCourage", npc: 31370, event: "31370-04.htm", vars: []string{"<state>=STARTED", "<cond>=1"}, fresh: true},
	{family: "theft", path: "quest.Q609_MagicalPowerOfWater_Part1", npc: 31371, event: "31371-03.htm", vars: []string{"<state>=STARTED", "<cond>=2", "spawned=1"}, fresh: true},
	{family: "raid list", path: "quest.Q508_AClansReputation", npc: 30868, event: "1", vars: []string{"<state>=STARTED", "<cond>=1", "raid=2"}, pages: []string{"30868-1.htm"}, fresh: true},
	{family: "saga", path: "quest.Q070_SagaOfThePhoenixKnight", npc: 30849, event: "accept", vars: []string{"<state>=COMPLETED"}, pays: 7093, pages: []string{"0-03.htm"}, fresh: true},
	{family: "second start NPC", path: "quest.Q327_RecoverTheFarmland", npc: 30382, event: "30382-03.htm", vars: []string{"<state>=STARTED", "<cond>=3"}, pays: 5012, fresh: true},
	{family: "second start NPC level gate", path: "quest.Q660_AidingTheFloranVillage", npc: 30291, event: "30291-02.htm", vars: []string{"<state>=STARTED", "<cond>=1"}, fresh: true},
	{family: "rift", path: "quest.Q635_InTheDimensionalRift", npc: 31494, event: "dimension_keeper_07.htm", vars: []string{"<state>=COMPLETED"}},
}

// acceptWorld boots the site's quest alone with the journal rows vars (none
// when vars is empty), spawns its NPC and opens its quest window, so the NPC
// is the player's last quest NPC.
func acceptWorld(t *testing.T, site acceptSite, vars []string) *dialogWorld {
	t.Helper()
	quest := strings.TrimPrefix(site.path, "quest.")
	ctor := scenarioScripts[site.path]
	if ctor == nil {
		t.Fatalf("no catalog script %s", site.path)
	}
	links := map[string][]string{site.event: nil}
	for _, file := range site.pages {
		links[file] = nil
	}
	w := bootSeamQuest(t, 76, chatPages(questPages(quest, links), site.npc), func(srv *gameservertest.Server, objID int32) {
		var rows []journalRow
		for _, v := range vars {
			k, x, _ := strings.Cut(v, "=")
			rows = append(rows, journalRow{objID, quest, k, val(x)})
		}
		insertJournal(t, srv.DB, rows...)
	},
		x1Items([]int32{site.pays}),
		gameservertest.WithNPCs(npc.NewTable([]*npc.Template{gameservertest.FolkTemplate("Folk", site.npc)})),
		gameservertest.WithNpcSpawns(nil),
		gameservertest.WithNPCScripts(map[int32]script.NPCKind{int32(site.npc): script.KindFolk},
			[]script.Listing{{Path: site.path}}, script.Catalog{site.path: ctor}),
	)
	w.spawnFolk(t, "npc", site.npc, 0, -40, 0)
	w.talk(t, "npc")
	return w
}

// TestAcceptEventsRefuseOffCreated: an accept event, of each shape, sent on
// a quest no longer in its created state (completed, or in progress for a
// quest that never completes) answers nothing, pays nothing and writes
// nothing: a completed quest stays completed (#5492).
func TestAcceptEventsRefuseOffCreated(t *testing.T) {
	t.Parallel()
	for _, site := range acceptSites {
		t.Run(site.family, func(t *testing.T) {
			t.Parallel()
			quest := strings.TrimPrefix(site.path, "quest.")
			w := acceptWorld(t, site, site.vars)
			before := questRows(t, w.srv, w.player, quest)
			w.offerEvent(t, quest, site.event)
			if got := w.send(t, clientwire.Bypass("Quest "+quest+" "+site.event)); len(got) != 0 {
				t.Fatalf("accept on %v = %q, want nothing", site.vars, got)
			}
			if site.pays != 0 {
				if n := w.srv.PlayerItemCount(t, w.player, site.pays); n != 0 {
					t.Fatalf("%d after the accept = %d, want 0", site.pays, n)
				}
			}
			if after := questRows(t, w.srv, w.player, quest); !maps.Equal(after, before) {
				t.Fatalf("journal after the accept = %v, want %v", after, before)
			}
		})
	}
}

// TestAcceptEventsStartFromCreated: the same accept events, sent on the
// state the quest window creates, still start the quest and pay what the
// accept hands out (#5492).
func TestAcceptEventsStartFromCreated(t *testing.T) {
	t.Parallel()
	for _, site := range acceptSites {
		if !site.fresh {
			continue
		}
		t.Run(site.family, func(t *testing.T) {
			t.Parallel()
			quest := strings.TrimPrefix(site.path, "quest.")
			w := acceptWorld(t, site, nil)
			w.offerEvent(t, quest, site.event)
			if got := w.send(t, clientwire.Bypass("Quest "+quest+" "+site.event)); len(got) == 0 {
				t.Fatal("the accept answered nothing")
			}
			if site.pays != 0 {
				if n := w.srv.PlayerItemCount(t, w.player, site.pays); n != 1 {
					t.Fatalf("%d after the accept = %d, want 1", site.pays, n)
				}
			}
			if got := questRows(t, w.srv, w.player, quest)["<state>"]; got != "STARTED" {
				t.Fatalf("<state> after the accept = %q, want STARTED", got)
			}
		})
	}
}
