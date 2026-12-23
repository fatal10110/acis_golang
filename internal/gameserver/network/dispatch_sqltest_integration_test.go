package network

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"

	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	gamemanager "github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	petmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/link"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/linkserver"
	"github.com/fatal10110/acis_golang/internal/testsupport/signstest"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// newLinkedSQLGameClientFull wires a GameClientLink whose roster, item, and
// shortcut persistence are real gamesql stores on the test's pooled
// database, with a running player clock and Seven Signs state, dials a fake
// game client through VersionCheck and a successful AuthLogin, and returns
// it positioned right after the initial (empty) CharSelectInfo.
func newLinkedSQLGameClientFull(t *testing.T, skills *skillstate.Persistence, shortcutSeed func(*gamesql.ShortcutStore), crests *datacache.Crests, spellbooks modelskill.BookPolicy, trees *modelskill.Trees, karmaPlayerCanTeleport bool, seed func(*gamesql.CharacterStore, *gamesql.ItemStore), wantChars int) (c *testsupport.ScriptedClient, chars *gamesql.CharacterStore, items *gamesql.ItemStore, shortcuts *gamesql.ShortcutStore, knownSkills *gamesql.CharacterSkillStore, state *world.State) {
	t.Helper()

	db := sqltest.SharedDB(t)
	chars = gamesql.NewCharacterStore(db)
	items = gamesql.NewItemStore(db)
	shortcuts = gamesql.NewShortcutStore(db)
	knownSkills = gamesql.NewCharacterSkillStore(db)
	if skills == nil {
		skills = skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), modelskill.NewTable([]modelskill.Definition{{ID: 248, Level: 3}, {ID: 294, Level: 1}}), knownSkills)
	}
	if seed != nil {
		seed(chars, items)
	}
	if shortcutSeed != nil {
		shortcutSeed(shortcuts)
	}
	if crests == nil {
		crests = datacache.NewCrestsIn("")
	}
	loginAddr, servers, sessions := linkserver.Start(t, false)
	servers.Register(1, linkserver.HexID)
	validator := NewSessionValidator()
	loginLink, err := loginlink.Dial(context.Background(), loginAddr, loginlink.Auth{ServerID: 1, HexID: linkserver.HexID, HostName: "*", Port: 7777, MaxPlayers: 300}, loginlink.Handlers{PlayerAuthResponse: validator.Resolve}, zerolog.Nop())
	if err != nil {
		t.Fatalf("loginlink.Dial: %v", err)
	}
	t.Cleanup(func() { loginLink.Close() })
	state = world.New()
	clock := task.NewGameClock(time.Now)
	playerClock, err := task.NewPlayerClock(clock, state, NewPlayerClockEffects(state))
	if err != nil {
		t.Fatalf("new player clock: %v", err)
	}
	templates := testTemplates(t)
	itemTemplates := testItemTemplates()
	ids := &sequentialIDs{next: 100}
	inventoryUpdates := task.NewInventoryUpdates()
	sevenSignsStore := gamesql.NewSevenSignsStore(db)
	sevenSigns := sevensigns.NewState(sevenSignsStore, nil, zerolog.Nop(), time.Now, sim.NewInline(time.Now()).NewQueue("sevensigns"), nil, nil)
	if err := sevenSigns.Wire(signstest.Bystanders()); err != nil {
		t.Fatalf("wire seven signs: %v", err)
	}
	if err := sevenSigns.Restore(context.Background()); err != nil {
		t.Fatalf("restore seven signs status: %v", err)
	}
	sevenSigns.Start()
	t.Cleanup(func() { sevenSigns.Stop(context.Background()) })
	roster := gamemanager.NewRoster(chars, templates, itemTemplates, npc.NewTable(nil), ids, gamemanager.DefaultDeleteAfter, time.Now)
	gcl := newBareGameClientLink(t, GameClientLinkConfig{
		Flow: CharacterFlowConfig{Validator: validator, PlayerClock: playerClock},
		Belongings: BelongingsConfig{
			Items:            items,
			Shortcuts:        shortcuts,
			GroundItems:      task.NewGroundItems(state, task.GroundItemOptions{ItemAutoDestroy: time.Hour, PlayerDroppedMultiplier: 1}, time.Now, nil),
			InventoryUpdates: inventoryUpdates,
		},
		LoginLink:     func() LoginLink { return loginLink },
		Roster:        roster,
		Templates:     templates,
		ItemTemplates: itemTemplates,
		HTML:          testHTMLCache(t, map[string]string{"help/tutorial.htm": "<html><body>tutorial</body></html>"}),
		Crests:        crests,
		Skills:        skills,
		Spellbooks:    spellbooks,
		SkillTrees:    trees,
		World:         state,
		Geo:           testGeo{},
		IDs:           ids,
		Positions:     task.NewPositionUpdates(state),
		SevenSigns:    sevenSigns,
		PlayerConfig:  PlayerConfig{RespawnRestoreHP: 0.7, SkillEnchantSPBookNeeded: true, KarmaPlayerCanTeleport: karmaPlayerCanTeleport, AllowWater: true, MaxBuffsAmount: 20},
		Summoning:     SummoningConfig{Config: petmodel.DefaultConfig()},
		Queues:        testQueues(t),
		Effects:       effect.Env{Activity: task.NewEffects()},
		Log:           zerolog.Nop(),
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var handlers struct {
		sync.Mutex
		count int
	}
	handlersDone := sync.NewCond(&handlers.Mutex)
	t.Cleanup(func() {
		cancel()
		ln.Close()
		handlers.Lock()
		defer handlers.Unlock()
		for handlers.count > 0 {
			handlersDone.Wait()
		}
	})
	go Serve(ctx, ln, func(ctx context.Context, conn *Conn) {
		handlers.Lock()
		handlers.count++
		handlers.Unlock()
		defer func() {
			handlers.Lock()
			handlers.count--
			handlersDone.Broadcast()
			handlers.Unlock()
		}()
		gcl.Handle(ctx, conn)
	}, zerolog.Nop())

	c = testsupport.Dial(t, ln.Addr().String())
	c.SendProtocolVersion(746)
	key := link.SessionKey{LoginKey1: 11, LoginKey2: 22, PlayKey1: 33, PlayKey2: 44}
	sessions.Put("player1", key, 1)
	c.Send(encodeAuthLogin("player1", key))
	if reply := c.Read(); reply[0] != serverpackets.OpcodeCharSelectInfo {
		t.Fatalf("opcode = %#x, want CharSelectInfo (%#x)", reply[0], serverpackets.OpcodeCharSelectInfo)
	} else if count := wire.NewReader(reply[1:]).ReadInt32(); count != int32(wantChars) {
		t.Fatalf("initial char count = %d, want %d", count, wantChars)
	}
	return c, chars, items, shortcuts, knownSkills, state
}

func newLinkedSQLGameClient(t *testing.T, skills *skillstate.Persistence, seed func(*gamesql.CharacterStore, *gamesql.ItemStore), wantChars int) (*testsupport.ScriptedClient, *gamesql.CharacterStore, *gamesql.ItemStore, *gamesql.ShortcutStore, *gamesql.CharacterSkillStore, *world.State) {
	t.Helper()
	return newLinkedSQLGameClientFull(t, skills, nil, nil, modelskill.BookPolicy{}, nil, true, seed, wantChars)
}
