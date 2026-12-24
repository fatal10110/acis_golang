package app

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/db"
	"github.com/fatal10110/acis_golang/internal/commons/netutil"
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/classmaster"
	"github.com/fatal10110/acis_golang/internal/gameserver/enchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/augmentation"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
)

// Paths are the files and directories the server reads its config and data
// from, set by the command-line flags.
type Paths struct {
	ConfigPath            string
	LoggingPath           string
	PlayersConfigPath     string
	HexIDPath             string
	GeoConfigPath         string
	GeoCachePath          string
	NpcsConfigPath        string
	ClansConfigPath       string
	EventsConfigPath      string
	SiegeConfigPath       string
	DataRoot              string
	LogRoot               string
	DebugAddr             string
	DebugAllowNonLoopback bool
}

// ConfigFiles is one read of the server's properties files, each parsed
// once: every config loader reads its keys here, so settings loaded together
// come from the same content of a file. Nothing changes it after the read;
// //reload config reads a new one and never touches the boot's.
type ConfigFiles struct {
	Server  *config.Properties
	Players *config.Properties
	NPCs    *config.Properties
	// HexID is the hexid file: the registration the login server confirmed
	// on a previous boot.
	HexID     *config.Properties
	GeoEngine *config.Properties
	Events    *config.Properties
	// Clans and Siege are nil in a //reload config read, which leaves them
	// alone.
	Clans *config.Properties
	Siege *config.Properties
}

// ServerConfig is the server.properties part that sets up the server itself:
// its listener, login link and database, and the world features it enables.
type ServerConfig struct {
	ListenAddr          string
	AcceptFilter        netutil.AcceptFilterConfig
	LoginAddr           string
	Auth                loginlink.Auth
	Database            db.Config
	AllowCursedWeapons  bool
	AllowWater          bool
	AllowBoat           bool
	EnableFallingDamage bool
	UseBlowfishCipher   bool
	TownCombatRule      int
	// CharacterDeleteAfter is DeleteCharAfterDays: how long a deleted
	// character waits before it is purged; zero purges it at once.
	CharacterDeleteAfter time.Duration
}

