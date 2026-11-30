package network

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/buylist"
)

// reloadRegistry holds every reload //reload and //respawnall run, by the
// word naming it: each reads its table anew through its DataReloads hook
// and installs what it read in place of the table in force, under its own
// lock where two of its reloads must not interleave. A table its hook
// cannot read stays as it was. A word with no hook, or whose table the link
// does not hold, has no reload (errNoReloadHook).
type reloadRegistry map[string]reload

// reload is one reload of the registry. run reads and installs on the
// caller's goroutine, bounding its database work by ctx. runThen, set in
// place of run, reads on the game master gm's connection goroutine and
// installs on gm's queue; unless it fails, it runs then on gm's queue once
// the table is in force, which may be after it returns.
type reload struct {
	run     func(ctx context.Context) error
	runThen func(gm *livePlayer, then func()) error
}

// spawnListReload names the reload of the spawn list, which //respawnall
// runs and no //reload type names.
const spawnListReload = "spawnlist"

// errNoReloadHook answers a //reload type whose table has no reload hook.
var errNoReloadHook = errors.New("no reload hook")

// reloadBuyListsTimeout bounds the stock rows read of //reload buylist.
const reloadBuyListsTimeout = 30 * time.Second

// reload runs r's run, errNoReloadHook without one.
func (r reload) reload(ctx context.Context) error {
	if r.run == nil {
		return errNoReloadHook
	}
	return r.run(ctx)
}

// install reads a table with read and, unless that fails, puts it in force
// with put. Without read, or when the link holds no table to put it in
// (held unset), there is nothing to reload.
func install[T any](read func() (T, error), held bool, put func(T)) error {
	if read == nil || !held {
		return errNoReloadHook
	}
	fresh, err := read()
	if err != nil {
		return err
	}
	put(fresh)
	return nil
}

// newReloadRegistry builds the link's reloads over the hooks h: the one
// place every reloaded table is put in force. Each reload looks its table
// up when it runs.
func (l *GameClientLink) newReloadRegistry(h DataReloads) reloadRegistry {
	// configMu puts one config reload in force at a time, so the settings
	// and the rules and switches built from them come from one reload.
	// zoneMu runs one zone reload at a time.
	var configMu, zoneMu sync.Mutex
	return reloadRegistry{
		"admin": {run: func(context.Context) error {
			return install(h.Admin, l.admin != nil, l.admin.Replace)
		}},
		"announcement": {run: func(context.Context) error { return l.announcements.Load() }},
		"boat":         {runThen: func(gm *livePlayer, then func()) error { return l.reloadBoats(h.BoatRoutes, gm, then) }},
		"buylist":      {run: func(ctx context.Context) error { return l.reloadBuyLists(ctx, h.BuyLists) }},
		"config": {run: func(context.Context) error {
			if h.Config == nil {
				return errNoReloadHook
			}
			settings, err := h.Config()
			if err != nil {
				return err
			}
			configMu.Lock()
			defer configMu.Unlock()
			l.applyPlayerConfig(&settings)
			return nil
		}},
		"crest": {run: func(context.Context) error {
			if h.Crests == nil || l.crests == nil {
				return errNoReloadHook
			}
			return l.crests.Reload(h.Crests)
		}},
		"cw": {run: func(context.Context) error {
			if l.cursed == nil {
				// Cursed weapons are disabled: there is nothing to reload.
				return nil
			}
			return install(h.CursedWeapons, true, l.replaceCursedWeapons)
		}},
		"door": {run: func(context.Context) error {
			if h.Doors == nil || l.doors == nil {
				return errNoReloadHook
			}
			doors, err := h.Doors()
			if err != nil {
				return err
			}
			return l.doors.ReloadDoors(doors)
		}},
		"htm": {run: func(context.Context) error {
			return install(h.HTML, l.html != nil, l.html.Replace)
		}},
		"item": {run: func(context.Context) error {
			return install(h.Items, l.itemTemplates != nil, l.itemTemplates.Replace)
		}},
		"multisell": {run: func(context.Context) error {
			return install(h.Multisells, l.multisells != nil, l.multisells.Replace)
		}},
		// The scripts' bindings are keyed by NPC id, so the new templates
		// keep them.
		"npc": {run: func(context.Context) error {
			return install(h.NPCs, l.npcs != nil, l.npcs.Replace)
		}},
		"npcwalker": {run: func(context.Context) error {
			_, walker := l.walkerRoutes()
			if h.WalkerRoutes == nil || walker == nil {
				return errNoReloadHook
			}
			routes, loaded, err := h.WalkerRoutes()
			if err != nil {
				return err
			}
			walker.SetRoutes(routes, loaded)
			return nil
		}},
		// Scripts are built once, at boot, and their registry never
		// changes: the type reloads nothing.
		"script": {run: func(context.Context) error { return nil }},
		"skill": {run: func(context.Context) error {
			if l.skills == nil {
				return errNoReloadHook
			}
			return install(h.Skills, true, l.skills.Table().Replace)
		}},
		"teleport": {run: func(context.Context) error {
			if h.Teleports == nil {
				return errNoReloadHook
			}
			teleports, instants, err := h.Teleports()
			if err != nil {
				return err
			}
			l.gatekeeper.SetTables(teleports, instants)
			return nil
		}},
		"zone": {run: func(ctx context.Context) error {
			if h.Zones == nil || l.zones == nil {
				return errNoReloadHook
			}
			zoneMu.Lock()
			defer zoneMu.Unlock()
			next, err := h.Zones()
			if err != nil {
				return err
			}
			return l.replaceZones(ctx, next)
		}},
		spawnListReload: {run: func(ctx context.Context) error {
			npcs := l.npcSpawns.Load()
			if h.SpawnList == nil || npcs == nil {
				return errNoReloadHook
			}
			readCtx, cancel := context.WithTimeout(ctx, respawnAllTimeout)
			defer cancel()
			fresh, err := h.SpawnList(readCtx, npcs.Spawns())
			if err != nil {
				return err
			}
			npcs.RespawnAll(fresh)
			return nil
		}},
	}
}

// reloadBuyLists reads the buylists with read and hands them to the
// merchant, which rebuilds their limited stock from the saved rows.
func (l *GameClientLink) reloadBuyLists(ctx context.Context, read func() (*buylist.Table, error)) error {
	if read == nil || l.merchant == nil {
		return errNoReloadHook
	}
	lists, err := read()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, reloadBuyListsTimeout)
	defer cancel()
	return l.merchant.Reload(ctx, lists)
}
