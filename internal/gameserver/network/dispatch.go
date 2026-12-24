package network

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/inorder"
	"github.com/fatal10110/acis_golang/internal/gameserver/access"
	"github.com/fatal10110/acis_golang/internal/gameserver/announcement"
	"github.com/fatal10110/acis_golang/internal/gameserver/augment"
	"github.com/fatal10110/acis_golang/internal/gameserver/bbs"
	"github.com/fatal10110/acis_golang/internal/gameserver/boat"
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/classmaster"
	"github.com/fatal10110/acis_golang/internal/gameserver/craft"
	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
	"github.com/fatal10110/acis_golang/internal/gameserver/duel"
	enchantflow "github.com/fatal10110/acis_golang/internal/gameserver/enchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/fence"
	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/gatekeeper"
	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	invops "github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/armorset"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/augmentation"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/fish"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/grounditem"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/observer"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	hallmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/restart"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/multisell"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/party"
	"github.com/fatal10110/acis_golang/internal/gameserver/partymatch"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/playersave"
	"github.com/fatal10110/acis_golang/internal/gameserver/punish"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/rename"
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
	gamecipher "github.com/fatal10110/acis_golang/shared/cipher"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/model/henna"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelmultisell "github.com/fatal10110/acis_golang/shared/model/multisell"
	"github.com/fatal10110/acis_golang/shared/model/recipe"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/model/travel"
	"github.com/rs/zerolog"
)

// itemStore writes item rows from states the caller copied while it owned
// the instances: the write runs on a persistence lane, after the queue task
// that produced it has moved on (applyPersistActions). WriteBatch lands all
// of its rows in one transaction or none of them.
type itemStore interface {
	ListByOwner(ctx context.Context, ownerID int32) ([]*item.Instance, error)
	ListByOwnerAndLocations(ctx context.Context, ownerID int32, locs ...item.Location) ([]*item.Instance, error)
	WriteBatch(ctx context.Context, batch item.FlushBatch) error
	DeleteOwned(ctx context.Context, ownerID, objectID int32) (bool, error)
	SetEnchantOwned(ctx context.Context, ownerID, objectID int32, enchant int) (bool, error)
}

type shortcutStore interface {
	ListByOwner(ctx context.Context, ownerID int32, classIndex int) ([]shortcut.Shortcut, error)
	Save(ctx context.Context, ownerID int32, classIndex int, sc shortcut.Shortcut) error
	Delete(ctx context.Context, ownerID int32, classIndex int, slot, page int32) error
}

type hennaStore interface {
	ListByOwner(ctx context.Context, ownerID int32, classIndex int) ([]henna.Row, error)
	Insert(ctx context.Context, ownerID int32, classIndex, symbolID, slot int) error
	Delete(ctx context.Context, ownerID int32, classIndex, slot int) error
}

// subclassStore is the character_subclasses persistence a class change
// writes. Satisfied by *sql.SubclassStore.
type subclassStore interface {
	Insert(ctx context.Context, charID int32, sub player.SubClass) error
	Replace(ctx context.Context, charID int32, sub player.SubClass) error
}

// recipeBookStore reads and writes the character_recipebook rows of one
// player's recipe book.
type recipeBookStore interface {
	ListByOwner(ctx context.Context, ownerID int32) ([]int, error)
	Insert(ctx context.Context, ownerID int32, recipeID int) error
	Delete(ctx context.Context, ownerID int32, recipeID int) error
}

// AttackStanceTracker owns combat-stance membership. It is exported so the
// behavior harness can substitute one without redeclaring the contract.
type AttackStanceTracker interface {
	Add(task.AttackStanceActor)
	Remove(task.AttackStanceActor) bool
	InAttackStance(task.AttackStanceActor) bool
}

type idAllocator interface {
	NextID() (int32, error)
}

type groundItemDropper interface {
	Drop(*grounditem.Item, task.DropOptions)
	Remove(*grounditem.Item)
	SetKept(func(itemID int32, x, y, z int) bool)
	Each(func(*grounditem.Item))
}

const (
	crystallizeSkillID              = 248
	dropInteractionDistance         = 150
	groundPickupInteractionDistance = 36
)

