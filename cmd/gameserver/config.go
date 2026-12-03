package main

import (
	"fmt"
	"math"
	"net"
	"strconv"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/db"
	"github.com/fatal10110/acis_golang/internal/commons/netutil"
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/enchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/augmentation"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/link"
	"github.com/rs/zerolog"
)

// loadGameplayConfig reads every gameplay knob through the loader that owns
// its key, so a missing or malformed value still fails boot at the same
// point it did when each knob had its own provider.
// Each loader reports its config warnings to log.
func loadGameplayConfig(paths app.Paths, log zerolog.Logger) (app.GameplayConfig, error) {
	var cfg app.GameplayConfig
	l := &configLoads{paths: paths, log: log}
	loadConfig(l, &cfg.RespawnRestoreHP, loadRespawnRestoreHP)
	loadConfig(l, &cfg.DeathPenaltyChance, loadDeathPenaltyChance)
	loadConfig(l, &cfg.MaxBuffsAmount, loadMaxBuffsAmount)
	loadConfig(l, &cfg.PerfectShieldBlockRate, loadPerfectShieldBlockRate)
	loadConfig(l, &cfg.MagicFailures, loadMagicFailures)
	loadConfig(l, &cfg.CancelLesserEffect, loadCancelLesserEffect)
	loadConfig(l, &cfg.StoreSkillCooltime, loadStoreSkillCooltime)
	loadConfig(l, &cfg.SpawnProtection, loadPlayerSpawnProtection)
	loadConfig(l, &cfg.SkillEnchantSPBookNeeded, loadSkillEnchantSPBookNeeded)
	loadConfig(l, &cfg.AutoLearnSkills, loadAutoLearnSkills)
	loadConfig(l, &cfg.WeightLimitMultiplier, loadWeightLimitMultiplier)
	loadConfig(l, &cfg.RegenMultipliers, loadRegenMultipliers)
	loadConfig(l, &cfg.InventorySlots, loadInventorySlots)
	loadConfig(l, &cfg.StorageSlots, loadStorageSlots)
	loadConfig(l, &cfg.KarmaPlayerCanTeleport, loadKarmaPlayerCanTeleport)
	loadConfig(l, &cfg.KarmaServiceGates, loadKarmaServiceGates)
	loadConfig(l, &cfg.KarmaPlayerCanTrade, loadKarmaPlayerCanTrade)
	loadConfig(l, &cfg.AllowDelevel, loadAllowDelevel)
	loadConfig(l, &cfg.RateKarmaExpLost, loadRateKarmaExpLost)
	loadConfig(l, &cfg.DeathDrop, loadDeathDropRules)
	loadConfig(l, &cfg.CharacterSelectDelay, loadCharacterSelectDelay)
	loadConfig(l, &cfg.ServerBypassDelay, loadServerBypassDelay)
	loadConfig(l, &cfg.ManufactureDelay, loadManufactureDelay)
	loadConfig(l, &cfg.CraftingEnabled, loadCraftingEnabled)
	loadConfig(l, &cfg.MultisellDelay, loadMultisellDelay)
	loadConfig(l, &cfg.ManorDelay, loadManorDelay)
	loadConfig(l, &cfg.RollDiceDelay, loadRollDiceDelay)
	loadConfig(l, &cfg.SocialDelay, loadSocialDelay)
	loadConfig(l, &cfg.DropItemDelay, loadDropItemDelay)
	loadConfig(l, &cfg.WarehouseAllowed, loadWarehouseAllowed)
	loadConfig(l, &cfg.NoSpawns, loadNoSpawns)
	loadConfig(l, &cfg.FakeDeathUpProtection, loadFakeDeathUpProtection)
	loadConfig(l, &cfg.ShowSummonCrest, loadShowSummonCrest)
	loadConfig(l, &cfg.SubclassDelay, loadSubclassDelay)
	loadConfig(l, &cfg.SubclassWithoutQuests, loadSubclassWithoutQuests)
	loadConfig(l, &cfg.BlacksmithUseRecipes, loadBlacksmithUseRecipes)
	loadConfig(l, &cfg.AllowDiscardItem, loadAllowDiscardItem)
	loadConfig(l, &cfg.LogItems, loadLogItems)
	loadConfig(l, &cfg.Manor, loadManorSettings)
	loadConfig(l, &cfg.SpawnMultiplier, loadSpawnMultiplier)
	loadConfig(l, &cfg.SpawnEvents, loadSpawnEvents)
	loadConfig(l, &cfg.RandomWalkRate, loadRandomWalkRate)
	loadConfig(l, &cfg.MaxGeoPathFailCount, loadMaxGeoPathFailCount)
	loadConfig(l, &cfg.DisableRaidCurse, loadDisableRaidCurse)
	loadConfig(l, &cfg.FreeTeleport, loadFreeTeleport)
	loadConfig(l, &cfg.ShowNPCCrest, loadShowNPCCrest)
	loadConfig(l, &cfg.ShowNPCLevel, loadShowNPCLevel)
	loadConfig(l, &cfg.Wyvern, loadWyvernRules)
	loadConfig(l, &cfg.RaidMultipliers, loadRaidMultipliers)
	loadConfig(l, &cfg.NpcAI, loadNpcAIConfig)
	loadConfig(l, &cfg.MaxDriftRange, loadMaxDriftRange)
	loadConfig(l, &cfg.BossWaits, loadBossWaitTimes)
	loadConfig(l, &cfg.Enchant, loadEnchantConfig)
	loadConfig(l, &cfg.Merchant, loadMerchantConfig)
	loadConfig(l, &cfg.Freight, loadFreightConfig)
	loadConfig(l, &cfg.AugmentationChances, loadAugmentationChances)
	loadConfig(l, &cfg.Admin, loadAdminConfig)
	loadConfig(l, &cfg.Chat, loadChatConfig)
	loadConfig(l, &cfg.Petition, loadPetitionConfig)
	loadConfig(l, &cfg.ClassMaster, loadClassMasterConfig)
	if l.err != nil {
		return app.GameplayConfig{}, l.err
	}
	return cfg, nil
}

