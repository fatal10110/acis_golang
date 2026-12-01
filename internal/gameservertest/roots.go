package gameservertest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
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
	Data     *app.Data
}

// roots builds the roots from o, with the item and level tables Boot
// resolved its defaults for.
func (o *options) roots(items *item.Table, levels *player.LevelTable) Roots {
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
		MaxDriftRange:         o.maxDriftRange,
		Admin: app.AdminConfig{
			GMStartupInvulnerable: o.gmStartupModes[0],
			GMStartupInvisible:    o.gmStartupModes[1],
			GMStartupBlockAll:     o.gmStartupModes[2],
			GMStartupAutoList:     !o.gmStartupUnlisted,
			GMHeroAura:            o.gmHeroAura,
			DefaultAccessLevel:    o.defaultAccessLevel,
		},
		ClassMaster: o.classMaster,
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
	return Roots{
		Config: app.ServerConfig{
			AllowWater:           !o.disallowWater,
			EnableFallingDamage:  !o.disableFallingDamage,
			CharacterDeleteAfter: o.characterDeleteAfter,
		},
		Gameplay: gameplay,
		Data: &app.Data{
			Items:            items,
			Levels:           levels,
			Trees:            o.trees,
			HealSps:          o.healSps,
			NPCs:             o.npcs,
			SummonItems:      o.summonItems,
			Zones:            o.zones,
			Routes:           o.walkerRoutes,
			Restarts:         o.restarts,
			Teleports:        o.teleports,
			InstantTeleports: o.instantTeleports,
			Admin:            o.admin,
			GeoBugs:          o.geoBugs,
			Hennas:           o.hennas,
			Recipes:          o.recipes,
			Multisells:       o.multisells,
			Augmentations:    o.augmentations,
			ArmorSets:        o.armorSets,
			Fish:             o.fish,
			ClanHallDecos:    o.clanHallDecos,
			Observers:        o.observers,
		},
	}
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

// linkPlayerConfig is the client link's player settings, read from the
// roots; freight is WithFreight's config, nil for none.
func linkPlayerConfig(cfg app.ServerConfig, gameplay app.GameplayConfig, freight *network.FreightConfig) network.PlayerConfig {
	return network.PlayerConfig{
		RespawnRestoreHP:           gameplay.RespawnRestoreHP,
		SkillEnchantSPBookNeeded:   gameplay.SkillEnchantSPBookNeeded,
		KarmaPlayerCanTeleport:     gameplay.KarmaPlayerCanTeleport,
		KarmaPlayerCanShop:         gameplay.KarmaServiceGates.CanShop,
		KarmaPlayerCanUseGK:        gameplay.KarmaServiceGates.CanUseGK,
		KarmaPlayerCanUseWareHouse: gameplay.KarmaServiceGates.CanUseWareHouse,
		KarmaPlayerCanTrade:        gameplay.KarmaPlayerCanTrade,
		AllowWater:                 cfg.AllowWater,
		EnableFallingDamage:        cfg.EnableFallingDamage,
		PerfectShieldBlockRate:     gameplay.PerfectShieldBlockRate,
		SpawnProtection:            gameplay.SpawnProtection,
		AllowDelevel:               gameplay.AllowDelevel,
		RateKarmaExpLost:           gameplay.RateKarmaExpLost,
		DeathDrop:                  gameplay.DeathDrop,
		CharacterSelectDelay:       gameplay.CharacterSelectDelay,
		ServerBypassDelay:          gameplay.ServerBypassDelay,
		CraftingDisabled:           !gameplay.CraftingEnabled,
		DiscardItemDisabled:        !gameplay.AllowDiscardItem,
		GMStartupUnlisted:          !gameplay.Admin.GMStartupAutoList,
		GMStartupInvulnerable:      gameplay.Admin.GMStartupInvulnerable,
		GMStartupInvisible:         gameplay.Admin.GMStartupInvisible,
		GMStartupBlockAll:          gameplay.Admin.GMStartupBlockAll,
		GMHeroAura:                 gameplay.Admin.GMHeroAura,
		DefaultAccessLevel:         gameplay.Admin.DefaultAccessLevel,
		ManufactureDelay:           gameplay.ManufactureDelay,
		MultisellDelay:             gameplay.MultisellDelay,
		ManorDelay:                 gameplay.ManorDelay,
		RollDiceDelay:              gameplay.RollDiceDelay,
		SocialDelay:                gameplay.SocialDelay,
		DropItemDelay:              gameplay.DropItemDelay,
		WarehouseDisabled:          !gameplay.WarehouseAllowed,
		FakeDeathUpProtection:      gameplay.FakeDeathUpProtection,
		SubclassDelay:              gameplay.SubclassDelay,
		SubclassWithoutQuests:      gameplay.SubclassWithoutQuests,
		KeepMaintainedIngredients:  !gameplay.BlacksmithUseRecipes,
		AutoLearnSkills:            gameplay.AutoLearnSkills,
		MaxBuffsAmount:             gameplay.MaxBuffsAmount,
		MagicFailures:              gameplay.MagicFailures,
		WeightLimitMultiplier:      gameplay.WeightLimitMultiplier,
		Regen:                      gameplay.RegenMultipliers,
		InventorySlots:             gameplay.InventorySlots,
		StorageSlots:               gameplay.StorageSlots,
		Freight:                    freight,
		ShowNPCLevel:               gameplay.ShowNPCLevel,
	}
}
