package main

import (
	"maps"
	"slices"
	"testing"

	"github.com/rs/zerolog"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// bootOverrides are the types the test harness supplies in place of the
// production provider: its seams. Boot also decorates shared values without
// replacing their providers: the game clock and the effect context's night
// source (gameservertest's clockSeams); the timed tasks' and services'
// clocks, the id source, the roster's character store, the skill
// persistence, the item flusher, the walkers' paths and the executor
// (taskSeams); the restorer, the Olympiad calendar, the hero store, the
// lottery, championship and manor options, the race runners and the scheme
// buffer (socialSeams); the Seven Signs and festival timers, the NPCs'
// geodata and skills and the spawn_data table (populationSeams); and, in
// gameservertest's bootLink, the quest journal store (the faults and the
// record of writes), the script environment (the skills, random source,
// item ids, zones and engine clock the suites set), the game client link's
// whole configuration (built from Boot's options in place of production's
// mapping, filling its stand-ins), the NPC population's host (its own
// rewards, AI, decay, makers and no start), the login side's host, and the
// siege, castle manor, lottery, fishing championship and derby services,
// which are not built unless their option asks for them.
var bootOverrides = map[string]string{
	"*sql.DB":            "the pooled test database, behind any WithDBFault wrap",
	"zerolog.Logger":     "the test's log: WithLog, the captured log, or none",
	"app.Paths":          "empty: Boot reads no config file",
	"app.ServerConfig":   "built from Boot's options",
	"app.GameplayConfig": "built from Boot's options",
	"*app.Data":          "Boot's fixture tables",

	"task.PvPFlagOptions":    "the default flag durations",
	"task.GroundItemOptions": "built from Boot's options",

	"app.SocialConfig":     "built from Boot's options",
	"*cache.Crests":        "WithCrests' cache, or an empty one",
	"*skill.BufferTable":   "none: the scheme buffer's buffs come with WithSchemeBuffer",
	"xml.AnnouncementFile": "WithAnnouncements' content in a temporary file",

	"*spawn.Table":             "WithNpcSpawns' makers, or none",
	"app.BoatRoutes":           "WithBoats' itineraries",
	"manager.KillRewardConfig": "built from Boot's options",
	"pet.Config":               "the shipped settings",
	"skill.BookPolicy":         "WithSpellbooks' policy, or none",
	"festival.Config":          "WithFestival's settings, or the shipped ones",
	"signspriest.Config":       "the shipped settings",

	"*cache.HTML":       "WithHTMLPages' pages and the tutorial page",
	"app.ScriptSources": "WithScripts' list and catalog, or none",
	"script.EventRules": "WithEventRules' settings, or the shipped ones",
	"script.Rates":      "WithScriptRates' rates, or the shipped ones",
	"app.LinkHost":      "the login link Boot dials and the shutdown wired over it; the audit, item and chat logs stay off (bootLink's host seam)",
}

// notShared are the types the production graph still provides from
// cmd/gameserver. Each slice of #4709 moves some into internal/gameserver/app
// and deletes them here.
var notShared = []string{
	"*config.Properties",
	"*main.clientBans",
	"*main.loginLinkState",
	"*main.serverSession",
	"*network.LoginStatus",
	"*shutdown.Countdown",
	"main.chatLogger",
	"main.gmAuditLogger",
	"main.hexIDProperties",
	"main.itemLogger",
	"network.DataReloads",
}

// TestBootBuildsFromTheProductionGraph fails when the graph the test harness
// boots from and the production graph diverge (#4709): every type Boot's
// graph provides comes from the production constructor, unless it is a
// listed seam, and every type production provides is in Boot's graph,
// unless it is listed as not shared yet.
func TestBootBuildsFromTheProductionGraph(t *testing.T) {
	prod := providedTypes(t, gameServerProviders(app.Paths{})...)
	boot := providedTypes(t, gameservertest.BootGraph(nil, zerolog.Nop(), gameservertest.Roots{}))

	for _, typ := range sortedKeys(boot) {
		prodCtor, inProd := prod[typ]
		_, seam := bootOverrides[typ]
		switch {
		case !inProd:
			t.Errorf("Boot's graph provides %s, which the production graph does not", typ)
		case seam:
		case boot[typ] != prodCtor:
			t.Errorf("Boot's graph provides %s through %s, production through %s; add an override to bootOverrides only for a test seam", typ, boot[typ], prodCtor)
		}
	}
	for _, typ := range sortedKeys(prod) {
		if _, ok := boot[typ]; !ok && !slices.Contains(notShared, typ) {
			t.Errorf("production provides %s, which Boot's graph lacks; provide it from internal/gameserver/app", typ)
		}
	}
	for _, typ := range notShared {
		if _, ok := prod[typ]; !ok {
			t.Errorf("notShared lists %s, which production no longer provides", typ)
		}
		if _, ok := boot[typ]; ok {
			t.Errorf("notShared lists %s, which Boot's graph provides now", typ)
		}
	}
	for typ := range bootOverrides {
		if _, ok := boot[typ]; !ok {
			t.Errorf("bootOverrides lists %s, which Boot's graph does not provide", typ)
		}
	}
}

// providedTypes returns, for each type the provider options opts provide,
// the name of its constructor. opts hold no invokes, so no constructor runs.
func providedTypes(t *testing.T, opts ...fx.Option) map[string]string {
	t.Helper()
	log := provideLog{}
	opts = append(slices.Clip(opts), fx.WithLogger(func() fxevent.Logger { return log }))
	if err := fx.New(opts...).Err(); err != nil {
		t.Fatalf("build graph: %v", err)
	}
	return log
}

// provideLog records the constructor of each provided type, by type name.
type provideLog map[string]string

func (l provideLog) LogEvent(e fxevent.Event) {
	switch e := e.(type) {
	case *fxevent.Provided:
		for _, name := range e.OutputTypeNames {
			l[name] = e.ConstructorName
		}
	case *fxevent.Supplied:
		l[e.TypeName] = "fx.Supply"
	}
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