// configLoads runs config loaders in order until the first one fails, and
// keeps that failure.
type configLoads struct {
	paths app.Paths
	log   zerolog.Logger
	err   error
}

// loadConfig stores load's value in dst, unless an earlier load failed, in
// which case load is not run.
func loadConfig[T any](l *configLoads, dst *T, load func(app.Paths, zerolog.Logger) (T, error)) {
	if l.err != nil {
		return
	}
	*dst, l.err = load(l.paths, l.log)
}

// loadGameServerProperties reads server.properties, whose config warnings
// go to log.
func loadGameServerProperties(paths app.Paths, log zerolog.Logger) (*config.Properties, error) {
	return config.LoadFile(paths.ConfigPath, log)
}

func loadPlayerSpawnProtection(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "player spawn protection")
	v := int32Setting(f, "PlayerSpawnProtection", 0)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Second, nil
}

func loadRespawnRestoreHP(paths app.Paths, log zerolog.Logger) (float64, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "respawn restore hp")
	v := f.Float64("RespawnRestoreHP", 0.7)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return float64(v), nil
}

func loadDeathPenaltyChance(paths app.Paths, log zerolog.Logger) (int, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "death penalty chance")
	v := int32Setting(f, "DeathPenaltyChance", 20)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return int(v), nil
}

func loadMaxBuffsAmount(paths app.Paths, log zerolog.Logger) (int, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "max buffs amount")
	v := int32Setting(f, "MaxBuffsAmount", 20)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return int(v), nil
}

func loadPerfectShieldBlockRate(paths app.Paths, log zerolog.Logger) (int, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "perfect shield block rate")
	v := int32Setting(f, "PerfectShieldBlockRate", 5)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return int(v), nil
}

func loadMagicFailures(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "magic failures").Bool("MagicFailures", true), nil
}

func loadCancelLesserEffect(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "cancel lesser effect").Bool("CancelLesserEffect", true), nil
}

func loadStoreSkillCooltime(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "store skill cooltime").Bool("StoreSkillCooltime", true), nil
}

func loadSkillEnchantSPBookNeeded(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "skill enchant sp book needed").Bool("EnchantSkillSpBookNeeded", true), nil
}

func loadWeightLimitMultiplier(paths app.Paths, log zerolog.Logger) (float64, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "weight limit")
	v := f.Float64("WeightLimit", 1)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return float64(v), nil
}

// loadRegenMultipliers reads the players.properties HpRegenMultiplier,
// MpRegenMultiplier and CpRegenMultiplier keys, each defaulting to 1. A
// malformed value fails boot.
func loadRegenMultipliers(paths app.Paths, log zerolog.Logger) (creature.RegenMultipliers, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return creature.RegenMultipliers{}, err
	}
	def := creature.DefaultRegenMultipliers
	f := config.NewFields(props, "regen multipliers")
	m := creature.RegenMultipliers{
		HP:         f.Float64("HpRegenMultiplier", def.HP),
		MP:         f.Float64("MpRegenMultiplier", def.MP),
		CP:         f.Float64("CpRegenMultiplier", def.CP),
		Configured: true,
	}
	if err := f.Err(); err != nil {
		return creature.RegenMultipliers{}, err
	}
	return m, nil
}

