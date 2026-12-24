package main

import (
	"log/slog"
	"path/filepath"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/geoconfig"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/geodata"
	"github.com/fatal10110/acis_golang/shared/geo/pathfind"
	"github.com/rs/zerolog"
)

type loadedGeodata struct {
	Engine        *engine.Engine
	Finder        *pathfind.Finder
	Bugs          *engine.BugLog
	Dir           string
	Type          geodata.GeoType
	EngineOptions engine.Options
	Pathfind      pathfind.Options
}

// loadGameData reads every datapack table the game server needs, in a fixed
// order, failing boot at the first table that does not load. Once every
// table is loaded it logs one line counting the diagnostics each loader
// logged.
func loadGameData(paths app.Paths, files app.ConfigFiles, cfg app.ServerConfig, log zerolog.Logger) (*app.Data, error) {
	xmlRoot := filepath.Join(paths.DataRoot, "data", "xml")
	d := &app.Data{}
	diag := newLoadDiagnostics(log)
	if err := loadCharacterData(d, xmlRoot, cfg, diag); err != nil {
		return nil, err
	}
	if err := loadWorldData(d, xmlRoot, cfg, diag); err != nil {
		return nil, err
	}
	if err := loadEconomyData(d, xmlRoot, diag); err != nil {
		return nil, err
	}
	geo, err := loadGeodata(paths, files, diag.logger("geodata"))
	if err != nil {
		return nil, err
	}
	d.Geo, d.Finder, d.GeoBugs = geo.Engine, geo.Finder, geo.Bugs
	log.Info().Str("geodata_dir", geo.Dir).Str("geodata_type", string(geo.Type)).Int("npc_templates", d.NPCs.Len()).Int("skills", d.Skills.Len()).Int("hennas", d.Hennas.Len()).Int("heal_sps", d.HealSps.Count()).Int("recipes", d.Recipes.Len()).Int("buylists", d.BuyLists.Len()).Int("multisells", d.Multisells.Count()).Int("augmentation_skills", d.Augmentations.SkillCount()).Int("augmentation_stats", d.Augmentations.StatCount()).Int("armor_sets", d.ArmorSets.Len()).Int("fish", d.Fish.Len()).Int("teleports", d.Teleports.Count()).Int("instant_teleports", d.InstantTeleports.Count()).Msg("game data loaded")
	diag.logSummary()
	return d, nil
}

// loadCharacterData reads the player, item and skill tables.
func loadCharacterData(d *app.Data, xmlRoot string, cfg app.ServerConfig, diag *loadDiagnostics) error {
	var err error
	if d.Players, err = gamexml.LoadPlayerTemplates(filepath.Join(xmlRoot, "classes")); err != nil {
		return err
	}
	if d.Levels, err = gamexml.LoadPlayerLevels(filepath.Join(xmlRoot, "playerLevels.xml")); err != nil {
		return err
	}
	if d.Items, err = gamexml.LoadItemTemplates(filepath.Join(xmlRoot, "items"), diag.logger("items")); err != nil {
		return err
	}
	if d.Skills, err = gamexml.LoadSkillDefinitions(filepath.Join(xmlRoot, "skills"), diag.logger("skills")); err != nil {
		return err
	}
	if d.Trees, err = gamexml.LoadSkillTrees(filepath.Join(xmlRoot, "skillstrees")); err != nil {
		return err
	}
	if d.Spellbooks, err = gamexml.LoadSpellbooks(filepath.Join(xmlRoot, "spellbooks.xml")); err != nil {
		return err
	}
	if cfg.AllowCursedWeapons {
		if d.CursedWeapons, err = gamexml.LoadCursedWeapons(filepath.Join(xmlRoot, "cursedWeapons.xml"), d.Skills); err != nil {
			return err
		}
	}
	return nil
}

// loadWorldData reads the zones, NPCs, doors, teleports and other world
// placement tables; it needs the item and skill tables.
func loadWorldData(d *app.Data, xmlRoot string, cfg app.ServerConfig, diag *loadDiagnostics) error {
	var err error
	if d.Zones, err = gamexml.LoadZones(filepath.Join(xmlRoot, "zones")); err != nil {
		return err
	}
	applyTownCombatRule(d.Zones, cfg.TownCombatRule)
	if d.Routes, d.RoutesLoaded, err = gamexml.LoadWalkerRoutes(filepath.Join(xmlRoot, "walkerRoutes.xml")); err != nil {
		return err
	}
	if d.NPCs, err = gamexml.LoadNPCTemplates(filepath.Join(xmlRoot, "npcs"), d.Items, d.Skills, diag.logger("npcs")); err != nil {
		return err
	}
	if d.SummonItems, err = gamexml.LoadSummonItems(filepath.Join(xmlRoot, "summonItems.xml")); err != nil {
		return err
	}
	if d.SoulCrystals, err = gamexml.LoadSoulCrystalData(filepath.Join(xmlRoot, "soulCrystals.xml")); err != nil {
		return err
	}
	if d.NewbieBuffs, err = gamexml.LoadNewbieBuffs(filepath.Join(xmlRoot, "newbieBuffs.xml")); err != nil {
		return err
	}
	if d.Doors, err = gamexml.LoadDoors(filepath.Join(xmlRoot, "doors.xml"), diag.logger("doors")); err != nil {
		return err
	}
	if d.Statics, err = gamexml.LoadStaticObjects(filepath.Join(xmlRoot, "staticObjects.xml")); err != nil {
		return err
	}
	if d.Restarts, err = gamexml.LoadRestartPoints(filepath.Join(xmlRoot, "restartPointAreas.xml")); err != nil {
		return err
	}
	if d.Teleports, err = sharedxml.LoadTeleports(filepath.Join(xmlRoot, "teleports.xml")); err != nil {
		return err
	}
	if d.InstantTeleports, err = sharedxml.LoadInstantTeleports(filepath.Join(xmlRoot, "instantTeleports.xml")); err != nil {
		return err
	}
	if d.Admin, err = gamexml.LoadAdminData(xmlRoot); err != nil {
		return err
	}
	return nil
}

