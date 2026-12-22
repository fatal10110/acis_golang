package gameservertest

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"maps"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/loginserver/data/manager"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	gamemanager "github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/augmentation"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/maker"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/shutdown"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// bootLink is Boot's seams under the game client link and the scripts: the
// login side, the quest journal store, the script environment, the link's
// configuration and the NPC population's host. It holds what Boot reads of
// them once the graph is built.
type bootLink struct {
	t             *testing.T
	o             *options
	db            *sql.DB
	ids           *sequentialIDs
	itemTemplates *item.Table
	crests        *datacache.Crests
	loginAddr     string
	shutdown      *shutdownHarness
	idle          *idleReads
	jstore        *journalStore

	// The login link's handlers run on its reader goroutine, which starts
	// before the link and the game client link exist; each reaches them
	// through a pointer published once they do, as production's link holder
	// does. loginLinkDown makes the game server see no login server link.
	linked        atomic.Pointer[network.LoginLink]
	kicks         atomic.Pointer[network.GameClientLink]
	loginLinkDown *atomic.Bool

	// Set as the graph builds.
	loginLink    *network.LoginLink
	handlers     network.LoginLinkHandlers
	countdown    *shutdown.Countdown
	cfg          network.GameClientLinkConfig
	quests       *questBoot
	stance       network.AttackStanceTracker
	attackStance *task.AttackStance
}

// configSeam is Boot's game client link configuration: the whole of it is
// built from Boot's options and fixtures in place of the production mapping
// (network.GameClientLinkConfig, decorated), which reads the production
// settings. Production's mapping stays out of Boot's graph because it
// computes what Boot must not get (a cipher-less flow's NoCipher, the nil
// NPC table without WithNPCs, the ID allocator that scans the database), so
// cmd/gameserver's TestLinkConfigFieldsAreDecidedForBoot fails when a field
// is added to the configuration, until both mappings have decided it.
func (b *bootLink) configSeam() fx.Option {
	return fx.Decorate(b.config)
}