// loadEnchantConfig reads the scroll-of-enchant rates and limits from
// players.properties.
func loadEnchantConfig(paths app.Paths, log zerolog.Logger) (enchant.Config, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return enchant.Config{}, err
	}
	def := enchant.DefaultConfig()
	fields := config.NewFields(props, "enchant")
	cfg := enchant.Config{
		ChanceMagicWeapon:       fields.Float64("EnchantChanceMagicWeapon", def.ChanceMagicWeapon),
		ChanceMagicWeapon15Plus: fields.Float64("EnchantChanceMagicWeapon15Plus", def.ChanceMagicWeapon15Plus),
		ChanceWeapon:            fields.Float64("EnchantChanceNonMagicWeapon", def.ChanceWeapon),
		ChanceWeapon15Plus:      fields.Float64("EnchantChanceNonMagicWeapon15Plus", def.ChanceWeapon15Plus),
		ChanceArmor:             fields.Float64("EnchantChanceArmor", def.ChanceArmor),
		MaxWeapon:               fields.Int("EnchantMaxWeapon", def.MaxWeapon),
		MaxArmor:                fields.Int("EnchantMaxArmor", def.MaxArmor),
		SafeMax:                 fields.Int("EnchantSafeMax", def.SafeMax),
		SafeMaxFull:             fields.Int("EnchantSafeMaxFull", def.SafeMaxFull),
	}
	if err := fields.Err(); err != nil {
		return enchant.Config{}, err
	}
	return cfg, nil
}

// loadAugmentationChances reads the life stone skill, glow and base stat
// chances from players.properties.
func loadAugmentationChances(paths app.Paths, log zerolog.Logger) (augmentation.Chances, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return augmentation.Chances{}, err
	}
	def := augmentation.DefaultChances()
	fields := config.NewFields(props, "augmentation")
	var out augmentation.Chances
	for grade, keys := range [...][2]string{
		{"AugmentationNGSkillChance", "AugmentationNGGlowChance"},
		{"AugmentationMidSkillChance", "AugmentationMidGlowChance"},
		{"AugmentationHighSkillChance", "AugmentationHighGlowChance"},
		{"AugmentationTopSkillChance", "AugmentationTopGlowChance"},
	} {
		out.Skill[grade] = fields.Int(keys[0], def.Skill[grade])
		out.Glow[grade] = fields.Int(keys[1], def.Glow[grade])
	}
	out.BaseStat = fields.Int("AugmentationBaseStatChance", def.BaseStat)
	if err := fields.Err(); err != nil {
		return augmentation.Chances{}, err
	}
	return out, nil
}

// loadInventorySlots reads the base player inventory slot counts by race.
func loadInventorySlots(paths app.Paths, log zerolog.Logger) (player.InventorySlots, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return player.InventorySlots{}, err
	}
	fields := config.NewFields(props, "inventory slots")
	slots := player.InventorySlots{
		NoDwarf:    fields.Int("MaximumSlotsForNoDwarf", player.DefaultInventorySlots.NoDwarf),
		Dwarf:      fields.Int("MaximumSlotsForDwarf", player.DefaultInventorySlots.Dwarf),
		Configured: true,
	}
	if err := fields.Err(); err != nil {
		return player.InventorySlots{}, err
	}
	return slots, nil
}

// loadStorageSlots reads the base warehouse, freight, private store and
// recipe book sizes, and the clan warehouse size.
func loadStorageSlots(paths app.Paths, log zerolog.Logger) (player.StorageSlots, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return player.StorageSlots{}, err
	}
	fields := config.NewFields(props, "storage slots")
	def := player.DefaultStorageSlots
	slots := player.StorageSlots{
		WarehouseNoDwarf:    fields.Int("MaximumWarehouseSlotsForNoDwarf", def.WarehouseNoDwarf),
		WarehouseDwarf:      fields.Int("MaximumWarehouseSlotsForDwarf", def.WarehouseDwarf),
		Freight:             fields.Int("MaximumFreightSlots", def.Freight),
		PrivateStoreNoDwarf: fields.Int("MaxPvtStoreSlotsOther", def.PrivateStoreNoDwarf),
		PrivateStoreDwarf:   fields.Int("MaxPvtStoreSlotsDwarf", def.PrivateStoreDwarf),
		DwarfRecipe:         fields.Int("DwarfRecipeLimit", def.DwarfRecipe),
		CommonRecipe:        fields.Int("CommonRecipeLimit", def.CommonRecipe),
		// The shipped file sets 200; a file without the key gets 150.
		ClanWarehouse: fields.Int("MaximumWarehouseSlotsForClan", 150),
		Configured:    true,
	}
	if err := fields.Err(); err != nil {
		return player.StorageSlots{}, err
	}
	return slots, nil
}