// PlayerConfig bundles the primitive server/players.properties-derived
// gameplay flags GameClientLink needs, so its constructor doesn't grow one
// bool/float parameter per config key.
type PlayerConfig struct {
	// Enchant holds the scroll-of-enchant rates and limits; nil uses the
	// shipped defaults.
	Enchant               *enchantflow.Config
	WeightLimitMultiplier float64
	// InventorySlots is the base player inventory slot count by race.
	InventorySlots player.InventorySlots
	// StorageSlots is the base warehouse, freight, private store and recipe
	// book size.
	StorageSlots player.StorageSlots
	// Regen scales the base HP, MP and CP regeneration of every creature
	// that is not raid related: the characters, their summons, the NPCs
	// and the doors.
	Regen creature.RegenMultipliers
	// Freight holds the freight service settings; nil uses the shipped
	// defaults.
	Freight *FreightConfig
	// AllowWater controls whether entering a water zone starts the
	// drowning breath-gauge countdown at all.
	AllowWater          bool
	EnableFallingDamage bool
	// RespawnRestoreHP is the fraction of calculated max HP a non-percent
	// revive restores.
	RespawnRestoreHP float64
	// DeathPenaltyChance is the percentage chance for a non-karma player to
	// receive a death-penalty level.
	DeathPenaltyChance int
	SpawnProtection    time.Duration
	// SkillEnchantSPBookNeeded controls whether enchanting a skill above
	// level 76 also consumes the tree's configured spellbook item.
	SkillEnchantSPBookNeeded bool
	// AutoLearnSkills grants every available class skill on a level refresh.
	AutoLearnSkills bool
	// KarmaPlayerCanTeleport controls whether a karma-carrying player may
	// use a TELEPORT/RECALL-type skill, direct or item-attached.
	KarmaPlayerCanTeleport bool
	// KarmaPlayerCanShop, KarmaPlayerCanUseGK and KarmaPlayerCanUseWareHouse
	// let a karma-carrying player use a shop, gatekeeper or warehouse NPC;
	// when one is off, that NPC answers with its refusal page if it has
	// one.
	KarmaPlayerCanShop         bool
	KarmaPlayerCanUseGK        bool
	KarmaPlayerCanUseWareHouse bool
	// KarmaPlayerCanTrade controls whether a trade may be requested while
	// either side carries karma.
	KarmaPlayerCanTrade bool
	AwardPKKillPVPPoint bool
	// PerfectShieldBlockRate is the roll threshold (out of 100) below which
	// a successful shield block upgrades to a perfect block.
	PerfectShieldBlockRate int
	// AllowDelevel controls whether a player death may cost experience/karma
	// at all.
	AllowDelevel bool
	// RateKarmaExpLost scales the death exp-loss percentage while the dying
	// player carries positive karma.
	RateKarmaExpLost float64
	// DeathDrop is what a player's death may cost it in items; the zero
	// value drops nothing.
	DeathDrop player.DeathDropRules
	// CharacterSelectDelay is the reuse delay shared by the character-list
	// actions (delete, restore, select) on one client session.
	CharacterSelectDelay time.Duration
	// ServerBypassDelay is the reuse delay between two bypass commands on
	// one client session.
	ServerBypassDelay time.Duration
	// MaxBuffsAmount is the base non-toggle, non-seven-signs buff-slot
	// count every character starts with. Known Divine Inspiration levels
	// add on top of this at MaxBuffCount time.
	MaxBuffsAmount int
	// MagicFailures makes magic-damage casts roll for a half or full resist.
	MagicFailures bool
	// DiscardItemDisabled is server.properties AllowDiscardItem inverted, so
	// the zero value lets players drop items as the shipped config does.
	DiscardItemDisabled bool
	// GMStartupUnlisted is players.properties GMStartupAutoList inverted, so
	// the zero value lists a game master that logs in, as the shipped config
	// does.
	GMStartupUnlisted bool
	// GMStartupInvulnerable, GMStartupInvisible and GMStartupBlockAll are
	// players.properties's same-named keys: a game master logs in
	// invulnerable, invisible, or blocking everything.
	GMStartupInvulnerable bool
	GMStartupInvisible    bool
	GMStartupBlockAll     bool
	// GMHeroAura is players.properties GMHeroAura: a game master shows the
	// hero aura.
	GMHeroAura bool
	// DefaultAccessLevel is players.properties DefaultAccessLevel: the access
	// level every new character is granted.
	DefaultAccessLevel int
	// CraftingDisabled is players.properties CraftingEnabled inverted, so
	// the zero value keeps crafting on as the shipped config does.
	CraftingDisabled bool
	// ManufactureDelay is the reuse delay between two crafts on one client
	// session.
	ManufactureDelay time.Duration
	// MultisellDelay is the reuse delay between two multisell exchanges on
	// one client session.
	MultisellDelay time.Duration
	// ManorDelay is the reuse delay between two seed purchases on one
	// client session.
	ManorDelay time.Duration
	// RollDiceDelay is the reuse delay between two dice throws on one
	// client session.
	RollDiceDelay time.Duration
	// SocialDelay is the reuse delay between two emote requests on one
	// client session.
	SocialDelay time.Duration
	// DropItemDelay is the reuse delay between two item drops on one
	// client session.
	DropItemDelay time.Duration
	// WarehouseDisabled is server.properties AllowWarehouse inverted: when
	// set, a warehouse deposit request is ignored without being read.
	WarehouseDisabled bool
	// FakeDeathUpProtection is how long, after a Fake Death ends, hostile
	// NPCs do not aggro the player.
	FakeDeathUpProtection time.Duration
	// SubclassDelay is the reuse delay between two subclass add, change or
	// replace actions of one player.
	SubclassDelay time.Duration
	// SubclassWithoutQuests lets a subclass be added without the quests it
	// otherwise needs.
	SubclassWithoutQuests bool
	// KeepMaintainedIngredients is players.properties BlacksmithUseRecipes
	// inverted, so the zero value takes every ingredient as the shipped
	// config does.
	KeepMaintainedIngredients bool
	// KillRewards, when set, are the kill reward settings to put in force
	// whole with the rest: the rates, the auto-loot, the party range party
	// loot reads too, and the multiple item drop rule every item creation
	// reads. Nil leaves the ones in force as they are.
	KillRewards *killreward.Settings
	// Events, when set, are the event settings the event quests read, put
	// in force whole with the rest. Nil leaves the ones in force as they
	// are.
	Events *script.EventRules
	// QuestRates, when set, are the quest drop and reward rates the
	// scripts read, put in force whole with the rest. Nil leaves the ones
	// in force as they are.
	QuestRates *script.Rates
	// PvPFlagTimes, when set, are the PvP flag durations //reload config
	// puts in force whole: a flag started afterwards lasts the new
	// duration, one already running keeps its deadline. Nil leaves the ones
	// in force as they are.
	PvPFlagTimes *task.PvPFlagTimes
	// NPCLimits, when set, are the NPC base buff-slot count and drift range
	// //reload config puts in force whole for every NPC, those already in
	// the world included. Nil leaves the ones in force as they are.
	NPCLimits *npc.Limits
	// ShowNPCLevel is npcs.properties ShowNpcLevel: when true, a monster's
	// NpcInfo title starts with its level and, when it is aggressive, a
	// star. An NpcInfo already sent keeps the title it had.
	ShowNPCLevel bool
}

