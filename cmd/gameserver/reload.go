package main

import (
	"context"
	"path/filepath"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/multisell"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/model/travel"
	"github.com/rs/zerolog"
)

// provideDataReloads builds the //reload and //respawnall hooks: each reads
// the same files the boot read and returns what they hold now; the game
// client link puts it in force.
func provideDataReloads(paths app.Paths, cfg app.ServerConfig, data *app.Data, spawnStore *gamesql.SpawnStore, gameplay app.GameplayConfig, log zerolog.Logger) network.DataReloads {
	xmlRoot := filepath.Join(paths.DataRoot, "data", "xml")
	return network.DataReloads{
		Admin: func() (*admin.Data, error) {
			return gamexml.LoadAdminData(xmlRoot)
		},
		Config: func() (network.PlayerConfig, error) {
			return reloadPlayerConfig(paths, data, log)
		},
		BoatRoutes: func() ([]route.BoatItinerary, error) {
			return loadBoatRoutes(paths)
		},
		BuyLists: func() (*buylist.Table, error) {
			return sharedxml.LoadBuyLists(filepath.Join(xmlRoot, "buyLists.xml"), data.Items)
		},
		// A crest read fails only on an unreadable crest directory: a bad
		// crest file is skipped, as at boot.
		Crests: func(dir string) (*datacache.Crests, error) {
			return app.LoadCrestDir(dir, log)
		},
		CursedWeapons: func() (*entity.CursedWeaponTable, error) {
			return gamexml.LoadCursedWeapons(filepath.Join(xmlRoot, "cursedWeapons.xml"), data.Skills)
		},
		Doors: func() (*door.Table, error) {
			return gamexml.LoadDoors(filepath.Join(xmlRoot, "doors.xml"), log)
		},
		HTML: func() (*datacache.HTML, error) {
			return app.NewHTMLCache(paths, log)
		},
		Items: func() (*item.Table, error) {
			return gamexml.LoadItemTemplates(filepath.Join(xmlRoot, "items"), log)
		},
		Multisells: func() (*multisell.Table, error) {
			return sharedxml.LoadMultiSellLists(filepath.Join(xmlRoot, "multisell"), data.Items)
		},
		NPCs: func() (*npc.Table, error) {
			return gamexml.LoadNPCTemplates(filepath.Join(xmlRoot, "npcs"), data.Items, data.Skills, log)
		},
		Skills: func() (*skill.Table, error) {
			return gamexml.LoadSkillDefinitions(filepath.Join(xmlRoot, "skills"), log)
		},
		WalkerRoutes: func() (route.WalkerRoutes, []route.WalkerKey, error) {
			return gamexml.LoadWalkerRoutes(filepath.Join(xmlRoot, "walkerRoutes.xml"))
		},
		Teleports: func() (travel.TeleportTable, travel.InstantTable, error) {
			teleports, err := sharedxml.LoadTeleports(filepath.Join(xmlRoot, "teleports.xml"))
			if err != nil {
				return nil, nil, err
			}
			instants, err := sharedxml.LoadInstantTeleports(filepath.Join(xmlRoot, "instantTeleports.xml"))
			if err != nil {
				return nil, nil, err
			}
			return teleports, instants, nil
		},
		// The save failing is logged and the load goes on.
		SpawnList: func(ctx context.Context, current *manager.Spawns) (*manager.Spawns, error) {
			if err := current.FlushRowWrites(ctx); err != nil {
				log.Warn().Err(err).Msg("wait for the spawn row writes before the spawn list reload")
			}
			if err := current.Save(ctx, spawnStore); err != nil {
				log.Warn().Err(err).Msg("save spawn data before the spawn list reload")
			}
			return manager.LoadSpawns(ctx, filepath.Join(xmlRoot, "spawnlist"), spawnStore, log, gameplay.SpawnMultiplier)
		},
		Zones: func() (*zone.Index, error) {
			fresh, err := gamexml.LoadZones(filepath.Join(xmlRoot, "zones"))
			if err != nil {
				return nil, err
			}
			applyTownCombatRule(fresh, cfg.TownCombatRule)
			return fresh, nil
		},
	}
}