func loadAutoLearnSkills(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "auto learn skills").Bool("AutoLearnSkills", false), nil
}

func loadKarmaPlayerCanTeleport(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "karma player can teleport").Bool("KarmaPlayerCanTeleport", true), nil
}

func loadKarmaServiceGates(paths app.Paths, log zerolog.Logger) (app.KarmaServiceGates, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return app.KarmaServiceGates{}, err
	}
	f := config.NewFields(props, "karma service gates")
	return app.KarmaServiceGates{
		CanShop:         f.Bool("KarmaPlayerCanShop", false),
		CanUseGK:        f.Bool("KarmaPlayerCanUseGK", false),
		CanUseWareHouse: f.Bool("KarmaPlayerCanUseWareHouse", true),
	}, f.Err()
}

func loadKarmaPlayerCanTrade(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "karma player can trade").Bool("KarmaPlayerCanTrade", true), nil
}

func loadAllowDelevel(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "allow delevel").Bool("AllowDelevel", true), nil
}

func loadRateKarmaExpLost(paths app.Paths, log zerolog.Logger) (float64, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "rate karma exp lost")
	v := f.Float64("RateKarmaExpLost", 1)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return float64(v), nil
}

// loadMerchantConfig reads the server.properties shop settings.
func loadMerchantConfig(paths app.Paths, log zerolog.Logger) (merchant.Config, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return merchant.Config{}, err
	}
	def := merchant.DefaultConfig()
	f := config.NewFields(props, "merchant")
	cfg := merchant.Config{
		SiegeGuardsPriceRate: f.Float64("RateSiegeGuardsPrice", def.SiegeGuardsPriceRate),
		AllowWear:            f.Bool("AllowWear", def.AllowWear),
		WearDelay:            time.Duration(f.Int("WearDelay", int(def.WearDelay/time.Second))) * time.Second,
		WearPrice:            f.Int("WearPrice", def.WearPrice),
	}
	return cfg, f.Err()
}

// loadFreightConfig reads the freight settings: whether the service runs
// from server.properties, its region binding and price from
// players.properties.
func loadFreightConfig(paths app.Paths, log zerolog.Logger) (network.FreightConfig, error) {
	def := network.DefaultFreightConfig()
	server, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return network.FreightConfig{}, err
	}
	sf := config.NewFields(server, "freight")
	cfg := network.FreightConfig{Allow: sf.Bool("AllowFreight", def.Allow)}
	if err := sf.Err(); err != nil {
		return network.FreightConfig{}, err
	}
	players, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return network.FreightConfig{}, err
	}
	pf := config.NewFields(players, "freight")
	cfg.RegionBased = pf.Bool("RegionBasedFreight", def.RegionBased)
	cfg.Price = pf.Int("FreightPrice", def.Price)
	return cfg, pf.Err()
}

func loadCharacterSelectDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "character select reuse delay")
	v := int32Setting(f, "CharacterSelectTime", 3000)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Millisecond, nil
}

func loadServerBypassDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "server bypass reuse delay")
	v := int32Setting(f, "ServerBypassTime", 100)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Millisecond, nil
}

func loadManufactureDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "manufacture reuse delay")
	v := int32Setting(f, "ManufactureTime", 300)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Millisecond, nil
}

func loadCraftingEnabled(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "crafting enabled").Bool("CraftingEnabled", true), nil
}

func loadMultisellDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "multisell reuse delay")
	v := int32Setting(f, "MultisellTime", 100)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Millisecond, nil
}

func loadManorDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "manor reuse delay")
	v := int32Setting(f, "ManorTime", 3000)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Millisecond, nil
}

func loadRollDiceDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "roll dice reuse delay")
	v := int32Setting(f, "RollDiceTime", 4200)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Millisecond, nil
}

func loadSocialDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "social reuse delay")
	v := int32Setting(f, "SocialTime", 2000)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Millisecond, nil
}