// GameClientLink accepts and drives connections from Interlude game
// clients: the VersionCheck/cipher handshake, session-key validation
// against the login server, character list/create/delete/restore, and
// character select through to world entry.
type GameClientLink struct {
	// clients is the process-owned account-to-connection registry: a second
	// AuthLogin for an account already claimed evicts the prior connection
	// instead of being rejected.
	clients       *ClientRegistry
	loginLink     func() LoginLink
	roster        *roster.Roster
	subclasses    subclassStore
	craft         *craft.Service
	merchant      *merchant.Service
	symbols       *symbolmaker.Service
	gatekeeper    *gatekeeper.Service
	multisell     *multisell.Service
	multisells    *modelmultisell.Table // the lists multisell sells from; //reload multisell swaps them
	augment       *augment.Service
	templates     *player.TemplateTable
	itemTemplates *item.Table
	// armorSets is the loaded armor set data //item set lists and grants.
	armorSets  *armorset.Table
	html       *datacache.HTML
	crests     *datacache.Crests
	skills     *skillstate.Persistence
	spellbooks modelskill.BookPolicy
	skillTrees *modelskill.Trees
	cursed     *cursedweapon.Manager // the cursed weapons' lifecycle; nil when disabled
	world      *world.State
	npcs       *npc.Table
	// movies holds the camera shots //sequence records for //movie, shared
	// by every game master.
	movies movieBoard
	doors  WorldDoors
	geo    Geodata
	// geoBugs saves //geo bug reports; nil when no report log is
	// configured.
	geoBugs     *engine.BugLog
	zones       *zone.Index
	ids         idAllocator
	effects     effect.Env
	positions   *task.PositionUpdates
	gameClock   *task.GameClock
	shutdown    *shutdown.Countdown
	loginStatus LoginStatus
	sevenSigns  *sevensigns.State
	festival    *festival.Manager
	olympiad    *olympiad.Olympiad
	heroes      *hero.Manager
	raidPoints  *raidpoint.Points
	water       *task.Water
	shadowItems *task.ShadowItems
	// persist runs this link's database writes for detached players, pets
	// and containers on per-owner lanes.
	persist *persist.Worker
	// itemWrites orders the writes of one items row against each other, which
	// the lanes alone cannot: a row outlives its owner's lane (see
	// applyPersistActions).
	itemWrites  *persist.Order
	persistWait time.Duration
	// charSaves holds the character saves a session's end could not land,
	// for a retry; nil drops them, logged.
	charSaves *manager.CharacterSaves
	// saves writes this link's players, their pets and their containers.
	saves        *playersave.Service
	queues       Queues
	restarts     *restart.Table
	observers    *observer.Table
	clanHallData *hallmodel.Table
	castleData   *castledata.Table
	levels       *player.LevelTable
	admin        *admin.Data
	// playerSettings holds the PlayerConfig in force; //reload config
	// swaps it whole, so each read sees one config or the other.
	playerSettings atomic.Pointer[PlayerConfig]
	// playerRules holds the rules every character and summon reads, from
	// the PlayerConfig in force; //reload config sets them with it.
	playerRules *player.RuleBook
	// killRewards holds the kill reward settings in force, shared with the
	// kill rewards and the scripts; //reload config sets them whole.
	killRewards *killreward.Book
	// events holds the event settings in force, shared with the scripts;
	// //reload config sets them whole.
	events *script.EventBook
	// questRates holds the quest rates in force, shared with the scripts;
	// //reload config sets them whole.
	questRates       *script.RateBook
	disableRaidCurse bool
	showNPCCrest     bool
	showSummonCrest  bool
	wyvern           npc.WyvernRules
	inventory        *invops.Service
	trades           *request.Book
	parties          *partyRegistry
	groupNotices     inorder.Delivery[groupNotice]
	rooms            *roomRegistry
	duels            *duelRegistry
	partyPositions   partyPositions
	clans            *clan.Service
	castles          *castle.Manager
	castleManor      *castlemanor.Manager
	sieges           *siege.Engine
	clanWarehouses   invops.ClanWarehouses
	flow             characterFlow
	belongings       belongings
	enchanting       enchanting
	summoning        summoning
	combat           combat
	log              zerolog.Logger
	// rejects reports broadcast source frames no recipient copy can be made
	// of, rate-limited across the whole link.
	rejects *frameRejectReporter

	// now supplies wall time for packet accounting; nil falls back to
	// time.Now at the call site. Overridden in tests for deterministic
	// flood windows.
	now func() time.Time

	// readIdleTimeout overrides the established-session read deadline of
	// every session it opens; nil keeps the default (Session.readTimeout).
	readIdleTimeout func() time.Duration

	// olympiadDraw is the random source of the Olympiad's draws and of the
	// spot its competitors return to; nil uses the random source.
	olympiadDraw func(n int) int

	// fishing is the fish table and dice a cast line draws from; see
	// fishing.go.
	fishing fishingDeps

	// board is the community board; see community_board.go.
	board communityBoard

	// relations and characters back the friend and block lists; see
	// friends.go.
	relations  *relation.Manager
	characters characterDirectory
	// access changes the access levels players play under.
	access *access.Service
	// characterEdits stores the character fields admin commands change at
	// once; nil keeps them in memory only. See admin_set.go.
	characterEdits characterEditStore
	// punishments runs the chat bans and jail terms; see punishment.go.
	punishments *punish.Service
	// renames gives players other names.
	renames *rename.Service
	// macros persists each player's macro list; see macro.go.
	macros macroStore
	// bookmarks persists the game masters' //bk bookmarks; nil keeps them
	// in memory only. See admin_bookmark.go.
	bookmarks bookmarkStore
	// recommendations persists who recommended whom and the counters; see
	// recommendation.go.
	recommendations recommendationStore
	// recommendGate orders recommendations against the daily refresh; see
	// RefreshDailyRecommendations.
	recommendGate sync.RWMutex
	// recommendDays orders the daily refresh and the recommendations' writes
	// when either is held; see recommendation_ledger.go.
	recommendDays recommendLedger
	// quests reads the quest journals selections load; scripts resolves
	// their quest names. See quest.go.
	quests   questStore
	scripts  scriptRegistry
	journals questJournals
	// memos reads and writes the scripts' memos; see tutorial.go.
	memos memoStore
	// gms is the online game-master roster /gmlist reads and petitions
	// notify.
	gms admin.GMList
	// petitions holds the petitions players send the game masters; see
	// petition.go.
	petitions *petition.Manager
	// gmAudit records every admin command run; the zero logger records
	// nothing.
	gmAudit zerolog.Logger
	// itemLog records every change to a non-stackable item a player or pet
	// carries; the zero logger records nothing.
	itemLog zerolog.Logger
	// chat is the chat settings: log, bot filter and reuse delays.
	chat ChatConfig
	// announcements are the server announcements: read at login, repeated
	// on their schedules and managed by //announce.
	announcements *announcement.Registry
	schemeBuffer  *schemebuffer.Manager
	lottery       *lottery.Lottery
	// signsPriest runs the Seven Signs priests' dialog.
	signsPriest *signspriest.Service
	// hallFunctions are the functions the clan halls rent.
	hallFunctions *clanhall.Functions
	// halls are the clan halls' owners, leases and auctions; nil holds no
	// auction.
	halls *clanhall.Halls
	// fishChamp is the fishing championship; a disabled one keeps no
	// ranking.
	fishChamp *fishchamp.Championship
	// wedding holds the couples and runs the marriage requests.
	wedding *wedding.Manager
	// siegeBanishing holds the players (*livePlayer) thrown off a castle
	// battlefield as its siege starts, until their teleport has run.
	siegeBanishing sync.Map
	// derby is the monster race track the race managers answer for; nil
	// runs no race.
	derby *derby.Track
	// boats is the scheduled boat fleet //reload boat rebuilds; nil has
	// no reload.
	boats *boat.Fleet
	// fences are the fences the admin fence commands place and remove.
	fences *fence.Manager
	// npcSpawns is the live NPC population the admin spawn commands use;
	// see SetNpcSpawns.
	npcSpawns atomic.Pointer[manager.Npcs]
	// debugMoves holds the creatures //show move and //show path toggled
	// on.
	debugMoves debugMoves
	// showPageFiles is the //show html toggle, one for every game master:
	// while set, a game master shown a page set from a datapack file is
	// told the file's name first.
	showPageFiles atomic.Bool
	// spawnAll runs one //unspawnall or //respawnall at a time, so two
	// game masters respawning at once cannot leave both new populations
	// in the world.
	spawnAll sync.Mutex
	// manor is what the seed and harvester items read.
	manor ManorConfig
	// classMaster is the class manager mod's settings.
	classMaster classmaster.Config
	// reloads re-read the data tables //reload and //respawnall name; see
	// admin_reload.go.
	reloads reloadRegistry
	// bossZones keeps who may enter the boss zones across a zone reload;
	// nil keeps nobody.
	bossZones BossZoneStore
	// stadiums are the stadium zones of the zone set the link holds, in
	// stadium order; see stadiumZones.
	stadiums atomic.Pointer[stadiumZoneSet]
	// zonePulses runs the effect and damage zones' pulses, those of every
	// zone set the link wired.
	zonePulses *sim.Queue
}