// config builds the link's configuration from the graph's values v and the
// login status and shutdown the login side provides (taking them makes the
// login link dial first).
func (b *bootLink) config(v graphValues, status *network.LoginStatus, countdown *shutdown.Countdown) network.GameClientLinkConfig {
	t, o, db, ids, itemTemplates := b.t, b.o, b.db, b.ids, b.itemTemplates
	validator, state, levels := v.Sessions, v.State, v.Data.Levels
	chars, items, shortcuts, hennas := v.Characters, v.Items, v.Shortcuts, v.Hennas
	recipeBooks, subclasses, relations := v.RecipeBooks, v.Subclasses, v.Friends
	crests, cursed, cursedState := b.crests, v.Data.CursedWeapons, v.CursedWeapons
	effectEnv, groundItems, clock, playerClock := v.EffectEnv, v.Ground, v.GameClock, v.PlayerClock
	shadowItems, templates := v.ShadowItems, v.Data.Players
	var worldObjects *gamemanager.WorldObjects
	if len(o.doors) > 0 {
		worldObjects = v.WorldObjects
	}
	boats, inventoryUpdates, persistWorker := v.Boats, v.InventoryUpdates, v.Persist
	itemWrites, itemInstances, petStore := v.ItemWrites, v.ItemInstances, v.Pets
	sevenSigns, fest := v.SevenSigns, v.Festival
	roster, characterSaves, autosave, positions := v.Roster, v.CharacterSaves, v.Autosave, v.PositionUpdates
	shops, signsPriest := v.Merchant, v.SignsPriest
	killRewards := v.KillRewards.Settings
	queues := v.Executor.(*queues)
	var ai *task.AI
	if o.handAI || o.productionTickers {
		ai = v.AI
	}
	if o.productionTickers {
		if o.attackStance == nil && o.attackStanceNow == nil {
			o.attackStanceNow = time.Now
		}
	}
	o.skills = v.Skills
	gclConfig := network.GameClientLinkConfig{
		ReadIdleTimeout: b.idle.timeout,
		Flow:            network.CharacterFlowConfig{Validator: validator, PlayerClock: playerClock, Autosave: autosave},
		Belongings: network.BelongingsConfig{
			Items:            items,
			Shortcuts:        shortcuts,
			Hennas:           hennas,
			HennaTable:       cmp.Or(o.hennas, HennaTemplates(t)),
			RecipeBooks:      recipeBooks,
			GroundItems:      groundItems,
			InventoryUpdates: inventoryUpdates,
			ItemInstances:    itemInstances,
		},
		Combat: network.CombatConfig{
			PvPFlags: v.PvPFlags,
			HealSps:  o.healSps,
		},
		Summoning: network.SummoningConfig{
			Items:      o.summonItems,
			Store:      petStore,
			Config:     v.Pet,
			Roll:       o.petRoll,
			FeedPeriod: o.petFeedPeriod,
			Decay:      o.decay,

			SpawnDirection: summonSpawnDirection(o.randomSummonSpawn),
		},
		Enchanting: network.EnchantingConfig{
			Roll:      o.enchantRoll,
			SkillRoll: o.skillEnchantRoll,
			ArmorSets: o.armorSets,
		},
		KillRewards:      killRewards,
		Events:           v.Events,
		QuestRates:       v.QuestRates,
		Merchant:         shops,
		Effects:          effectEnv,
		LoginLink:        b.loginLinkFunc,
		Roster:           roster,
		Subclasses:       subclasses,
		Recipes:          cmp.Or(o.recipes, RecipeTemplates()),
		Multisells:       o.multisells,
		CraftRoll:        o.craftRoll,
		Fish:             o.fish,
		FishingRoll:      o.fishingRoll,
		OlympiadDraw:     o.olympiadDraw,
		Templates:        templates,
		ItemTemplates:    itemTemplates,
		HTML:             v.HTML,
		Reloads:          o.dataReloads,
		Boats:            boats,
		BossZones:        o.wrapBossZones(v.BossZones),
		Crests:           crests,
		Skills:           o.skills,
		Spellbooks:       v.Spellbooks,
		SignsPriest:      &signsPriest,
		SkillTrees:       v.Data.Trees,
		CursedWeapons:    cursed,
		World:            state,
		NPCs:             o.npcs, // nil without WithNPCs, unlike the roster's table
		Geo:              bootGeo(o.geo),
		GeoBugs:          o.geoBugs,
		IDs:              b.linkIDs(ids),
		Positions:        positions,
		GameClock:        clock,
		SevenSigns:       sevenSigns,
		Festival:         fest,
		Persist:          persistWorker,
		ItemWrites:       itemWrites,
		PersistWait:      o.persistWait,
		CharacterSaves:   characterSaves,
		Queues:           queues,
		ShadowItems:      shadowItems,
		PlayerConfig:     bootPlayerConfig(v.Config, v.Gameplay, o.freight),
		Restarts:         v.Data.Restarts,
		ClanHallData:     o.clanHallData,
		CastleData:       o.castleData,
		Observers:        v.Data.Observers,
		Teleports:        v.Data.Teleports,
		InstantTeleports: v.Data.InstantTeleports,
		FreeTeleport:     v.Gameplay.FreeTeleport,
		ShowNPCCrest:     v.Gameplay.ShowNPCCrest,
		TeleportClock:    o.teleportClock,
		TradeClock:       o.tradeClock,
		Zones:            v.Data.Zones,
		Levels:           levels,
		Admin:            v.Data.Admin,
		GMAudit:          o.gmAudit,
		ItemLog:          o.itemLog,
		Chat:             o.chat,
		Log:              o.log,
	}
	// The clans, castles and mail are restored once the characters are
	// seeded, below.
	gclConfig.Clans = v.Clans
	gclConfig.Castles = v.Castles
	gclConfig.Board, gclConfig.ShowServerNews = v.Board.Config, v.Board.ShowServerNews
	gclConfig.Mailbox, gclConfig.Forums, gclConfig.Favorites = v.Board.Mailbox, v.Board.Forums, v.Board.Favorites
	startAnnouncements(t, v.Announcements)
	gclConfig.Announcements = v.Announcements
	gclConfig.PlayerConfig.AwardPKKillPVPPoint = o.awardPKKillPVPPoint
	gclConfig.ClassMaster = v.Gameplay.ClassMaster
	gclConfig.ShowSummonCrest = v.Gameplay.ShowSummonCrest
	gclConfig.Augmentations, gclConfig.AugmentRoll = o.augmentations, o.augmentRoll
	gclConfig.Manor = o.manor
	// WithSchemeBuffer's buffer keeps no rows to restore.
	if o.schemeBuffer == nil || o.newSchemeBuffer != nil {
		restoreSchemeBuffer(t, v.SchemeBuffer, db, o.log)
	}
	gclConfig.SchemeBuffer = v.SchemeBuffer
	gclConfig.Derby = v.Derby
	gclConfig.Relations, gclConfig.Characters = relations, chars
	gclConfig.AccessLevels = chars
	gclConfig.CharacterEdits = chars
	if f := o.characterNameFault; f.Lookup != nil || f.Store != nil || f.StoreHold != nil {
		gclConfig.CharacterEdits = faultyCharacterNameStore{CharacterStore: chars, fault: o.characterNameFault}
	}
	gclConfig.Punishments = chars
	petitions := v.PetitionBook
	gclConfig.Petitions = petitions
	couples := v.Wedding
	gclConfig.Wedding = couples
	gclConfig.Macros = v.Macros
	gclConfig.Bookmarks = v.Bookmarks
	gclConfig.Recommendations = v.Recommendations
	quests := &questBoot{store: b.jstore, registry: v.Registry, journals: v.Journals, env: v.Env}
	gclConfig.Quests, gclConfig.Scripts, gclConfig.Journals = quests.store, quests.registry, quests.journals
	quests.memos = &memoStore{MemoStore: v.Memos, loadErr: o.memoLoadErr}
	gclConfig.Memos = quests.memos
	gclConfig.AugmentationChances = augmentation.DefaultChances()
	if o.augmentationChances != nil {
		gclConfig.AugmentationChances = *o.augmentationChances
	}
	var water *task.Water
	if o.water {
		water = v.Water
		gclConfig.Water = water
	}
	if o.subclassFault != nil {
		gclConfig.Subclasses = faultySubclassStore{SubclassStore: subclasses, fault: o.subclassFault}
	}
	if o.slowStores > 0 {
		gclConfig.Belongings.Items = slowItemStore{ItemStore: items, delay: o.slowStores}
		gclConfig.Belongings.Shortcuts = slowShortcutStore{ShortcutStore: shortcuts, delay: o.slowStores}
		gclConfig.Summoning.Store = slowPetStore{PetStore: petStore, delay: o.slowStores}
	}
	if o.petNameLookupErr != nil || o.petNameLookupHold != nil {
		if o.slowStores > 0 {
			t.Fatal("gameservertest: WithPetNameLookupError and WithPetNameLookupHold cannot be combined with WithSlowStores")
		}
		gclConfig.Summoning.Store = failingPetNameStore{PetStore: petStore, err: o.petNameLookupErr, hold: o.petNameLookupHold}
	}
	// Assign through the interface only when set: a typed-nil
	// *task.AttackStance would otherwise become a non-nil interface and defeat
	// the link's nil checks.
	attackStance := o.attackStance
	if attackStance == nil && o.attackStanceNow != nil {
		attackStance = v.AttackStance
	}
	b.attackStance = attackStance
	// Checked here rather than with the other option validation: the wiring
	// below is unconditional, so a guard inside any narrower block would be
	// dead for the suites that can actually trip it.
	if o.attackStance != nil && o.attackStanceTracker != nil {
		t.Fatalf("WithAttackStance and WithAttackStanceTracker both set: they wire the same link collaborator")
	}
	if o.attackStanceTracker != nil {
		gclConfig.Combat.AttackStance = o.attackStanceTracker
	} else if attackStance != nil {
		gclConfig.Combat.AttackStance = attackStance
	}
	if o.pvpFlags != nil {
		gclConfig.Combat.PvPFlags = o.pvpFlags
	}
	if ai != nil {
		gclConfig.Combat.AI = ai
	}
	if worldObjects != nil {
		gclConfig.Doors = worldObjects
	}
	// The Olympiad's records are restored once the characters are seeded,
	// below; its calendar is started only for WithOlympiadCompetition or
	// WithOlympiadValidation.
	heroes := v.Heroes
	gclConfig.Heroes = heroes
	olympiadState := v.Olympiad
	gclConfig.Olympiad = olympiadState
	raidPoints := v.RaidPoints
	gclConfig.RaidPoints = raidPoints
	gclConfig.CursedRuntime = cursedState
	lotteryState := v.Lottery
	hallFunctions := v.HallFunctions
	gclConfig.ClanHallFunctions = hallFunctions
	halls := v.Halls
	gclConfig.ClanHalls = halls
	gclConfig.Lottery = lotteryState
	fishChampState := v.FishChamp
	gclConfig.FishingChampionship = fishChampState
	gclConfig.Sieges = v.Sieges
	quests.bindResidences(worldObjects, gclConfig.Castles, o.clanHallData, gclConfig.Sieges, halls, gclConfig.Clans.Table())
	gclConfig.CastleManor = v.CastleManor
	gclConfig.LoginStatus, gclConfig.Shutdown = status, countdown
	fillLinkStandIns(&gclConfig, queues, o.log)
	b.cfg, b.quests, b.stance = gclConfig, quests, gclConfig.Combat.AttackStance
	return gclConfig
}