func loadSubclassDelay(paths app.Paths, log zerolog.Logger) (time.Duration, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "subclass reuse delay")
	v := int32Setting(f, "SubclassTime", 2000)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return time.Duration(v) * time.Millisecond, nil
}

func loadSubclassWithoutQuests(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "subclass without quests").Bool("SubClassWithoutQuests", false), nil
}

func loadBlacksmithUseRecipes(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "blacksmith use recipes").Bool("BlacksmithUseRecipes", true), nil
}

func loadAllowDiscardItem(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "allow discard item").Bool("AllowDiscardItem", true), nil
}

func loadLogItems(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return false, err
	}
	f := config.NewFields(props, "log items")
	on := f.Bool("LogItems", false)
	return on, f.Err()
}

func loadPetConfig(paths app.Paths, log zerolog.Logger) (pet.Config, error) {
	serverProps, err := config.LoadFile(paths.ConfigPath, log)
	if err != nil {
		return pet.Config{}, err
	}
	playersProps, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return pet.Config{}, err
	}
	return pet.ConfigFromProperties(serverProps, playersProps)
}

func loadSpawnMultiplier(paths app.Paths, log zerolog.Logger) (float64, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "spawn multiplier")
	v := f.Float64("SpawnMultiplier", 1)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return float64(v), nil
}

// loadSpawnEvents reads the npcs.properties SpawnEvents list: the spawn
// events whose makers spawn at boot.
func loadSpawnEvents(paths app.Paths, log zerolog.Logger) ([]string, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return nil, err
	}
	return props.Strings("SpawnEvents", manager.DefaultSpawnEvents()), nil
}

func loadRandomWalkRate(paths app.Paths, log zerolog.Logger) (int, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "random walk rate")
	v := int32Setting(f, "RandomWalkRate", 30)
	if err := f.Err(); err != nil {
		return 0, err
	}
	return int(v), nil
}

func loadMaxGeoPathFailCount(paths app.Paths, log zerolog.Logger) (int, error) {
	props, err := config.LoadFile(paths.GeoConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "max geopath fail count")
	n := npc.ClampMaxGeoPathFailCount(f.Int("MaxGeopathFailCount", npc.DefaultMaxGeoPathFailCount))
	if err := f.Err(); err != nil {
		return 0, err
	}
	return n, nil
}

func loadDisableRaidCurse(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "disable raid curse").Bool("DisableRaidCurse", false), nil
}

func loadFreeTeleport(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "free teleport").Bool("FreeTeleport", false), nil
}

func loadShowNPCCrest(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "show npc crest").Bool("ShowNpcCrest", false), nil
}

func loadShowNPCLevel(paths app.Paths, log zerolog.Logger) (bool, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return false, err
	}
	return config.NewFields(props, "show npc level").Bool("ShowNpcLevel", false), nil
}

// loadRaidMultipliers reads the npcs.properties RaidDefenceMultiplier,
// RaidHpRegenMultiplier and RaidMpRegenMultiplier keys, each defaulting to 1.
// A malformed value fails boot.
func loadRaidMultipliers(paths app.Paths, log zerolog.Logger) (npc.RaidMultipliers, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return npc.RaidMultipliers{}, err
	}
	def := npc.DefaultRaidMultipliers()
	f := config.NewFields(props, "raid multipliers")
	m := npc.RaidMultipliers{
		HPRegen: f.Float64("RaidHpRegenMultiplier", def.HPRegen),
		MPRegen: f.Float64("RaidMpRegenMultiplier", def.MPRegen),
		Defence: f.Float64("RaidDefenceMultiplier", def.Defence),
	}
	if err := f.Err(); err != nil {
		return npc.RaidMultipliers{}, err
	}
	return m, nil
}

// loadNpcAIConfig reads the npcs.properties MobAggroInPeaceZone (default
// true) and GuardAttackAggroMob (default false) target-selection switches
// and the DefaultSeeRange (default 450) NPC see range.
func loadNpcAIConfig(paths app.Paths, log zerolog.Logger) (npc.AIConfig, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return npc.AIConfig{}, err
	}
	def := npc.DefaultAIConfig()
	f := config.NewFields(props, "npc ai")
	c := npc.AIConfig{
		MobAggroInPeaceZone: f.Bool("MobAggroInPeaceZone", def.MobAggroInPeaceZone),
		GuardAttackAggroMob: f.Bool("GuardAttackAggroMob", def.GuardAttackAggroMob),
		SeeRange:            f.Int("DefaultSeeRange", def.SeeRange),
	}
	if err := f.Err(); err != nil {
		return npc.AIConfig{}, err
	}
	return c, nil
}