// AIRegistry owns recurring actor-AI registrations.
type AIRegistry interface {
	Add(task.AIActor)
	Remove(task.AIActor)
}

// Queues creates the queue one live actor's work runs on; id names it in
// logs.
type Queues interface {
	NewQueue(id string) *sim.Queue
}

// GameClientLinkConfig contains the collaborators required by GameClientLink.
type GameClientLinkConfig struct {
	// Flow is what the character flow, from AuthLogin to detach, runs on.
	Flow CharacterFlowConfig
	// Belongings is what characters own and carry: item, shortcut, henna
	// and recipe book rows, ground items and inventory update tasks.
	Belongings BelongingsConfig
	// Combat is what attacks, casts and PvP run on: attack stances, AI
	// registrations, PvP flags and the spiritshot heal corrections.
	Combat CombatConfig
	// Summoning is what pets and servitors are called out with: summon
	// items, pet rows and settings, their dice and feeding pace, and the
	// corpse decay.
	Summoning SummoningConfig
	// Enchanting is what item enchants roll and grant: the enchant and
	// skill-enchant dice and the armor sets.
	Enchanting EnchantingConfig
	LoginLink  func() LoginLink
	Roster     *roster.Roster
	// Subclasses writes the subclass rows a village master's subclass
	// commands add and replace.
	Subclasses subclassStore
	// Recipes is the loaded recipe table; nil loads none, so every recipe
	// request is dropped.
	Recipes  *recipe.Table
	Merchant *merchant.Service // nil: every buylist is unknown
	// Multisells is the loaded multisell table; nil loads none, so no list
	// opens.
	Multisells    *modelmultisell.Table
	Templates     *player.TemplateTable
	ItemTemplates *item.Table
	HTML          *datacache.HTML
	Crests        *datacache.Crests
	Skills        *skillstate.Persistence
	Spellbooks    modelskill.BookPolicy
	SkillTrees    *modelskill.Trees
	CursedRuntime *cursedweapon.Manager // the cursed weapons' lifecycle; nil when disabled
	World         *world.State
	NPCs          *npc.Table
	Doors         WorldDoors
	Geo           Geodata
	// GeoBugs saves game masters' geodata bug reports; nil saves none.
	GeoBugs *engine.BugLog
	Zones   *zone.Index
	IDs     idAllocator
	// Fences are the fences //spawnfence places; without them the link
	// places fences on no geodata.
	Fences    *fence.Manager
	Effects   effect.Env // Activity required: without it no effect expires
	Positions *task.PositionUpdates
	// GameClock is the server's in-game clock; CharSelected reports its
	// current minute of day. Nil is tolerated (tests) and reports 0.
	GameClock *task.GameClock
	// SevenSigns owns the event calendar; EnterWorld reports the active
	// period's system message. It is required.
	SevenSigns *sevensigns.State
	// Festival keeps the Festival of Darkness scores and schedule the
	// record's festival page and the festival guides read. It is
	// required.
	Festival *festival.Manager
	// SignsPriest is the events.properties Seven Signs settings the
	// priests' dialog reads; nil reads the shipped ones.
	SignsPriest *signspriest.Config
	Water       *task.Water
	ShadowItems *task.ShadowItems
	// Persist runs detach, pet and container saves; nil writes inline.
	Persist *persist.Worker
	// ItemWrites orders one items row's writes; the item persistence task
	// shares it, since it writes the same rows.
	ItemWrites *persist.Order
	// PersistWait bounds how long a connection waits for queued saves before
	// reading rows back; zero means LivePlayerPersistWait.
	PersistWait time.Duration
	// CharacterSaves holds the character saves a session's end could not
	// land and writes them again; nil drops a failed one, logged.
	CharacterSaves *manager.CharacterSaves
	// PlayerSaves writes players as they leave, and their departing pets and
	// containers. Required.
	PlayerSaves *playersave.Service
	// Olympiad holds the nobles' Olympiad records. Nil is tolerated
	// (tests) and holds none.
	Olympiad *olympiad.Olympiad
	// Heroes holds the heroes. Nil is tolerated (tests): nobody is a hero
	// and none can be elected or claim the status.
	Heroes *hero.Manager
	// RaidPoints holds the players' raid points. Nil is tolerated (tests):
	// kills credit none and every record reads empty.
	RaidPoints *raidpoint.Points
	// Queues creates each live player's queue, which its in-world packet
	// handlers, timers and periodic ticks run on. Required.
	Queues       Queues
	Restarts     *restart.Table
	ClanHallData *hallmodel.Table  // owner restart spawns; nil restarts to town
	CastleData   *castledata.Table // owner restart spawns; nil restarts to town
	// Observers are the viewpoints broadcasting towers offer; nil offers
	// none.
	Observers    *observer.Table
	Levels       *player.LevelTable
	Admin        *admin.Data
	PlayerConfig PlayerConfig
	// DisableRaidCurse is npcs.properties DisableRaidCurse: when true, raid
	// petrification and anti-strider curses never apply.
	DisableRaidCurse bool
	// ShowNPCCrest is npcs.properties ShowNpcCrest: when true, an NPC's
	// NpcInfo shows the clan and alliance crests of the clan owning the
	// residence it serves.
	ShowNPCCrest bool
	// ShowSummonCrest is npcs.properties ShowSummonCrest: when true, a
	// summon's NpcInfo shows its owner's clan and alliance crests, and its
	// owner is sent that NpcInfo too when the summon spawns or lands from a
	// teleport.
	ShowSummonCrest bool
	// Wyvern is the npcs.properties wyvern ride settings; nil reads their
	// defaults.
	Wyvern *npc.WyvernRules
	// Teleports and InstantTeleports are the destinations civilian NPCs
	// offer; nil offers none. FreeTeleport is npcs.properties FreeTeleport:
	// when true, no destination is charged for. TeleportClock is the local
	// wall clock the weekend half-price hours are read from; nil means
	// time.Now.
	Teleports        travel.TeleportTable
	InstantTeleports travel.InstantTable
	FreeTeleport     bool
	TeleportClock    func() time.Time
	Log              zerolog.Logger
	// Now supplies the clock packet accounting uses to bucket received
	// frames into flood windows; nil means time.Now.
	Now func() time.Time
	// ReadIdleTimeout, when set, supplies how long an authenticated client
	// may stay silent before the server closes its connection with
	// ServerClose. It is read before every wait for the next frame; nil, or
	// a value not above zero, means 15 minutes.
	ReadIdleTimeout func() time.Duration
	// TradeClock times every pending request out (direct trade, party,
	// command channel, party room and friend invitations, and the marriage
	// requests of the default wedding manager); nil means time.Now.
	TradeClock func() time.Time
	// Relations holds the friend and block lists; nil starts with none and
	// keeps what changes in memory only.
	Relations *relation.Manager
	// Characters finds characters, online or not, by name and id for the
	// friend and block commands; nil finds none.
	Characters characterDirectory
	// AccessLevels stores the access levels admin commands change; nil
	// keeps them in memory only and finds no offline character.
	AccessLevels access.Store
	// CharacterEdits stores the character fields admin commands change at
	// once; nil keeps them in memory only.
	CharacterEdits characterEditStore
	// Punishments stores the chat bans and jail terms; nil keeps them in
	// memory only and finds no offline character.
	Punishments punish.Store
	// Petitions holds the petitions players send the game masters; nil
	// starts with none and refuses every new one.
	Petitions *petition.Manager
	// CraftRoll supplies craft success rolls in [0,n); nil falls back to
	// the random source.
	CraftRoll func(n int) int
	// OlympiadDraw supplies the dice of the Olympiad's draws and of the
	// spot its competitors return to in [0,n); nil falls back to the
	// random source.
	OlympiadDraw func(n int) int
	// Fish is the loaded fish table a cast line draws its fish from; nil
	// draws none, so every line comes back empty.
	Fish *fish.Table
	// FishingRoll supplies the fishing dice in [0,n); nil falls back to the
	// random source.
	FishingRoll func(n int) int
	// Augmentations is the loaded augmentation data a refine rolls from;
	// nil refuses every refine as unsuitable.
	Augmentations *augmentation.Table
	// AugmentationChances are the players.properties augmentation skill,
	// glow and base stat chances.
	AugmentationChances augmentation.Chances
	// AugmentRoll draws the uniform ints a refine rolls, both ends
	// inclusive; nil falls back to the random source.
	AugmentRoll augmentation.Rand
	// Manor is what the seed and harvester items and the harvest read; the
	// zero value turns the manor off.
	Manor ManorConfig
	// Macros persists each player's macro list; nil keeps macros in memory
	// only.
	Macros macroStore
	// Bookmarks persists the game masters' bookmarks; nil keeps them in
	// memory only.
	Bookmarks bookmarkStore
	// Recommendations persists who recommended whom and the counters; nil
	// keeps them in memory only.
	Recommendations recommendationStore
	// Quests reads the quest journals; nil loads every journal empty.
	Quests questStore
	// Scripts is the script registry; it is required.
	Scripts scriptRegistry
	// Journals writes the quest journals; nil leaves them unwritten.
	Journals questJournals
	// Memos reads and writes the scripts' memos; nil loads every
	// character's memos empty and saves none.
	Memos memoStore
	// GMAudit records every admin command run (server.properties GMAudit);
	// the zero logger records nothing.
	GMAudit zerolog.Logger
	// ItemLog records every add, change and removal of a non-stackable item
	// in a player's or pet's inventory (server.properties LogItems); the
	// zero logger records nothing.
	ItemLog zerolog.Logger
	// Chat is the chat settings of server.properties; the zero value logs
	// nothing and rate-limits nothing.
	Chat ChatConfig
	// Clans is the clan registry and its rules; nil runs with no clan at
	// all and nothing written.
	Clans *clan.Service
	// Castles holds the castles' live state; nil runs with no castle.
	Castles *castle.Manager
	// CastleManor is the castles' manor; nil runs none.
	CastleManor *castlemanor.Manager
	// Sieges holds the castle sieges; it is required.
	Sieges *siege.Engine
	// Board is the community board's settings; the zero value keeps the
	// board off.
	Board bbs.Config
	// Mailbox holds the board's mail; nil, as while the board is off,
	// holds none.
	Mailbox *bbs.Mailbox
	// Forums holds the board's forums, Favorites its favorites; nil holds
	// them in memory only, starting with none.
	Forums    *bbs.Forums
	Favorites *bbs.Favorites
	// ShowServerNews shows the server news page at login when no clan
	// notice is shown.
	ShowServerNews bool
	// Announcements are the server announcements; nil holds them in
	// memory only, starting with none.
	Announcements *announcement.Registry
	// ClassMaster is the class manager mod's npcs.properties settings; the
	// zero value offers no occupation change.
	ClassMaster classmaster.Config
	// SchemeBuffer is the scheme buffer's buffs and every player's
	// schemes; nil offers no buff and starts with no scheme.
	SchemeBuffer *schemebuffer.Manager
	// Wedding holds the couples and the wedding settings; nil starts with
	// no couple, the shipped settings, and couples numbered from IDs when
	// it can free them too.
	Wedding *wedding.Manager
	// Lottery is the Lucky Lottery; nil runs no round.
	Lottery *lottery.Lottery
	// ClanHallFunctions are the functions the clan halls rent; it is
	// required.
	ClanHallFunctions *clanhall.Functions
	// ClanHalls are the clan halls' owners, leases and auctions; nil
	// holds no auction, so an auctioneer has nothing for sale.
	ClanHalls *clanhall.Halls
	// FishingChampionship is the fishing championship; nil runs none.
	FishingChampionship *fishchamp.Championship
	// Derby is the monster race track; nil runs no race.
	Derby *derby.Track
	// Boats is the scheduled boat fleet //reload boat rebuilds; nil makes
	// that reload log the gap and answer ActionFailed.
	Boats *boat.Fleet
	// Reloads re-read the data tables //reload and //respawnall name; a
	// nil hook leaves its table as booted.
	Reloads DataReloads
	// KillRewards holds the kill reward settings in force, the same book
	// the kill rewards and the scripts read; nil gives the link its own,
	// holding PlayerConfig.KillRewards or else the zero settings.
	KillRewards *killreward.Book
	// Events holds the event settings in force, the same book the scripts
	// read; nil gives the link its own, holding PlayerConfig.Events or
	// else the shipped settings.
	Events *script.EventBook
	// QuestRates holds the quest rates in force, the same book the scripts
	// read; nil gives the link its own, holding PlayerConfig.QuestRates or
	// else the shipped rates.
	QuestRates *script.RateBook
	// BossZones stores who may enter the boss zones as a zone reload
	// starts; nil stores nothing. The reloaded boss zones get the
	// permissions from the zones they replace either way.
	BossZones BossZoneStore
	// Shutdown is the timed shutdown //server starts and aborts; required
	// for //server.
	Shutdown *shutdown.Countdown
	// LoginStatus is the status the login server lists the server under;
	// required for //server.
	LoginStatus LoginStatus
}