// seams are the decorations of the shared graph's login side, quest journal
// store, script environment, link configuration and NPC host, and of the
// optional services nil unless an option asks for them.
func (b *bootLink) seams() fx.Option {
	o := b.o
	opts := []fx.Option{
		b.loginLinkSeam(), b.journalSeam(), b.envSeam(), b.configSeam(), b.npcSeam(),
	}
	// A service no option asks for is not built: the graph hands the
	// link's consumers none, as a server without the option runs none.
	if o.sieges == nil {
		opts = append(opts, fx.Decorate(func() *siege.Engine { return nil }))
	}
	if o.castleManor == nil {
		opts = append(opts, fx.Decorate(func() *castlemanor.Manager { return nil }))
	}
	if o.lottery == nil {
		opts = append(opts, fx.Decorate(func() *lottery.Lottery { return nil }))
	}
	if o.fishChamp == nil {
		opts = append(opts, fx.Decorate(func() *fishchamp.Championship { return nil }))
	}
	if o.derby == nil {
		opts = append(opts, fx.Decorate(func() *derby.Track { return nil }))
	}
	return fx.Options(opts...)
}

// loginServerAuth is the identity this game server registers with.
func loginServerAuth() network.LoginServerAuth {
	return network.LoginServerAuth{ServerID: 1, HexID: HexID, HostName: "*", Port: 7777, MaxPlayers: 300}
}