// loadMaxDriftRange reads the npcs.properties MaxDriftRange (default 200)
// drift range every NPC reads at each use.
func loadMaxDriftRange(paths app.Paths, log zerolog.Logger) (int, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return 0, err
	}
	f := config.NewFields(props, "max drift range")
	v := f.Int("MaxDriftRange", npc.DefaultLimits().DriftRange)
	return v, f.Err()
}

// npcLimits are the NPC limits gameplay gives: the players.properties
// MaxBuffsAmount base buff-slot count and the npcs.properties MaxDriftRange.
func npcLimits(gameplay app.GameplayConfig) npc.Limits {
	return npc.Limits{MaxBuffs: gameplay.MaxBuffsAmount, DriftRange: gameplay.MaxDriftRange}
}

// loadBossWaitTimes reads the npcs.properties AntharasWaitTime (default
// 30), ValakasWaitTime (default 20) and FrintezzaWaitTime (default 10), in
// minutes. Each is held as a 32-bit count of milliseconds, so a value past
// about 35,791 minutes wraps. A malformed value, or a minute count outside
// the 32-bit range, fails boot.
func loadBossWaitTimes(paths app.Paths, log zerolog.Logger) (script.BossWaitTimes, error) {
	props, err := config.LoadFile(paths.NpcsConfigPath, log)
	if err != nil {
		return script.BossWaitTimes{}, err
	}
	def := script.DefaultBossWaitTimes()
	f := config.NewFields(props, "boss wait times")
	minutes := func(key string, d time.Duration) time.Duration {
		m := f.Int(key, int(d/time.Minute))
		if m < math.MinInt32 || m > math.MaxInt32 {
			f.Fail(fmt.Errorf("%s: %d is outside the 32-bit range", key, m))
			return d
		}
		ms := int32(m) * 60000
		return time.Duration(ms) * time.Millisecond
	}
	w := script.BossWaitTimes{
		Antharas:  minutes("AntharasWaitTime", def.Antharas),
		Valakas:   minutes("ValakasWaitTime", def.Valakas),
		Frintezza: minutes("FrintezzaWaitTime", def.Frintezza),
	}
	if err := f.Err(); err != nil {
		return script.BossWaitTimes{}, err
	}
	return w, nil
}

func loadPvPFlagOptions(paths app.Paths, log zerolog.Logger) (task.PvPFlagOptions, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return task.PvPFlagOptions{}, err
	}
	return task.PvPFlagOptionsFromProperties(props)
}

type hexIDProperties struct {
	Props *config.Properties
}

func loadHexIDProperties(paths app.Paths, log zerolog.Logger) (hexIDProperties, error) {
	props, err := config.LoadFile(paths.HexIDPath, log)
	if err != nil {
		return hexIDProperties{}, err
	}
	return hexIDProperties{Props: props}, nil
}

// gameServerConfigFromLoadedProperties builds the boot configuration.
func gameServerConfigFromLoadedProperties(paths app.Paths, serverProps *config.Properties, hexProps hexIDProperties) (app.ServerConfig, error) {
	// #4776: the listen host has no default; an absent key aborts boot and
	// only an explicit "*" listens on every address.
	if _, ok := serverProps.Lookup("GameserverHostname"); !ok {
		return app.ServerConfig{}, fmt.Errorf("missing GameserverHostname in server.properties; use * to listen on every address")
	}
	return gameServerConfigFromProperties(paths, serverProps, hexProps.Props)
}