// GameplayConfig aggregates the gameplay knobs read from the properties
// files. The composition root provides one value instead of one provider per
// key, and consumers take this struct instead of a parameter per knob.
type GameplayConfig struct {
	// RespawnRestoreHP is the fraction of calculated max HP a non-percent
	// revive restores, read from players.properties.
	RespawnRestoreHP   float64
	DeathPenaltyChance int
	MaxBuffsAmount     int
	// PerfectShieldBlockRate is the roll threshold (out of 100) below which a
	// successful shield block upgrades to a perfect block, read from
	// players.properties PerfectShieldBlockRate.
	PerfectShieldBlockRate int
	// MagicFailures is the players.properties MagicFailures switch: when true,
	// magic-damage casts roll resist and may halve or flatten damage.
	MagicFailures bool
	// CancelLesserEffect is the players.properties CancelLesserEffect switch:
	// when true, a newly stacked non-herb effect removes the lower-priority
	// effect it displaces.
	CancelLesserEffect bool
	StoreSkillCooltime bool
	SpawnProtection    time.Duration
	// SkillEnchantSPBookNeeded controls whether enchanting a skill above level
	// 76 also consumes the tree's configured spellbook item, read from
	// players.properties.
	SkillEnchantSPBookNeeded bool
	AutoLearnSkills          bool
	WeightLimitMultiplier    float64
	RegenMultipliers         creature.RegenMultipliers
	InventorySlots           player.InventorySlots
	StorageSlots             player.StorageSlots
	// KarmaPlayerCanTeleport controls whether a karma-carrying player may use a
	// TELEPORT/RECALL-type skill, direct or item-attached, read from
	// players.properties.
	KarmaPlayerCanTeleport bool
	KarmaServiceGates      KarmaServiceGates
	// KarmaPlayerCanTrade controls whether a trade may open while either side
	// carries karma, read from players.properties.
	KarmaPlayerCanTrade bool
	// AllowDelevel controls whether a player death may cost experience/karma at
	// all, read from players.properties.
	AllowDelevel bool
	// RateKarmaExpLost scales the death exp-loss percentage while the dying
	// player carries positive karma, read from server.properties.
	RateKarmaExpLost float64
	DeathDrop        player.DeathDropRules
	// CharacterSelectDelay is the reuse delay shared by one client's
	// character-list actions (delete, restore, select), read from
	// server.properties.
	CharacterSelectDelay time.Duration
	// ServerBypassDelay is the reuse delay between two bypass commands on one
	// client session, read from server.properties.
	ServerBypassDelay time.Duration
	// ManufactureDelay is the reuse delay between two crafts on one client
	// session, read from server.properties.
	ManufactureDelay time.Duration
	// CraftingEnabled switches recipe registration and crafting on, read from
	// players.properties.
	CraftingEnabled bool
	// MultisellDelay is the reuse delay between two multisell exchanges on one
	// client session, read from server.properties.
	MultisellDelay time.Duration
	// ManorDelay is the reuse delay between two seed purchases on one client
	// session, read from server.properties.
	ManorDelay time.Duration
	// RollDiceDelay is the reuse delay between two dice throws on one client
	// session, read from server.properties.
	RollDiceDelay time.Duration
	// SocialDelay is the reuse delay between two emote requests on one client
	// session, read from server.properties.
	SocialDelay time.Duration
	// DropItemDelay is the reuse delay between two item drops on one client
	// session, read from server.properties.
	DropItemDelay time.Duration
	// WarehouseAllowed is server.properties AllowWarehouse: when false, a
	// warehouse deposit request is ignored.
	WarehouseAllowed bool
	// NoSpawns is server.properties NoSpawns: when true, the spawn pass at boot
	// and on //respawnall spawns nothing.
	NoSpawns bool
	// FakeDeathUpProtection is how long, after a Fake Death ends, hostile NPCs
	// do not aggro the player: players.properties PlayerFakeDeathUpProtection.
	FakeDeathUpProtection time.Duration
	// ShowSummonCrest is npcs.properties ShowSummonCrest: when true, a
	// summon's NpcInfo shows its owner's clan and alliance crests, and its owner
	// is sent that NpcInfo too when the summon spawns or lands from a teleport.
	ShowSummonCrest bool
	// SubclassDelay is the reuse delay between two subclass add, change or
	// replace actions, read from server.properties.
	SubclassDelay time.Duration
	// SubclassWithoutQuests lets a subclass be added without its quests, read
	// from players.properties.
	SubclassWithoutQuests bool
	// BlacksmithUseRecipes makes a multisell exchange take the ingredients
	// marked maintainIngredient too, read from players.properties.
	BlacksmithUseRecipes bool
	// AllowDiscardItem lets players other than GMs drop items on the ground,
	// read from server.properties.
	AllowDiscardItem bool
	// LogItems turns the item log on: every add, change and removal of a
	// non-stackable item a player or pet carries is recorded, read from
	// server.properties.
	LogItems bool
	// SpawnMultiplier scales spawn counts, read from npcs.properties
	// SpawnMultiplier.
	SpawnMultiplier float64
	SpawnEvents     []string
	// RandomWalkRate is the NPC random-walk rate, read from npcs.properties
	// RandomWalkRate.
	RandomWalkRate int
	// MaxGeoPathFailCount is the consecutive pathfinding-fail overflow
	// threshold from geoengine.properties MaxGeopathFailCount. Values below
	// 15 floor at 15 so script AI gates still observe the count.
	MaxGeoPathFailCount int
	// DisableRaidCurse switches off the raid curse, read from npcs.properties
	// DisableRaidCurse.
	DisableRaidCurse bool
	// FreeTeleport is npcs.properties FreeTeleport: when true, no NPC
	// destination is charged for.
	FreeTeleport bool
	// ShowNPCCrest is npcs.properties ShowNpcCrest: when true, an NPC's
	// NpcInfo shows the crests of the clan owning the residence it serves.
	ShowNPCCrest bool
	// ShowNPCLevel is npcs.properties ShowNpcLevel: when true, a monster's
	// NpcInfo title starts with its level and, for an aggressive one, a star.
	ShowNPCLevel        bool
	Wyvern              npc.WyvernRules
	RaidMultipliers     npc.RaidMultipliers
	NpcAI               npc.AIConfig
	MaxDriftRange       int
	BossWaits           script.BossWaitTimes
	Enchant             enchant.Config
	Merchant            merchant.Config
	Freight             network.FreightConfig
	AugmentationChances augmentation.Chances
	Admin               AdminConfig
	Chat                ChatConfig
	Petition            petition.Config
	Manor               ManorSettings
	ClassMaster         classmaster.Config
}

// KarmaServiceGates controls whether a karma-carrying player may use a
// shop, gatekeeper or warehouse NPC, read from players.properties.
type KarmaServiceGates struct {
	CanShop, CanUseGK, CanUseWareHouse bool
}