// Geodata is the terrain the players move over and see across.
type Geodata interface {
	move.Geo
	player.LineOfSight
}

// missingService names the first service cfg leaves out that the link, or a
// player on it, has no stand-in for, or "" when every one is set.
func (cfg *GameClientLinkConfig) missingService() string {
	for _, s := range []struct {
		name    string
		missing bool
	}{
		{"Relations", cfg.Relations == nil},
		{"Petitions", cfg.Petitions == nil},
		{"Forums", cfg.Forums == nil},
		{"Favorites", cfg.Favorites == nil},
		{"SchemeBuffer", cfg.SchemeBuffer == nil},
		{"Wedding", cfg.Wedding == nil},
		{"FishingChampionship", cfg.FishingChampionship == nil},
		{"Lottery", cfg.Lottery == nil},
		{"Announcements", cfg.Announcements == nil},
		{"Fences", cfg.Fences == nil},
		{"Clans", cfg.Clans == nil},
		{"PlayerSaves", cfg.PlayerSaves == nil},
		{"World", cfg.World == nil},
		{"Geo", cfg.Geo == nil},
		{"Zones", cfg.Zones == nil},
		{"NPCs", cfg.NPCs == nil},
		{"Skills", cfg.Skills == nil},
		{"Levels", cfg.Levels == nil},
		{"Scripts", cfg.Scripts == nil},
		{"Sieges", cfg.Sieges == nil},
		{"SevenSigns", cfg.SevenSigns == nil},
		{"Festival", cfg.Festival == nil},
		{"ClanHallFunctions", cfg.ClanHallFunctions == nil},
	} {
		if s.missing {
			return s.name
		}
	}
	return ""
}