func gameServerConfigFromProperties(paths app.Paths, serverProps, hexProps *config.Properties) (app.ServerConfig, error) {
	// Required only at boot (gameServerConfigFromLoadedProperties); a config
	// reload never rebinds the listener, so it discards ListenAddr.
	listenHost, _ := serverProps.Lookup("GameserverHostname")
	listenPort, err := serverProps.Int("GameserverPort", 7777)
	if err != nil {
		return app.ServerConfig{}, err
	}
	if listenPort < 0 || listenPort > math.MaxUint16 {
		return app.ServerConfig{}, fmt.Errorf("GameserverPort %d outside uint16 range", listenPort)
	}
	loginPort, err := serverProps.Int("LoginPort", 9014)
	if err != nil {
		return app.ServerConfig{}, err
	}
	maxPlayers, err := serverProps.Int64("MaximumOnlineUsers", 100)
	if err != nil {
		return app.ServerConfig{}, err
	}
	if maxPlayers < math.MinInt32 || maxPlayers > math.MaxInt32 {
		return app.ServerConfig{}, fmt.Errorf("MaximumOnlineUsers %d outside int32 range", maxPlayers)
	}

	if hexProps == nil {
		return app.ServerConfig{}, fmt.Errorf("missing hexid properties")
	}
	serverID, hexID, err := link.HexIDFromProperties(hexProps)
	if err != nil {
		return app.ServerConfig{}, err
	}

	host := serverProps.String("Hostname", "*")
	statusType := link.ServerTypeAuto
	if serverProps.Bool("ServerGMOnly", false) {
		statusType = link.ServerTypeGMOnly
	}
	showClock := serverProps.Bool("ServerListClock", false)
	showBrackets := serverProps.Bool("ServerListBrackets", false)
	serverListAgeLimit, err := serverProps.Int("ServerListAgeLimit", 0)
	if err != nil {
		return app.ServerConfig{}, err
	}
	if serverListAgeLimit < math.MinInt32 || serverListAgeLimit > math.MaxInt32 {
		return app.ServerConfig{}, fmt.Errorf("ServerListAgeLimit %d outside int32 range", serverListAgeLimit)
	}
	ageLimit := int32(serverListAgeLimit)
	testServer := serverProps.Bool("TestServer", false)
	pvpServer := serverProps.Bool("PvpServer", true)
	townCombatRule, err := serverProps.Int("ZoneTown", 0)
	if err != nil {
		return app.ServerConfig{}, err
	}
	maxConnections, set, err := serverProps.OptionalInt("MaxConnections")
	if err != nil {
		return app.ServerConfig{}, err
	}
	// An absent key keeps the default pool size; a present one must name a
	// usable pool.
	if set && maxConnections < 1 {
		return app.ServerConfig{}, fmt.Errorf("MaxConnections %d must be at least 1", maxConnections)
	}
	deleteCharAfterDays, err := serverProps.Int("DeleteCharAfterDays", 7)
	if err != nil {
		return app.ServerConfig{}, err
	}
	acceptFilter, err := config.AcceptFilter(serverProps)
	if err != nil {
		return app.ServerConfig{}, err
	}
	return app.ServerConfig{
		ListenAddr:   netutil.ListenAddress(listenHost, listenPort),
		AcceptFilter: acceptFilter,
		LoginAddr:    net.JoinHostPort(serverProps.String("LoginHost", "127.0.0.1"), strconv.Itoa(loginPort)),
		Auth: network.LoginServerAuth{
			ServerID:          serverID,
			AcceptAlternateID: serverProps.Bool("AcceptAlternateID", true),
			HexID:             hexID,
			HostName:          host,
			Port:              uint16(listenPort),
			MaxPlayers:        int32(maxPlayers),
			InitialStatus: link.ServerStatus{
				Status:       &statusType,
				ShowClock:    &showClock,
				ShowBrackets: &showBrackets,
				AgeLimit:     &ageLimit,
				TestServer:   &testServer,
				Pvp:          &pvpServer,
			},
		},
		Database:            db.ConfigFromProperties(serverProps, maxConnections),
		AllowCursedWeapons:  serverProps.Bool("AllowCursedWeapons", true),
		AllowWater:          serverProps.Bool("AllowWater", true),
		AllowBoat:           serverProps.Bool("AllowBoat", true),
		EnableFallingDamage: serverProps.Bool("EnableFallingDamage", true),
		UseBlowfishCipher:   serverProps.Bool("UseBlowfishCipher", true),
		TownCombatRule:      townCombatRule,
		// A deletion falls due exactly DeleteCharAfterDays times 24 hours
		// after the request, not at a calendar-day boundary.
		CharacterDeleteAfter: time.Duration(deleteCharAfterDays) * 24 * time.Hour,
	}, nil
}

func provideGroundItemOptions(props *config.Properties) (task.GroundItemOptions, error) {
	return task.GroundItemOptionsFromProperties(props)
}

// provideKillRewardConfig returns the kill reward config: the settings read
// from the server and players properties, in a book //reload config sets
// whole, and the exp table.
func provideKillRewardConfig(paths app.Paths, serverProps *config.Properties, data *app.Data, log zerolog.Logger) (manager.KillRewardConfig, error) {
	settings, err := loadKillRewardSettings(paths, serverProps, log)
	if err != nil {
		return manager.KillRewardConfig{}, err
	}
	return manager.KillRewardConfig{Settings: manager.NewKillRewardBook(settings), PlayerLevels: data.Levels}, nil
}