// loginLinkSeam dials the login server this Boot started, as the game
// server's login link does, and wires the shutdown and the login status over
// it. The status is decorated first and builds the countdown with it; the
// countdown's decoration takes the status, so it runs second.
func (b *bootLink) loginLinkSeam() fx.Option {
	return fx.Decorate(
		func(validator *network.SessionValidator, exec app.Executor, state *world.State) (*network.LoginStatus, error) {
			b.handlers = network.LoginLinkHandlers{
				PlayerAuthResponse: b.shutdown.authResponse(network.PlayerAuthAnswers(validator, b.linked.Load, zerolog.Nop())),
				KickPlayer: func(account string) {
					if gcl := b.kicks.Load(); gcl != nil {
						gcl.KickPlayer(account)
					}
					select {
					case b.shutdown.kicked <- account:
					default:
					}
				},
			}
			loginLink, err := network.DialLoginLink(context.Background(), b.loginAddr, loginServerAuth(), b.handlers, zerolog.Nop())
			if err != nil {
				return nil, fmt.Errorf("DialLoginLink: %w", err)
			}
			b.linked.Store(loginLink)
			b.loginLink = loginLink
			var status *network.LoginStatus
			status, b.countdown = b.shutdown.wire(loginLink, 300, exec.(*queues), network.NewShutdownNotices(state), b.o.log)
			return status, nil
		},
		func(*network.LoginStatus) *shutdown.Countdown { return b.countdown },
	)
}

// loginLinkFunc is the login link the game client link's handlers reach: the
// dialed one, none while loginLinkDown is set.
func (b *bootLink) loginLinkFunc() *network.LoginLink {
	if b.loginLinkDown.Load() {
		return nil
	}
	return b.linked.Load()
}

// relink is Server.RelinkLogin over the registry of the login server.
func (b *bootLink) relink(tb testing.TB, servers *manager.ServerRegistry, inGame []string) {
	tb.Helper()
	_ = b.linked.Load().Close()
	// The login server ends the old registration from its own goroutine,
	// and refuses a second one until it has.
	for deadline := time.Now().Add(loginLinkSyncWait); ; time.Sleep(time.Millisecond) {
		if entry, ok := servers.Get(1); ok && !entry.Authed {
			break
		}
		if time.Now().After(deadline) {
			tb.Fatal("login server still holds the closed link")
		}
	}
	loginLink, err := network.DialLoginLink(context.Background(), b.loginAddr, loginServerAuth(), b.handlers, zerolog.Nop())
	if err != nil {
		tb.Fatalf("DialLoginLink: %v", err)
	}
	tb.Cleanup(func() { _ = loginLink.Close() })
	if err := loginLink.SendPlayerInGame(inGame); err != nil {
		tb.Fatalf("SendPlayerInGame: %v", err)
	}
	b.linked.Store(loginLink)
	b.shutdown.relink(loginLink)
}