// NewGameClientLink builds a GameClientLink from its collaborators.
// loginLink returns the game server's current link to the login server, or
// nil while disconnected/reconnecting: session validation fails clients
// gracefully (AuthLoginFail) rather than panicking while the link is down.
func NewGameClientLink(cfg GameClientLinkConfig) (*GameClientLink, error) {
	if cfg.Queues == nil {
		return nil, errors.New("network: GameClientLinkConfig.Queues is required")
	}
	if cfg.Effects.Activity == nil {
		return nil, errors.New("network: GameClientLinkConfig.Effects.Activity is required")
	}
	if name := cfg.missingService(); name != "" {
		return nil, fmt.Errorf("network: GameClientLinkConfig.%s is required", name)
	}
	link := &GameClientLink{
		clients:       NewClientRegistry(),
		loginLink:     cfg.LoginLink,
		roster:        cfg.Roster,
		subclasses:    cfg.Subclasses,
		merchant:      cfg.Merchant,
		templates:     cfg.Templates,
		itemTemplates: cfg.ItemTemplates,
		armorSets:     cfg.Enchanting.ArmorSets,
		html:          cfg.HTML,
		crests:        cfg.Crests,
		skills:        cfg.Skills,
		spellbooks:    cfg.Spellbooks,
		skillTrees:    cfg.SkillTrees,
		cursed:        cfg.CursedRuntime,
		world:         cfg.World,
		npcs:          cfg.NPCs,
		doors:         cfg.Doors,
		geo:           cfg.Geo,
		geoBugs:       cfg.GeoBugs,
		zones:         cfg.Zones,
		ids:           cfg.IDs,
		effects:       cfg.Effects,
		positions:     cfg.Positions,
		gameClock:     cfg.GameClock,
		shutdown:      cfg.Shutdown,
		loginStatus:   cfg.LoginStatus,
		sevenSigns:    cfg.SevenSigns,
		festival:      cfg.Festival,
		olympiad:      cfg.Olympiad,
		heroes:        cfg.Heroes,
		raidPoints:    cfg.RaidPoints,
		water:         cfg.Water,
		shadowItems:   cfg.ShadowItems,

		persist:          cfg.Persist,
		itemWrites:       cfg.ItemWrites,
		persistWait:      cfg.PersistWait,
		charSaves:        cfg.CharacterSaves,
		saves:            cfg.PlayerSaves,
		queues:           cfg.Queues,
		restarts:         cfg.Restarts,
		clanHallData:     cfg.ClanHallData,
		castleData:       cfg.CastleData,
		observers:        cfg.Observers,
		levels:           cfg.Levels,
		admin:            cfg.Admin,
		gmAudit:          cfg.GMAudit,
		itemLog:          cfg.ItemLog,
		chat:             cfg.Chat,
		disableRaidCurse: cfg.DisableRaidCurse,
		showNPCCrest:     cfg.ShowNPCCrest,
		showSummonCrest:  cfg.ShowSummonCrest,
		wyvern:           wyvernRules(cfg.Wyvern),
		fishing:          fishingDeps{table: cfg.Fish, roll: cfg.FishingRoll},
		inventory:        invops.NewService(cfg.IDs),
		trades:           request.NewBook(cfg.TradeClock),
		parties:          party.NewRegistry[*livePlayer](cfg.TradeClock),
		rooms:            partymatch.NewRegistry[*livePlayer](),
		duels:            duel.NewManager[*livePlayer](),
		relations:        cfg.Relations,
		characters:       cfg.Characters,
		characterEdits:   cfg.CharacterEdits,
		petitions:        cfg.Petitions,
		flow:             newCharacterFlow(cfg.Flow),
		belongings:       newBelongings(cfg.Belongings),
		enchanting:       newEnchanting(cfg),
		summoning:        newSummoning(cfg),
		combat:           newCombat(cfg),
		log:              cfg.Log,
		rejects:          newFrameRejectReporter(cfg.Log, time.Now),
		now:              cfg.Now,
		readIdleTimeout:  cfg.ReadIdleTimeout,
	}
	if cfg.Clans != nil {
		cfg.Clans.SetEvents(clanEvents{link})
	}
	playerConfig := cfg.PlayerConfig
	link.playerSettings.Store(&playerConfig)
	link.playerRules = player.NewRuleBook(link.characterRules(&playerConfig))
	link.killRewards = cfg.KillRewards
	if link.killRewards == nil {
		link.killRewards = killreward.NewBook(killreward.Settings{})
	}
	if playerConfig.KillRewards != nil {
		link.killRewards.Set(*playerConfig.KillRewards)
	}
	link.events = cfg.Events
	if link.events == nil {
		link.events = script.NewEventBook(script.DefaultEventRules())
	}
	if playerConfig.Events != nil {
		link.events.Set(*playerConfig.Events)
	}
	link.questRates = cfg.QuestRates
	if link.questRates == nil {
		link.questRates = script.NewRateBook(script.DefaultRates())
	}
	if playerConfig.QuestRates != nil {
		link.questRates.Set(*playerConfig.QuestRates)
	}
	link.macros = cfg.Macros
	link.bookmarks = cfg.Bookmarks
	link.manor = cfg.Manor
	link.classMaster = cfg.ClassMaster
	link.reloads = link.newReloadRegistry(cfg.Reloads)
	link.bossZones = cfg.BossZones
	link.recommendations = cfg.Recommendations
	link.quests, link.scripts, link.journals = cfg.Quests, cfg.Scripts, cfg.Journals
	link.memos = cfg.Memos
	link.symbols = symbolmaker.NewService(cfg.Belongings.HennaTable, link.inventory, link.nextObjectID)
	link.gatekeeper = gatekeeper.NewService(cfg.Teleports, cfg.InstantTeleports, cfg.FreeTeleport, cfg.TeleportClock)
	link.gatekeeper.SetCastleSieges(link.castleBesieged)
	link.gatekeeper.SetGnosisFollower(cfg.SevenSigns.GnosisFollower)
	signsCfg := signspriest.DefaultConfig()
	if cfg.SignsPriest != nil {
		signsCfg = *cfg.SignsPriest
	}
	link.signsPriest = signspriest.New(cfg.SevenSigns, signsCfg)
	link.craft = craft.NewService(cfg.Recipes, link.inventory, !cfg.PlayerConfig.CraftingDisabled, link.nextObjectID, cfg.CraftRoll)
	link.augment = newAugmentService(cfg)
	link.board = communityBoard{cfg: cfg.Board, mail: cfg.Mailbox, forums: cfg.Forums, favorites: cfg.Favorites, serverNews: cfg.ShowServerNews}
	link.schemeBuffer = cfg.SchemeBuffer
	link.derby = cfg.Derby
	link.boats = cfg.Boats
	link.wedding = cfg.Wedding
	link.fishChamp = cfg.FishingChampionship
	link.lottery = cfg.Lottery
	link.hallFunctions = cfg.ClanHallFunctions
	link.halls = cfg.ClanHalls
	link.announcements = cfg.Announcements
	link.fences = cfg.Fences
	link.clans = cfg.Clans
	link.newCharacterEditServices(cfg)
	link.castles = cfg.Castles
	link.castleManor = cfg.CastleManor
	link.sieges = cfg.Sieges
	link.multisells = cfg.Multisells
	link.multisell = multisell.NewService(cfg.Multisells, cfg.PlayerConfig.KeepMaintainedIngredients, link.nextObjectID, link.clans)
	if link.roster != nil {
		clans, couples, schemes := link.clans, link.wedding, link.schemeBuffer
		link.roster.SetSettlePurge(link.settlePurge)
		// A purged character's marriage and schemes leave memory with its
		// rows, or the shutdown saves would store them again (#4676). No
		// packet goes to the surviving spouse: nothing it asked for ended.
		link.roster.SetPurged(func(objectID int32) {
			clans.RemoveDeleted(objectID, time.Now())
			couples.Divorce(objectID)
			schemes.Forget(objectID)
		})
	}
	link.combat.skillHandlers.Register(handlerskill.NewTakeCastle(link.takeCastleLanding))
	link.combat.skillHandlers.Register(handlerskill.NewSiegeFlag(handlerskill.SiegeFlagDeps{
		Clan:    link.siegeFlagClan,
		Place:   link.placeSiegeFlag,
		InSiege: link.headquartersInSiege,
	}))
	link.combat.skillHandlers.Register(handlerskill.NewStriderSiegeAssault(link.siegeAssaultCheck))
	link.combat.skillHandlers.Register(handlerskill.NewSpawn(link.placeSkillNPC))
	link.combat.chance = &actorcast.ChanceProcs{Definitions: link.skills, Targets: link.combat.targets, Skills: link.combat.skillHandlers, Deliver: link.deliverChanceCast}
	link.wireZones(link.zones)
	link.wireCastleTickets()
	link.olympiadDraw = cfg.OlympiadDraw
	link.bindOlympiadStadiums(cfg.OlympiadDraw)
	return link, nil
}

// playerConfig is the PlayerConfig in force. A caller reading several of
// its settings for one action takes it once, so a reload between two reads
// cannot mix the old settings with the new.
func (l *GameClientLink) playerConfig() *PlayerConfig {
	if settings := l.playerSettings.Load(); settings != nil {
		return settings
	}
	return &PlayerConfig{}
}

// nextObjectID allocates a new world object id.
func (l *GameClientLink) nextObjectID() (int32, error) {
	if l.ids == nil {
		return 0, errors.New("network: no object id allocator")
	}
	return l.ids.NextID()
}

func randomCipherKey() ([]byte, error) {
	key := make([]byte, gamecipher.KeySize)
	if _, err := rand.Read(key[:8]); err != nil {
		return nil, fmt.Errorf("generate game cipher key: %w", err)
	}
	copy(key[8:], gamecipher.StaticKey[:])
	return key, nil
}

func validProtocolRevision(revision int32) bool {
	switch revision {
	case 737, 740, 744, 746:
		return true
	default:
		return false
	}
}