// loadKillRewardSettings reads the kill reward settings from the server
// properties and the players properties file.
func loadKillRewardSettings(paths app.Paths, serverProps *config.Properties, log zerolog.Logger) (manager.KillRewardSettings, error) {
	playersProps, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}

	currency, err := serverProps.Float64("RateDropCurrency", 1)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	spoil, err := serverProps.Float64("RateDropSpoil", 1)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	items, err := serverProps.Float64("RateDropItems", 1)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	raidItems, err := serverProps.Float64("RateRaidDropItems", 1)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	herbs, err := serverProps.Float64("RateDropHerbs", 1)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	partyRange, err := playersProps.Int("PartyRange", 1500)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	rateXP, err := serverProps.Float64("RateXp", 1)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	rateSP, err := serverProps.Float64("RateSp", 1)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	falloff, err := killLevelFalloff(serverProps)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}
	partyXP, err := partyXPRules(playersProps, serverProps)
	if err != nil {
		return manager.KillRewardSettings{}, err
	}

	return manager.KillRewardSettings{
		Rates: item.Rates{
			Spoil:    spoil,
			Currency: currency,
			Item:     items,
			ItemRaid: raidItems,
			Herb:     herbs,
		},
		AutoLoot:          serverProps.Bool("AutoLoot", false),
		AutoLootRaid:      serverProps.Bool("AutoLootRaid", false),
		AutoLootHerbs:     serverProps.Bool("AutoLootHerbs", false),
		MultipleItemDrop:  serverProps.Bool("MultipleItemDrop", true),
		DeepBlueDropRules: playersProps.Bool("UseDeepBlueDropRules", true),
		PartyRange:        partyRange,
		RateXP:            rateXP,
		RateSP:            rateSP,
		KillFalloff:       falloff,
		PartyXP:           partyXP,
	}, nil
}

// killLevelFalloff reads the kill exp/sp level falloff: a level gap of 0 or
// more and a per-level factor in (0, 1], the stock 5 and 5/6 when missing.
func killLevelFalloff(serverProps *config.Properties) (player.KillLevelFalloff, error) {
	gap, err := serverProps.Int("KillLevelPenaltyLevelGap", player.DefaultKillLevelGap)
	if err != nil {
		return player.KillLevelFalloff{}, err
	}
	if gap < 0 {
		return player.KillLevelFalloff{}, fmt.Errorf("KillLevelPenaltyLevelGap: %d must be 0 or more", gap)
	}
	factor, err := serverProps.Float64("KillLevelPenaltyFactor", player.DefaultKillLevelFactor)
	if err != nil {
		return player.KillLevelFalloff{}, err
	}
	if !(factor > 0 && factor <= 1) {
		return player.KillLevelFalloff{}, fmt.Errorf("KillLevelPenaltyFactor: %v is outside (0, 1]", factor)
	}
	return player.KillLevelFalloff{LevelGap: gap, Factor: factor}, nil
}

// partyXPRules reads how a party shares a kill: the cutoff from the players
// file, the party rates from the server file.
func partyXPRules(playersProps, serverProps *config.Properties) (player.PartyXPRules, error) {
	cutoffLevel, err := playersProps.Int("PartyXpCutoffLevel", 20)
	if err != nil {
		return player.PartyXPRules{}, err
	}
	cutoffPercent, err := playersProps.Float64("PartyXpCutoffPercent", 3)
	if err != nil {
		return player.PartyXPRules{}, err
	}
	rateXP, err := serverProps.Float64("RatePartyXp", 1)
	if err != nil {
		return player.PartyXPRules{}, err
	}
	rateSP, err := serverProps.Float64("RatePartySp", 1)
	if err != nil {
		return player.PartyXPRules{}, err
	}
	return player.PartyXPRules{
		Cutoff:        player.ParsePartyXPCutoff(playersProps.String("PartyXpCutoffMethod", "level")),
		CutoffLevel:   cutoffLevel,
		CutoffPercent: cutoffPercent,
		RateXP:        rateXP,
		RateSP:        rateSP,
	}, nil
}

func provideSpellbookPolicy(paths app.Paths, data *app.Data, log zerolog.Logger) (skill.BookPolicy, error) {
	props, err := config.LoadFile(paths.PlayersConfigPath, log)
	if err != nil {
		return skill.BookPolicy{}, err
	}
	return skill.BookPolicy{
		Table:            data.Spellbooks,
		SPBookNeeded:     props.Bool("SpBookNeeded", true),
		DivineBookNeeded: props.Bool("DivineInspirationSpBookNeeded", true),
	}, nil
}
