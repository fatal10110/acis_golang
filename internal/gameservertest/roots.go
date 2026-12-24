package gameservertest

import (
	"cmp"
	"testing"
	"time"

	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamemanager "github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	petmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/signspriest"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// Roots are the config and data roots Boot supplies to the shared graph in
// place of the config files and datapack production loads them from (#4709):
// the config is built from Boot's options, the data from its fixtures. Boot
// reads its client link and roster settings back from the graph's copy, so
// the graph holds the values the server runs with. A field no Boot option
// sets keeps its zero value until the consumer reading it moves into the
// shared graph and brings its Boot default here.
type Roots struct {
	Config   app.ServerConfig
	Gameplay app.GameplayConfig
	Social   app.SocialConfig
	Data     *app.Data

	// Reloads stand for the //reload and //respawnall hooks, which read the
	// files production reads; WithDataReloads' hooks, or none.
	Reloads network.DataReloads

	PvPFlags    task.PvPFlagOptions
	GroundItems task.GroundItemOptions

	// HTML stands for the datapack pages the link and the scripts read;
	// Scripts, EventRules and QuestRates for scripts.xml with the catalogs,
	// the events properties and the quest rates of server.properties.
	HTML       *datacache.HTML
	Scripts    app.ScriptSources
	EventRules script.EventRules
	QuestRates script.Rates

	// Crests, BufferSkills and Announcements stand for the crest cache and
	// the two datapack files production reads.
	Crests        *datacache.Crests
	BufferSkills  *modelskill.BufferTable
	Announcements gamexml.AnnouncementFile

	// SpawnList and BoatRoutes stand for the spawnlist and boat route
	// files, the rest for the settings production reads from its
	// properties files.
	SpawnList   *spawn.Table
	BoatRoutes  app.BoatRoutes
	KillRewards killreward.Config
	Pet         petmodel.Config
	Spellbooks  modelskill.BookPolicy
	Festival    festival.Config
	SignsPriest signspriest.Config
}

// roots builds the roots from o, with the item, level and class template
// tables Boot resolved its defaults for. Without WithNPCs the NPC table is
// empty, and without WithSkills the skill table holds the two passives the
// default class template grants. Without WithCrests the crest cache is
// empty, and the scheme buffer offers no buff. Without WithNpcSpawns the
// spawn list is empty. Boot adds the announcements file and the doors' data.
func (o *options) roots(t *testing.T, items *item.Table, levels *player.LevelTable, templates *player.TemplateTable) Roots {
	npcs := o.npcs
	if npcs == nil {
		npcs = npc.NewTable(nil)
	}
	gameplay := app.GameplayConfig{
		RespawnRestoreHP:         0.7,
		MaxBuffsAmount:           o.maxBuffsAmount,
		PerfectShieldBlockRate:   5,
		MagicFailures:            o.magicFailures,
		CancelLesserEffect:       o.cancelLesserEffect,
		StoreSkillCooltime:       o.storeSkillCooltime,
		SpawnProtection:          o.spawnProtection,
		SkillEnchantSPBookNeeded: true,
		AutoLearnSkills:          o.autoLearnSkills,
		WeightLimitMultiplier:    o.weightLimitMultiplier,
		RegenMultipliers:         o.regenMultipliers,
		InventorySlots:           o.inventorySlots,
		StorageSlots:             o.storageSlots,
		KarmaPlayerCanTeleport:   o.karmaPlayerCanTeleport,
		KarmaServiceGates: app.KarmaServiceGates{
			CanShop:         o.karmaServiceGates[0],
			CanUseGK:        o.karmaServiceGates[1],
			CanUseWareHouse: o.karmaServiceGates[2],
		},
		KarmaPlayerCanTrade:   o.karmaPlayerCanTrade,
		AllowDelevel:          o.allowDelevel,
		RateKarmaExpLost:      o.rateKarmaExpLost,
		DeathDrop:             o.deathDrop,
		CharacterSelectDelay:  o.characterSelectDelay,
		ServerBypassDelay:     o.serverBypassDelay,
		ManufactureDelay:      o.manufactureDelay,
		CraftingEnabled:       !o.craftingDisabled,
		MultisellDelay:        o.multisellDelay,
		ManorDelay:            o.manorDelay,
		RollDiceDelay:         o.rollDiceDelay,
		SocialDelay:           o.socialDelay,
		DropItemDelay:         o.configKeys.dropItemDelay,
		WarehouseAllowed:      !o.configKeys.warehouseDisabled,
		NoSpawns:              o.configKeys.noSpawns,
		FakeDeathUpProtection: player.DefaultFakeDeathUpProtection,
		ShowSummonCrest:       o.configKeys.showSummonCrest,
		SubclassDelay:         o.subclassDelay,
		SubclassWithoutQuests: o.subclassWithoutQuests,
		BlacksmithUseRecipes:  !o.keepMaintained,
		AllowDiscardItem:      !o.discardItemDisabled,
		MaxGeoPathFailCount:   o.maxGeoPathFailCount,
		FreeTeleport:          o.freeTeleport,
		ShowNPCCrest:          o.showNPCCrest,
		ShowNPCLevel:          o.showNPCLevel,
		MaxDriftRange:         cmp.Or(o.maxDriftRange, npc.DefaultLimits().DriftRange),
		Admin: app.AdminConfig{
			GMStartupInvulnerable: o.gmStartupModes[0],
			GMStartupInvisible:    o.gmStartupModes[1],
			GMStartupBlockAll:     o.gmStartupModes[2],
			GMStartupAutoList:     !o.gmStartupUnlisted,
			GMHeroAura:            o.gmHeroAura,
			DefaultAccessLevel:    o.defaultAccessLevel,
		},
		ClassMaster: o.classMaster,
		Petition:    petition.DefaultConfig(),
		Merchant:    merchant.DefaultConfig(),

		NpcAI:           npc.DefaultAIConfig(),
		RaidMultipliers: npc.DefaultRaidMultipliers(),
		SpawnEvents:     gamemanager.DefaultSpawnEvents(),
	}
	if o.petitionConfig != nil {
		gameplay.Petition = *o.petitionConfig
	}
	if o.merchant.cfg != nil {
		gameplay.Merchant = *o.merchant.cfg
	}
	crests := o.crests
	if crests == nil {
		crests = datacache.NewCrestsIn("")
	}
	var cursed *entity.CursedWeaponTable
	if len(o.cursedWeapons) > 0 {
		cursed = o.cursedWeapons[0]
	}
	if o.respawnRestoreHP != 0 {
		gameplay.RespawnRestoreHP = o.respawnRestoreHP
	}
	if o.configKeys.fakeDeathUpProtection != nil {
		gameplay.FakeDeathUpProtection = *o.configKeys.fakeDeathUpProtection
	}
	if o.freight != nil {
		gameplay.Freight = *o.freight
	}
	festivalConfig := festival.DefaultConfig()
	if o.festivalConfig != nil {
		festivalConfig = *o.festivalConfig
	}
	spawnList := o.npcSpawns
	if spawnList == nil {
		spawnList = &spawn.Table{}
	}
	return Roots{
		SpawnList:   spawnList,
		BoatRoutes:  o.boats,
		KillRewards: killreward.Config{Settings: killreward.NewBook(fixtureKillRewards(o)), PlayerLevels: levels},
		Pet:         petmodel.DefaultConfig(),
		Spellbooks:  o.spellbooks,
		Festival:    festivalConfig,
		SignsPriest: signspriest.DefaultConfig(),
		Config: app.ServerConfig{
			AllowWater:           !o.disallowWater,
			EnableFallingDamage:  !o.disableFallingDamage,
			CharacterDeleteAfter: o.characterDeleteAfter,
		},
		Gameplay: gameplay,
		Social:   o.socialConfig(),
		Crests:   crests,
		Data: &app.Data{
			CursedWeapons:    cursed,
			Castles:          o.castles,
			ClanHalls:        o.clanHalls,
			Manors:           o.manor.Seeds,
			ManorAreas:       o.manor.Areas,
			BuyLists:         buylist.NewTable(o.merchant.lists),
			Items:            items,
			Levels:           levels,
			Trees:            o.trees,
			HealSps:          o.healSps,
			NPCs:             npcs,
			Players:          templates,
			Skills:           modelskill.NewTable([]modelskill.Definition{{ID: 248, Level: 3}, {ID: 294, Level: 1}}),
			SummonItems:      o.summonItems,
			Zones:            o.zones,
			Routes:           o.walkerRoutes,
			Restarts:         o.restarts,
			Teleports:        o.teleports,
			InstantTeleports: o.instantTeleports,
			Admin:            bootAdmin(t, o),
			GeoBugs:          o.geoBugs,
			Hennas:           cmp.Or(o.hennas, HennaTemplates(t)),
			Recipes:          cmp.Or(o.recipes, RecipeTemplates()),
			Multisells:       o.multisells,
			Augmentations:    o.augmentations,
			ArmorSets:        o.armorSets,
			Fish:             o.fish,
			ClanHallDecos:    o.clanHallDecos,
			Observers:        o.observers,
		},
		PvPFlags:    task.DefaultPvPFlagOptions(),
		GroundItems: task.GroundItemOptions{ItemAutoDestroy: time.Hour, PlayerDroppedMultiplier: cmp.Or(o.dropMultiplier, 1)},
	}
}

// bootAdmin is Boot's access-level table: WithAdmin's, or one that defines
// no level and no command.
func bootAdmin(t *testing.T, o *options) *admin.Data {
	t.Helper()
	if o.admin != nil {
		return o.admin
	}
	data, err := admin.NewData(nil, nil)
	if err != nil {
		t.Fatalf("access levels: %v", err)
	}
	return data
}

// bootClassTemplates is Boot's class template table: the default templates,
// with WithClassTemplate's class 0 and WithExtraClassTemplates' classes.
func bootClassTemplates(t *testing.T, o *options) *player.TemplateTable {
	t.Helper()
	class0 := ClassTemplate()
	if o.classTemplate != nil {
		class0 = o.classTemplate
	}
	return templatesWith(t, class0, o.extraClassTemplates...)
}

// bootLevels is Boot's level table: o's, or 85 levels each 1000 exp apart.
func bootLevels(t *testing.T, o *options) *player.LevelTable {
	t.Helper()
	if o.levels != nil {
		return o.levels
	}
	synthetic := make(map[int]player.Level, 85)
	for lvl := 1; lvl <= 85; lvl++ {
		synthetic[lvl] = player.Level{RequiredExpToLevelUp: 1000}
	}
	levels, err := player.NewLevelTable(synthetic)
	if err != nil {
		t.Fatalf("build level table: %v", err)
	}
	return levels
}

// bootPlayerConfig is the client link's player settings, read from the
// roots. Roots carries no enchant or freight defaults yet, so Enchant stays
// nil (the link's default) and Freight is WithFreight's config, nil for none.
func bootPlayerConfig(cfg app.ServerConfig, gameplay app.GameplayConfig, freight *network.FreightConfig) network.PlayerConfig {
	pc := app.NewPlayerConfig(cfg, gameplay)
	pc.Enchant = nil
	pc.Freight = freight
	return pc
}
