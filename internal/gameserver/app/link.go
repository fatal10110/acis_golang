package app

import (
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/commons/idfactory"
	"github.com/fatal10110/acis_golang/internal/gameserver/announcement"
	"github.com/fatal10110/acis_golang/internal/gameserver/boat"
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/craft"
	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
	"github.com/fatal10110/acis_golang/internal/gameserver/doors"
	"github.com/fatal10110/acis_golang/internal/gameserver/fence"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/gatekeeper"
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/multisell"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/playersave"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/request"
	"github.com/fatal10110/acis_golang/internal/gameserver/roster"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/shutdown"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/signspriest"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/internal/gameserver/symbolmaker"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// links provides the game client link: its configuration, built from the
// graph, and the link over it.
var links = fx.Provide(
	NewGameClientLinkConfig,
	NewGameClientLink,
)

// LinkDeps is what the game client link configuration is built from, in the
// order the graph resolves it.
type LinkDeps struct {
	fx.In

	Cfg              ServerConfig
	Data             *Data
	Roster           *roster.Roster
	Items            *gamesql.ItemStore
	Shortcuts        *gamesql.ShortcutStore
	Hennas           *gamesql.HennaStore
	RecipeBooks      *gamesql.RecipeBookStore
	Macros           *gamesql.MacroStore
	Bookmarks        *gamesql.BookmarkStore
	Recommendations  *gamesql.RecommendationStore
	Quests           JournalStore
	Scripts          *script.Registry
	Journals         *script.Quests
	Memos            *gamesql.MemoStore
	Subclasses       *gamesql.SubclassStore
	Shops            *merchant.Service
	HTML             *datacache.HTML
	Crests           *datacache.Crests
	Validator        *network.SessionValidator
	Skills           *skillstate.Persistence
	Spellbooks       skill.BookPolicy
	State            *world.State
	WorldObjects     *doors.WorldObjects
	IDs              *idfactory.Allocator
	Ground           *task.GroundItems
	AttackStance     *task.AttackStance
	AI               *task.AI
	PvPFlags         *task.PvPFlags
	Decay            *task.Decay
	PvPOptions       task.PvPFlagOptions
	Positions        *task.PositionUpdates
	PlayerClock      *task.PlayerClock
	GameClock        *task.GameClock
	SevenSigns       *sevensigns.State
	Fest             *festival.Manager
	SignsPriest      signspriest.Config
	OlympiadState    *olympiad.Olympiad
	Heroes           *hero.Manager
	RaidPoints       *raidpoint.Points
	CursedWeapons    *cursedweapon.Manager
	InventoryUpdates *task.InventoryUpdates
	ItemInstances    *task.ItemInstances
	Water            *task.Water
	ShadowItems      *task.ShadowItems
	Autosave         *task.Autosave
	Effects          *network.TaskEffects
	EffectEnv        effect.Env
	Gameplay         GameplayConfig
	Rewards          killreward.Config
	Events           *script.EventBook
	QuestRates       *script.RateBook
	PetCfg           pet.Config
	PetStore         *gamesql.PetStore
	Worker           *persist.Worker
	CharacterSaves   *manager.CharacterSaves
	PlayerSaves      *playersave.Service
	ItemWrites       *persist.Order
	Pool             *sim.Pool
	Relations        *relation.Manager
	Petitions        *petition.Manager
	Characters       *gamesql.CharacterStore
	Clans            *clan.Service
	Castles          *castle.Manager
	CastleManor      *castlemanor.Manager
	Sieges           *siege.Engine
	Board            CommunityBoard
	Announcements    *announcement.Registry
	SchemeBuffer     *schemebuffer.Manager
	Couples          *wedding.Manager
	LotteryState     *lottery.Lottery
	FishChamp        *fishchamp.Championship
	DerbyTrack       *derby.Track
	Fleet            *boat.Fleet
	HallFunctions    *clanhall.Functions
	Halls            *clanhall.Halls
	Clocks           Clocks
	Log              zerolog.Logger
	BossZones        *gamesql.BossZoneStore
	Links            *LoginLinks
	GMAudit          GMAuditLog
	ItemLog          ItemLog
	ChatLog          ChatLog
	Reloads          network.DataReloads
	LoginStatus      *loginlink.Status
	Shutdown         *shutdown.Countdown

	Inventory  *inventory.Service
	Trades     *request.Book
	Parties    *network.Parties
	Duels      *network.Duels
	Craft      *craft.Service
	Symbols    *symbolmaker.Service
	Gatekeeper *gatekeeper.Service
	Multisell  *multisell.Service
}

// NewGameClientLinkConfig returns the game client link's configuration.
func NewGameClientLinkConfig(d LinkDeps) network.GameClientLinkConfig {
	playerConfig := LinkPlayerConfig(d.Cfg, d.Gameplay, d.PvPOptions)
	return network.GameClientLinkConfig{
		Flow:          d.flowConfig(),
		Belongings:    d.belongingsConfig(),
		Combat:        d.combatConfig(),
		Summoning:     d.summoningConfig(),
		Enchanting:    network.EnchantingConfig{ArmorSets: d.Data.ArmorSets},
		Effects:       d.EffectEnv,
		LoginLink:     d.Links.ForClients,
		Roster:        d.Roster,
		Subclasses:    d.Subclasses,
		Inventory:     d.Inventory,
		Trades:        d.Trades,
		Parties:       d.Parties,
		Duels:         d.Duels,
		Craft:         d.Craft,
		Symbols:       d.Symbols,
		Gatekeeper:    d.Gatekeeper,
		Multisell:     d.Multisell,
		Merchant:      d.Shops,
		Multisells:    d.Data.Multisells,
		Templates:     d.Data.Players,
		ItemTemplates: d.Data.Items,
		HTML:          d.HTML,
		Crests:        d.Crests,
		Skills:        d.Skills,
		Spellbooks:    d.Spellbooks,
		SkillTrees:    d.Data.Trees,
		CursedRuntime: d.CursedWeapons,
		World:         d.State,
		NPCs:          d.Data.NPCs,
		Doors:         d.WorldObjects,
		Geo:           move.NewGeo(d.Data.Geo, d.Data.Finder),
		GeoBugs:       d.Data.GeoBugs,
		Zones:         d.Data.Zones,
		IDs:           d.IDs,
		Fences:        fence.NewManager(d.Data.Geo, d.State, d.IDs),
		Positions:     d.Positions,
		GameClock:     d.GameClock,
		SevenSigns:    d.SevenSigns,
		Festival:      d.Fest,
		SignsPriest:   &d.SignsPriest,
		Olympiad:      d.OlympiadState,
		Heroes:        d.Heroes,
		RaidPoints:    d.RaidPoints,
		Water:         d.Water,
		ShadowItems:   d.ShadowItems,

		Persist:          d.Worker,
		CharacterSaves:   d.CharacterSaves,
		PlayerSaves:      d.PlayerSaves,
		ItemWrites:       d.ItemWrites,
		Queues:           d.Pool,
		Restarts:         d.Data.Restarts,
		ClanHallData:     d.Data.ClanHalls,
		CastleData:       d.Data.Castles,
		Observers:        d.Data.Observers,
		Levels:           d.Data.Levels,
		Admin:            d.Data.Admin,
		GMAudit:          d.GMAudit.Enabled(d.Gameplay.Admin.GMAudit),
		ItemLog:          d.ItemLog.Enabled(d.Gameplay.LogItems),
		Chat:             d.chatConfig(),
		PlayerConfig:     playerConfig,
		DisableRaidCurse: d.Gameplay.DisableRaidCurse,
		ShowNPCCrest:     d.Gameplay.ShowNPCCrest,
		ShowSummonCrest:  d.Gameplay.ShowSummonCrest,
		Wyvern:           &d.Gameplay.Wyvern,
		Macros:           d.Macros,
		Bookmarks:        d.Bookmarks,
		Recommendations:  d.Recommendations,
		Quests:           d.Quests,
		Scripts:          d.Scripts,
		Journals:         d.Journals,
		Memos:            d.Memos,
		ClassMaster:      d.Gameplay.ClassMaster,
		Log:              d.Log,

		Augmentations:       d.Data.Augmentations,
		AugmentationChances: d.Gameplay.AugmentationChances,
		Manor:               ManorConfig(d.Gameplay.Manor, d.Data),
		Fish:                d.Data.Fish,

		Relations:      d.Relations,
		Characters:     d.Characters,
		Clans:          d.Clans,
		Castles:        d.Castles,
		CastleManor:    d.CastleManor,
		Sieges:         d.Sieges,
		AccessLevels:   d.Characters,
		CharacterEdits: d.Characters,
		Punishments:    d.Characters,
		Petitions:      d.Petitions,

		Board:               d.Board.Config,
		Mailbox:             d.Board.Mailbox,
		Forums:              d.Board.Forums,
		Favorites:           d.Board.Favorites,
		ShowServerNews:      d.Board.ShowServerNews,
		Announcements:       d.Announcements,
		SchemeBuffer:        d.SchemeBuffer,
		Wedding:             d.Couples,
		Lottery:             d.LotteryState,
		FishingChampionship: d.FishChamp,
		Derby:               d.DerbyTrack,
		Boats:               d.Fleet,

		ClanHallFunctions: d.HallFunctions,
		ClanHalls:         d.Halls,

		Reloads:     d.Reloads,
		KillRewards: d.Rewards.Settings,
		Events:      d.Events,
		QuestRates:  d.QuestRates,
		BossZones:   d.BossZones,

		Shutdown:    d.Shutdown,
		LoginStatus: d.LoginStatus,
	}
}

// flowConfig is the character flow part of the link config.
func (d *LinkDeps) flowConfig() network.CharacterFlowConfig {
	return network.CharacterFlowConfig{
		Validator:   d.Validator,
		NoCipher:    !d.Cfg.UseBlowfishCipher,
		PlayerClock: d.PlayerClock,
		Autosave:    d.Autosave,
	}
}

// belongingsConfig is the item, shortcut, henna and recipe part of the link
// config.
func (d *LinkDeps) belongingsConfig() network.BelongingsConfig {
	return network.BelongingsConfig{
		Items:            d.Items,
		Shortcuts:        d.Shortcuts,
		Hennas:           d.Hennas,
		HennaTable:       d.Data.Hennas,
		RecipeBooks:      d.RecipeBooks,
		GroundItems:      d.Ground,
		InventoryUpdates: d.InventoryUpdates,
		ItemInstances:    d.ItemInstances,
		ItemEntries:      d.Clocks.ItemEntries,
	}
}

// combatConfig is the combat part of the link config.
func (d *LinkDeps) combatConfig() network.CombatConfig {
	return network.CombatConfig{
		AttackStance: d.AttackStance,
		AI:           d.AI,
		PvPFlags:     d.PvPFlags,
		HealSps:      d.Data.HealSps,
	}
}

// summoningConfig is the pet and servitor part of the link config.
func (d *LinkDeps) summoningConfig() network.SummoningConfig {
	return network.SummoningConfig{
		Items:  d.Data.SummonItems,
		Store:  d.PetStore,
		Config: d.PetCfg,
		Decay:  d.Decay,
	}
}

// chatConfig is the chat part of the link config.
func (d *LinkDeps) chatConfig() network.ChatConfig {
	return network.ChatConfig{
		Log:              d.ChatLog.Enabled(d.Gameplay.Chat.LogChat),
		WalkerProtection: d.Gameplay.Chat.WalkerProtection,
		GlobalDelay:      d.Gameplay.Chat.GlobalDelay,
		TradeDelay:       d.Gameplay.Chat.TradeDelay,
		HeroVoiceDelay:   d.Gameplay.Chat.HeroVoiceDelay,
	}
}

// LinkPlayerConfig is the client link's player settings at boot and on
// //reload config: the roots' mapping plus the PvP flag options.
func LinkPlayerConfig(cfg ServerConfig, gameplay GameplayConfig, pvpOptions task.PvPFlagOptions) network.PlayerConfig {
	pc := NewPlayerConfig(cfg, gameplay)
	pc.AwardPKKillPVPPoint = pvpOptions.AwardPKKillPVPPoint
	return pc
}

// ManorConfig is the manor the game client link reads.
func ManorConfig(settings ManorSettings, data *Data) network.ManorConfig {
	return network.ManorConfig{
		Allowed:  settings.Allowed,
		CropRate: settings.CropRate,
		Seeds:    data.Manors,
		Areas:    data.ManorAreas,
	}
}

// NewGameClientLink builds the game client link from cfg, and points the
// effects' shadow item expiry and the world objects' regeneration at it.
func NewGameClientLink(cfg network.GameClientLinkConfig, effects *network.TaskEffects, objs *doors.WorldObjects) (*network.GameClientLink, error) {
	link, err := network.NewGameClientLink(cfg)
	if err != nil {
		return nil, err
	}
	if effects != nil {
		effects.SetShadowItemExpiry(link.ExpireShadowItem)
	}
	objs.SetRegenSettings(link.PlayerRules())
	return link, nil
}