// reloadPlayerConfig reads the server, hexid, players, NPC, geoengine and
// events properties files anew, failing as boot would on a file or value it cannot
// read, and returns the player settings read from them.
//
// Only the player settings take the reloaded values, each group put in force
// whole: the rules of the characters and summons already in the world, the
// regeneration multipliers the characters, summons, NPCs and doors read, the
// kill reward settings (drop and XP/SP rates, auto-loot, party XP, the party
// range and the multiple item drop rule, shared by the kill rewards, party
// loot, NPC hate randomization, the scripts and item creation), the event
// settings the event quests read (the Four Sepulchers party size and the
// Dimensional Rift settings), the quest drop and reward rates the scripts
// read, the PvP flag times (a flag already running keeps its deadline), the
// MaxBuffsAmount and MaxDriftRange every NPC reads, those already spawned
// included, and ShowNpcLevel (an NpcInfo already sent keeps its title).
//
// These keep their boot value, read once into what the boot built from
// them:
//   - the listener and login server addresses, the login registration
//     (server id, hexid, status flags), the database and the client cipher:
//     the connections and the registration are made with them at boot;
//   - the geodata and the town combat rule the zones were set up with,
//     which //reload zone reapplies as booted;
//   - the calendar systems: the siege, Olympiad, hero, Seven Signs,
//     festival, manor (RateDropManor included), lottery, derby, wedding and
//     fishing championship settings. Each schedules its cycle at boot, and a
//     change in the middle of one could leave the schedule and the stored
//     state disagreeing;
//   - the rest of the long tail, each read when its service or system is
//     built and rarely changed on a running server: AllowCursedWeapons,
//     AllowBoat, DeleteCharAfterDays, NoSpawns (the spawn passes, //respawnall
//     included, keep the boot value), the ground item settings, the pet
//     settings, the spellbook needs, StoreSkillCooltime and
//     CancelLesserEffect, the wyvern ride settings (copied into each game
//     client link when it is built), the NPC AI switches, see range and
//     timings, the
//     random walk rate, the path fail count, the raid multipliers, the boss
//     wait times, the raid curse (characters included), the NPC and summon
//     crests (ShowNpcCrest, ShowSummonCrest), free teleport, the merchant
//     and augmentation settings, the chat settings, the GM audit and item
//     logs, the clan, scheme buffer, community board, petition and class
//     master settings, and the spawn multiplier and spawn events
//     (//respawnall reads the spawn list with the boot multiplier).
func reloadPlayerConfig(paths app.Paths, data *app.Data, log zerolog.Logger) (network.PlayerConfig, error) {
	serverProps, err := loadGameServerProperties(paths, log)
	if err != nil {
		return network.PlayerConfig{}, err
	}
	hexProps, err := loadHexIDProperties(paths, log)
	if err != nil {
		return network.PlayerConfig{}, err
	}
	cfg, err := gameServerConfigFromProperties(paths, serverProps, hexProps.Props)
	if err != nil {
		return network.PlayerConfig{}, err
	}
	gameplay, err := loadGameplayConfig(paths, log)
	if err != nil {
		return network.PlayerConfig{}, err
	}
	pvpOptions, err := loadPvPFlagOptions(paths, log)
	if err != nil {
		return network.PlayerConfig{}, err
	}
	rewards, err := loadKillRewardSettings(paths, serverProps, log)
	if err != nil {
		return network.PlayerConfig{}, err
	}
	events, err := loadEventRules(paths, log)
	if err != nil {
		return network.PlayerConfig{}, err
	}
	rates, err := loadQuestRates(serverProps)
	if err != nil {
		return network.PlayerConfig{}, err
	}
	settings := app.LinkPlayerConfig(cfg, gameplay, pvpOptions)
	settings.KillRewards = &rewards
	settings.Events = &events
	settings.QuestRates = &rates
	pvpTimes := pvpOptions.Times()
	settings.PvPFlagTimes = &pvpTimes
	limits := app.NpcLimits(gameplay)
	settings.NPCLimits = &limits
	return settings, nil
}