// journalSeam is the quest journal store with the faults a suite sets and a
// record of the writes it applied, for the journal writer and the link.
func (b *bootLink) journalSeam() fx.Option {
	return fx.Decorate(func(rows *gamesql.QuestStore) app.JournalStore {
		b.jstore.QuestStore = rows
		return b.jstore
	})
}

// envSeam is the script environment Boot's options give: the skills,
// random source, item ids and zones the suites set, and the engine queue's
// clock. The residences are bound once the link's configuration has them.
func (b *bootLink) envSeam() fx.Option {
	return fx.Decorate(func(journals *script.Quests, rewards gamemanager.KillRewardConfig, spawner *script.Spawner, state *world.State, clock *task.GameClock, html *datacache.HTML, sevenSigns *sevensigns.State, events *script.EventBook, rates *script.RateBook, engine app.ScriptEngine) *script.Env {
		so := b.o.scriptHelpers()
		env := &script.Env{
			Quests:     journals,
			Rates:      rates,
			Drops:      rewards.Settings,
			Events:     events,
			NewItemID:  b.ids.NextID,
			Spawner:    spawner,
			Rand:       rnd.Get,
			World:      state,
			Skills:     modelskill.NewTable(so.skills),
			GameHour:   clock.Hour,
			Uptime:     clock.Uptime,
			Now:        engine.Queue.Now,
			Items:      b.itemTemplates,
			Page:       html.Get,
			SevenSigns: sevenSigns,
			BossWaits:  script.DefaultBossWaitTimes(),
			Zones:      b.o.zones,
		}
		if so.rand != nil {
			env.Rand = so.rand
		}
		if so.itemIDs != nil {
			env.NewItemID = so.itemIDs(b.ids.NextID)
		}
		return env
	})
}

// npcSeam is the host of the WithNpcSpawns population. Its kills reward
// under settings of their own (stock exp/sp, WithNpcDropRates' drops, one
// item per category), and only the loot rights reach the link's command
// channels. Its makers are the test catalog's, its AI and decay tasks the
// ones the options give, and it is not started: Boot spawns its "on start"
// entries once the Seven Signs are up.
func (b *bootLink) npcSeam() fx.Option {
	return fx.Decorate(func(link *network.GameClientLink, registry *script.Registry, spawner *script.Spawner, env *script.Env, state *world.State, clock *task.GameClock, exec app.Executor, ai *task.AI, decay *task.Decay, castles *castle.Manager, sieges *siege.Engine, objs *gamemanager.WorldObjects, log zerolog.Logger) app.NpcHost {
		o := b.o
		if !(o.handAI || o.productionTickers) {
			ai = task.NewAI(state, log)
		}
		decay = cmp.Or(o.decay, decay)
		rewards := gamemanager.KillRewardSettings{Rates: o.npcDropRates, PartyRange: cmp.Or(o.partyRange, fixturePartyRange), RateXP: 1, RateSP: 1}
		now := time.Now
		if q := exec.(*queues); q.inline != nil {
			now = q.inline.Now
		}
		makers := script.MakerCatalog{"no_on_start_maker": maker.NoOnStart, "event_maker": maker.Event}
		maps.Copy(makers, o.makerCatalog)
		makerWorld := script.MakerWorld{Night: clock.IsNight, Castles: castles, Rand: env.Rand, Now: now, Heard: o.makerHeard}
		if sieges != nil {
			makerWorld.Sieges = sieges
		}
		if len(o.doors) > 0 {
			makerWorld.Doors = objs
		}
		return app.NpcHost{
			Link:         link,
			AttackStance: b.stance,
			Makers:       script.NewMakers(makers, maker.Default, makerWorld, log),
			Scripts:      registry,
			Spawner:      spawner,
			AI:           ai,
			Decay:        decay,
			Rewards:      gamemanager.KillRewardConfig{Settings: gamemanager.NewKillRewardBook(rewards), Channels: o.lootChannels(link)},
			Start:        func(*gamemanager.Npcs) {},
		}
	})
}

// linkIDs is the client link's object id allocator: ids, wrapped as
// WithLinkObjectIDs asked.
func (b *bootLink) linkIDs(ids *sequentialIDs) interface{ NextID() (int32, error) } {
	if b.o.linkIDs == nil {
		return ids
	}
	return idFunc(b.o.linkIDs(ids.NextID))
}