// AdminConfig holds the game-master settings: whether admin commands are
// audited (server.properties GMAudit) and the modes a game master logs in
// with (players.properties GMStartup*): invulnerable, invisible, blocking
// everything, and on the /gmlist list; whether a game master shows the hero
// aura (players.properties GMHeroAura); and the access level every new
// character is granted (players.properties DefaultAccessLevel).
type AdminConfig struct {
	GMAudit               bool
	GMStartupInvulnerable bool
	GMStartupInvisible    bool
	GMStartupBlockAll     bool
	GMStartupAutoList     bool
	GMHeroAura            bool
	DefaultAccessLevel    int
}

// ChatConfig holds the server.properties chat settings: whether chat is
// logged (LogChat), whether bot whispers are dropped (L2WalkerProtection),
// and the per-client reuse delays of the general and shout channels
// (GlobalChatTime), the trade channel (TradeChatTime) and the hero channel
// (HeroVoiceTime), in milliseconds.
type ChatConfig struct {
	LogChat          bool
	WalkerProtection bool
	GlobalDelay      time.Duration
	TradeDelay       time.Duration
	HeroVoiceDelay   time.Duration
}

// ManorSettings are the server.properties manor switches: AllowManor turns
// the seed and harvester items on, RateDropManor multiplies every harvested
// crop count.
type ManorSettings struct {
	Allowed  bool
	CropRate int
}

// NewPlayerConfig is the client link's player settings read from the server
// and gameplay roots. The PvP flag award and the reload-only tables are set
// by the caller.
func NewPlayerConfig(cfg ServerConfig, gameplay GameplayConfig) network.PlayerConfig {
	enchantCfg := gameplay.Enchant
	freightCfg := gameplay.Freight
	return network.PlayerConfig{
		Enchant:                    &enchantCfg,
		RespawnRestoreHP:           gameplay.RespawnRestoreHP,
		DeathPenaltyChance:         gameplay.DeathPenaltyChance,
		MaxBuffsAmount:             gameplay.MaxBuffsAmount,
		ShowNPCLevel:               gameplay.ShowNPCLevel,
		MagicFailures:              gameplay.MagicFailures,
		PerfectShieldBlockRate:     gameplay.PerfectShieldBlockRate,
		SpawnProtection:            gameplay.SpawnProtection,
		SkillEnchantSPBookNeeded:   gameplay.SkillEnchantSPBookNeeded,
		AutoLearnSkills:            gameplay.AutoLearnSkills,
		WeightLimitMultiplier:      gameplay.WeightLimitMultiplier,
		InventorySlots:             gameplay.InventorySlots,
		Regen:                      gameplay.RegenMultipliers,
		StorageSlots:               gameplay.StorageSlots,
		Freight:                    &freightCfg,
		KarmaPlayerCanTeleport:     gameplay.KarmaPlayerCanTeleport,
		KarmaPlayerCanShop:         gameplay.KarmaServiceGates.CanShop,
		KarmaPlayerCanUseGK:        gameplay.KarmaServiceGates.CanUseGK,
		KarmaPlayerCanUseWareHouse: gameplay.KarmaServiceGates.CanUseWareHouse,
		KarmaPlayerCanTrade:        gameplay.KarmaPlayerCanTrade,
		AllowWater:                 cfg.AllowWater,
		EnableFallingDamage:        cfg.EnableFallingDamage,
		AllowDelevel:               gameplay.AllowDelevel,
		RateKarmaExpLost:           gameplay.RateKarmaExpLost,
		DeathDrop:                  gameplay.DeathDrop,
		CharacterSelectDelay:       gameplay.CharacterSelectDelay,
		ServerBypassDelay:          gameplay.ServerBypassDelay,
		CraftingDisabled:           !gameplay.CraftingEnabled,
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
		DiscardItemDisabled:        !gameplay.AllowDiscardItem,
		GMStartupUnlisted:          !gameplay.Admin.GMStartupAutoList,
		GMStartupInvulnerable:      gameplay.Admin.GMStartupInvulnerable,
		GMStartupInvisible:         gameplay.Admin.GMStartupInvisible,
		GMStartupBlockAll:          gameplay.Admin.GMStartupBlockAll,
		GMHeroAura:                 gameplay.Admin.GMHeroAura,
		DefaultAccessLevel:         gameplay.Admin.DefaultAccessLevel,
	}
}