// loadEconomyData reads the crafting, trade, residence and manor tables;
// it needs the item table.
func loadEconomyData(d *app.Data, xmlRoot string, diag *loadDiagnostics) error {
	var err error
	if d.Hennas, err = sharedxml.LoadHennas(filepath.Join(xmlRoot, "hennas.xml")); err != nil {
		return err
	}
	if d.HealSps, err = gamexml.LoadHealSps(filepath.Join(xmlRoot, "healSps.xml")); err != nil {
		return err
	}
	if d.Recipes, err = sharedxml.LoadRecipes(filepath.Join(xmlRoot, "recipes.xml")); err != nil {
		return err
	}
	if d.BuyLists, err = sharedxml.LoadBuyLists(filepath.Join(xmlRoot, "buyLists.xml"), d.Items); err != nil {
		return err
	}
	if d.Multisells, err = sharedxml.LoadMultiSellLists(filepath.Join(xmlRoot, "multisell"), d.Items); err != nil {
		return err
	}
	if d.Augmentations, err = gamexml.LoadAugmentations(filepath.Join(xmlRoot, "augmentation")); err != nil {
		return err
	}
	if d.ArmorSets, err = gamexml.LoadArmorSets(filepath.Join(xmlRoot, "armorSets.xml")); err != nil {
		return err
	}
	if d.Fish, err = gamexml.LoadFish(filepath.Join(xmlRoot, "fish.xml")); err != nil {
		return err
	}
	if d.ClanHalls, err = gamexml.LoadClanHalls(filepath.Join(xmlRoot, "clanHalls.xml")); err != nil {
		return err
	}
	if d.ClanHallDecos, err = gamexml.LoadClanHallDeco(filepath.Join(xmlRoot, "clanHallDeco.xml")); err != nil {
		return err
	}
	if d.Castles, err = gamexml.LoadCastles(filepath.Join(xmlRoot, "castles.xml")); err != nil {
		return err
	}
	if d.Manors, d.ManorAreas, err = loadManor(xmlRoot, d.Items, diag.logger("manor")); err != nil {
		return err
	}
	if d.Observers, err = gamexml.LoadObserverGroups(filepath.Join(xmlRoot, "observerGroups.xml")); err != nil {
		return err
	}
	return nil
}

func applyTownCombatRule(index *zone.Index, rule int) {
	for _, town := range zone.OfKind[*zone.Town](index) {
		town.CombatRule = rule
	}
}

// loadGeodata loads exactly the region files geoengine.properties lists by
// their "X_Y" keys; unlisted tiles stay null-block. A listed region that
// fails to load fails boot: the server does not run on partial geodata.
// With a cache path the regions are served from that packed cache file. The
// config warnings go to log, which counts them among the geodata's.
func loadGeodata(paths app.Paths, files app.ConfigFiles, log zerolog.Logger) (*loadedGeodata, error) {
	props := files.GeoEngine.WithLogger(log)
	engineOptions, err := geoconfig.EngineOptions(props)
	if err != nil {
		return nil, err
	}
	pathOptions, err := geoconfig.PathfindOptions(props)
	if err != nil {
		return nil, err
	}

	geo := &loadedGeodata{
		Dir:           geodata.ResolveDir(paths.DataRoot, props.String("GeoDataPath", "")),
		Type:          geodata.GeoType(props.String("GeoDataType", string(geodata.L2OFF))),
		EngineOptions: engineOptions,
		Pathfind:      pathOptions,
	}
	geoLog := slog.New(zerolog.NewSlogHandler(log))
	if paths.GeoCachePath != "" {
		geo.Engine, err = geodata.LoadRegionsCached(geo.Dir, geo.Type, geoconfig.ListedRegions(props), paths.GeoCachePath, geoLog, geo.EngineOptions)
	} else {
		geo.Engine, err = geodata.LoadRegions(geo.Dir, geo.Type, geoconfig.ListedRegions(props), geoLog, geo.EngineOptions)
	}
	if err != nil {
		return nil, err
	}
	geo.Finder = pathfind.New(geo.Engine, geo.Pathfind)
	// Game masters' bug reports go next to the geodata.
	geo.Bugs = engine.NewBugLog(geo.Dir)
	return geo, nil
}
