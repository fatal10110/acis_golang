package network

import (
	"context"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attack"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	petmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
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
	"github.com/fatal10110/acis_golang/internal/testsupport/playertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/signstest"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/wire"
	"github.com/rs/zerolog"
)

// staticSevenSignsStore serves the shipped default status row without a
// database, for link tests that only need a stable active period.
type staticSevenSignsStore struct{}

func (staticSevenSignsStore) LoadStatus(context.Context) (sevensigns.StatusRow, bool, error) {
	return sevensigns.StatusRow{Cycle: 1, Period: sevensigns.Competition}, true, nil
}

func (staticSevenSignsStore) SaveStatus(context.Context, sevensigns.StatusRow) error { return nil }

func (staticSevenSignsStore) LoadPlayers(context.Context) ([]sevensigns.PlayerRow, error) {
	return nil, nil
}

func (staticSevenSignsStore) InsertPlayer(context.Context, sevensigns.PlayerRow) error { return nil }

func (staticSevenSignsStore) SavePlayers(context.Context, []sevensigns.PlayerRow) error { return nil }

// --- test server setup ---

// assertSystemMessageStringFrame checks a single-param text SystemMessage.
func assertSystemMessageStringFrame(t *testing.T, frame []byte, messageID int, text string) {
	t.Helper()
	if frame[0] != serverpackets.OpcodeSystemMessage {
		t.Fatalf("SystemMessage opcode = %#x, want %#x", frame[0], serverpackets.OpcodeSystemMessage)
	}
	r := wire.NewReader(frame[1:])
	if id := r.ReadInt32(); id != int32(messageID) {
		t.Fatalf("SystemMessage id = %d, want %d", id, messageID)
	}
	if params := r.ReadInt32(); params != 1 {
		t.Fatalf("SystemMessage params = %d, want 1", params)
	}
	if typ := r.ReadInt32(); typ != serverpackets.SystemMessageParamText {
		t.Fatalf("SystemMessage param type = %d, want text", typ)
	}
	if got := r.ReadString(); got != text {
		t.Fatalf("SystemMessage text = %q, want %q", got, text)
	}
	if err := r.Err(); err != nil {
		t.Fatalf("read SystemMessage: %v", err)
	}
}

// assertSystemMessageStringNumberFrame checks a two-param SystemMessage: a
// text param followed by a number param (e.g. S2_MP_HAS_BEEN_DRAINED_BY_S1's
// caster name and MP amount).
func assertSystemMessageStringNumberFrame(t *testing.T, frame []byte, messageID int, text string, number int32) {
	t.Helper()
	if frame[0] != serverpackets.OpcodeSystemMessage {
		t.Fatalf("SystemMessage opcode = %#x, want %#x", frame[0], serverpackets.OpcodeSystemMessage)
	}
	r := wire.NewReader(frame[1:])
	if id := r.ReadInt32(); id != int32(messageID) {
		t.Fatalf("SystemMessage id = %d, want %d", id, messageID)
	}
	if params := r.ReadInt32(); params != 2 {
		t.Fatalf("SystemMessage params = %d, want 2", params)
	}
	if typ := r.ReadInt32(); typ != serverpackets.SystemMessageParamText {
		t.Fatalf("SystemMessage param 1 type = %d, want text", typ)
	}
	if got := r.ReadString(); got != text {
		t.Fatalf("SystemMessage text = %q, want %q", got, text)
	}
	if typ := r.ReadInt32(); typ != serverpackets.SystemMessageParamNumber {
		t.Fatalf("SystemMessage param 2 type = %d, want number", typ)
	}
	if got := r.ReadInt32(); got != number {
		t.Fatalf("SystemMessage number = %d, want %d", got, number)
	}
	if err := r.Err(); err != nil {
		t.Fatalf("read SystemMessage: %v", err)
	}
}

// assertSystemMessageStringSkillNameFrame checks a two-param SystemMessage: a
// text param followed by a skill-name param (e.g. S1_RESISTED_YOUR_S2's
// target name and skill id/level).
func assertSystemMessageStringSkillNameFrame(t *testing.T, frame []byte, messageID int, text string, skillID, level int32) {
	t.Helper()
	if frame[0] != serverpackets.OpcodeSystemMessage {
		t.Fatalf("SystemMessage opcode = %#x, want %#x", frame[0], serverpackets.OpcodeSystemMessage)
	}
	r := wire.NewReader(frame[1:])
	if id := r.ReadInt32(); id != int32(messageID) {
		t.Fatalf("SystemMessage id = %d, want %d", id, messageID)
	}
	if params := r.ReadInt32(); params != 2 {
		t.Fatalf("SystemMessage params = %d, want 2", params)
	}
	if typ := r.ReadInt32(); typ != serverpackets.SystemMessageParamText {
		t.Fatalf("SystemMessage param 1 type = %d, want text", typ)
	}
	if got := r.ReadString(); got != text {
		t.Fatalf("SystemMessage text = %q, want %q", got, text)
	}
	if typ := r.ReadInt32(); typ != serverpackets.SystemMessageParamSkillName {
		t.Fatalf("SystemMessage param 2 type = %d, want skill name", typ)
	}
	if got := r.ReadInt32(); got != skillID {
		t.Fatalf("SystemMessage skillID = %d, want %d", got, skillID)
	}
	if got := r.ReadInt32(); got != level {
		t.Fatalf("SystemMessage skill level = %d, want %d", got, level)
	}
	if err := r.Err(); err != nil {
		t.Fatalf("read SystemMessage: %v", err)
	}
}

// testLinkNow, when non-nil, supplies the packet-accounting clock of every
// GameClientLink constructed afterwards, freezing flood windows for
// deterministic flood-gate assertions.
var testLinkNow func() time.Time

func newTestGameClientLink(t *testing.T, loginLink func() LoginLink, validator *SessionValidator) (addr string, chars *gamesql.CharacterStore, items *gamesql.ItemStore, state *world.State) {
	t.Helper()
	return newTestGameClientLinkWithLog(t, loginLink, validator, zerolog.Nop())
}

func newTestGameClientLinkWithLog(t *testing.T, loginLink func() LoginLink, validator *SessionValidator, log zerolog.Logger) (addr string, chars *gamesql.CharacterStore, items *gamesql.ItemStore, state *world.State) {
	t.Helper()
	return newTestGameClientLinkWithSkillsAndLog(t, loginLink, validator, nil, log)
}

func newTestGameClientLinkWithSkillsAndLog(t *testing.T, loginLink func() LoginLink, validator *SessionValidator, skills *skillstate.Persistence, log zerolog.Logger) (addr string, chars *gamesql.CharacterStore, items *gamesql.ItemStore, state *world.State) {
	t.Helper()
	addr, chars, items, _, state = newTestGameClientLinkWithSkillsShortcutsAndLog(t, loginLink, validator, skills, log)
	return addr, chars, items, state
}

func newTestGameClientLinkWithSkillsShortcutsAndLog(t *testing.T, loginLink func() LoginLink, validator *SessionValidator, skills *skillstate.Persistence, log zerolog.Logger) (addr string, chars *gamesql.CharacterStore, items *gamesql.ItemStore, shortcuts *gamesql.ShortcutStore, state *world.State) {
	t.Helper()
	return newTestGameClientLinkWithSkillsShortcutsCrestsAndLog(t, loginLink, validator, skills, nil, modelskill.BookPolicy{}, nil, log)
}

func newTestGameClientLinkWithSkillsShortcutsCrestsAndLog(t *testing.T, loginLink func() LoginLink, validator *SessionValidator, skills *skillstate.Persistence, crests *datacache.Crests, spellbooks modelskill.BookPolicy, trees *modelskill.Trees, log zerolog.Logger) (addr string, chars *gamesql.CharacterStore, items *gamesql.ItemStore, shortcuts *gamesql.ShortcutStore, state *world.State) {
	t.Helper()
	return newTestGameClientLinkWithSkillsShortcutsCrestsKarmaAndLog(t, loginLink, validator, skills, crests, spellbooks, trees, true, log)
}

// newTestGameClientLinkWithSkillsShortcutsCrestsKarmaAndLog is the full
// constructor; karmaPlayerCanTeleport plugs the players.properties
// KarmaPlayerCanTeleport gate so karma-teleport-rejection tests can run it
// false without disturbing every other caller's default-true setup.
func newTestGameClientLinkWithSkillsShortcutsCrestsKarmaAndLog(t *testing.T, loginLink func() LoginLink, validator *SessionValidator, skills *skillstate.Persistence, crests *datacache.Crests, spellbooks modelskill.BookPolicy, trees *modelskill.Trees, karmaPlayerCanTeleport bool, log zerolog.Logger) (addr string, chars *gamesql.CharacterStore, items *gamesql.ItemStore, shortcuts *gamesql.ShortcutStore, state *world.State) {
	t.Helper()
	db := sqltest.SharedDB(t)
	chars = gamesql.NewCharacterStore(db)
	items = gamesql.NewItemStore(db)
	shortcuts = gamesql.NewShortcutStore(db)
	state = world.New()
	templates := testTemplates(t)
	itemTemplates := testItemTemplates()
	ids := &sequentialIDs{next: 100}
	groundItems := task.NewGroundItems(state, task.GroundItemOptions{ItemAutoDestroy: time.Hour, PlayerDroppedMultiplier: 1}, time.Now, nil)
	roster := newTestRoster(t, db, chars, templates, itemTemplates, npc.NewTable(nil), ids)
	html := testHTMLCache(t, map[string]string{"help/tutorial.htm": "<html><body>tutorial</body></html>"})
	if crests == nil {
		crests = datacache.NewCrestsIn("")
	}
	playerConfig := PlayerConfig{RespawnRestoreHP: 0.7, SkillEnchantSPBookNeeded: true, KarmaPlayerCanTeleport: karmaPlayerCanTeleport, AllowWater: true, CharacterSelectDelay: 3 * time.Second, ServerBypassDelay: 100 * time.Millisecond, MaxBuffsAmount: 20}
	inventoryUpdates := task.NewInventoryUpdates()
	sevenSigns := sevensigns.NewState(staticSevenSignsStore{}, nil, log, nil, nil, nil, nil)
	if err := sevenSigns.Wire(signstest.Bystanders()); err != nil {
		t.Fatalf("wire seven signs: %v", err)
	}
	if err := sevenSigns.Restore(context.Background()); err != nil {
		t.Fatalf("restore seven signs status: %v", err)
	}
	queues := testQueues(t)
	gcl := newBareGameClientLink(t, GameClientLinkConfig{
		Flow: CharacterFlowConfig{Validator: validator},
		Belongings: BelongingsConfig{
			Items:            items,
			Shortcuts:        shortcuts,
			GroundItems:      groundItems,
			InventoryUpdates: inventoryUpdates,
		},
		LoginLink:     loginLink,
		Roster:        roster,
		Templates:     templates,
		ItemTemplates: itemTemplates,
		HTML:          html,
		Crests:        crests,
		Skills:        skills,
		Spellbooks:    spellbooks,
		SkillTrees:    trees,
		World:         state,
		Geo:           testGeo{},
		IDs:           ids,
		Positions:     task.NewPositionUpdates(state),
		SevenSigns:    sevenSigns,
		PlayerConfig:  playerConfig,
		Summoning:     SummoningConfig{Config: petmodel.DefaultConfig()},
		Queues:        queues,
		Effects:       effect.Env{Activity: task.NewEffects()},
		Log:           log,
		Now:           testLinkNow,
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	counts := serveFrames(t, ln.Addr().String(), queues)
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
		closed := counts.track(conn)
		defer closed()
		gcl.Handle(ctx, conn)
	}, zerolog.Nop())

	return ln.Addr().String(), chars, items, shortcuts, state
}

// newLinkedGameClient wires a GameClientLink to a real login-server-side
// GS-LS link (the same infrastructure loginlink_test.go uses), dials a fake
// game client through VersionCheck and a successful AuthLogin, and returns
// it positioned right after the initial (empty) CharSelectInfo.
func newLinkedGameClient(t *testing.T) (c *testsupport.ScriptedClient, chars *gamesql.CharacterStore, items *gamesql.ItemStore, state *world.State) {
	t.Helper()
	return newLinkedGameClientWithSkills(t, nil)
}

func newLinkedGameClientWithSkills(t *testing.T, skills *skillstate.Persistence) (c *testsupport.ScriptedClient, chars *gamesql.CharacterStore, items *gamesql.ItemStore, state *world.State) {
	t.Helper()
	return newLinkedGameClientWithSkillsSeed(t, skills, nil, 0)
}

func newLinkedGameClientWithSkillsSeed(t *testing.T, skills *skillstate.Persistence, seed func(*gamesql.CharacterStore, *gamesql.ItemStore), wantChars int) (c *testsupport.ScriptedClient, chars *gamesql.CharacterStore, items *gamesql.ItemStore, state *world.State) {
	t.Helper()
	c, chars, items, _, state = newLinkedGameClientWithSkillsShortcutsSeed(t, skills, nil, seed, wantChars)
	return c, chars, items, state
}

func newLinkedGameClientWithSkillsShortcutsSeed(t *testing.T, skills *skillstate.Persistence, shortcutSeed func(*gamesql.ShortcutStore), seed func(*gamesql.CharacterStore, *gamesql.ItemStore), wantChars int) (c *testsupport.ScriptedClient, chars *gamesql.CharacterStore, items *gamesql.ItemStore, shortcuts *gamesql.ShortcutStore, state *world.State) {
	t.Helper()
	return newLinkedGameClientWithSkillsShortcutsCrestsSeed(t, skills, shortcutSeed, nil, modelskill.BookPolicy{}, nil, seed, wantChars)
}

func newLinkedGameClientWithSkillsShortcutsCrestsSeed(t *testing.T, skills *skillstate.Persistence, shortcutSeed func(*gamesql.ShortcutStore), crests *datacache.Crests, spellbooks modelskill.BookPolicy, trees *modelskill.Trees, seed func(*gamesql.CharacterStore, *gamesql.ItemStore), wantChars int) (c *testsupport.ScriptedClient, chars *gamesql.CharacterStore, items *gamesql.ItemStore, shortcuts *gamesql.ShortcutStore, state *world.State) {
	t.Helper()

	loginAddr, servers, sessions := linkserver.Start(t, false)
	servers.Register(1, linkserver.HexID)

	validator := NewSessionValidator()
	auth := loginlink.Auth{ServerID: 1, HexID: linkserver.HexID, HostName: "*", Port: 7777, MaxPlayers: 300}
	loginLink, err := loginlink.Dial(context.Background(), loginAddr, auth, loginlink.Handlers{PlayerAuthResponse: validator.Resolve}, zerolog.Nop())
	if err != nil {
		t.Fatalf("loginlink.Dial: %v", err)
	}
	t.Cleanup(func() { loginLink.Close() })

	addr, chars, items, shortcuts, state := newTestGameClientLinkWithSkillsShortcutsCrestsAndLog(t, func() LoginLink { return loginLink }, validator, skills, crests, spellbooks, trees, zerolog.Nop())
	if seed != nil {
		seed(chars, items)
	}
	if shortcutSeed != nil {
		shortcutSeed(shortcuts)
	}

	c = dialCounted(t, addr)
	c.SendProtocolVersion(746)

	key := link.SessionKey{LoginKey1: 11, LoginKey2: 22, PlayKey1: 33, PlayKey2: 44}
	sessions.Put("player1", key, 1)
	c.Send(encodeAuthLogin("player1", key))

	reply := c.Read()
	if reply[0] != serverpackets.OpcodeCharSelectInfo {
		t.Fatalf("opcode = %#x, want CharSelectInfo (%#x)", reply[0], serverpackets.OpcodeCharSelectInfo)
	}
	if count := wire.NewReader(reply[1:]).ReadInt32(); count != int32(wantChars) {
		t.Fatalf("initial char count = %d, want %d", count, wantChars)
	}
	return c, chars, items, shortcuts, state
}

func newTestLivePlayer(t testing.TB, id int32, capture *testsupport.FrameCapture, delivery ...itemcontainer.Delivery) *livePlayer {
	t.Helper()
	return newTestLivePlayerWith(t, id, capture, func(_ *livePlayer, a *player.Assembly) {
		if len(delivery) > 0 {
			a.Inventory = itemcontainer.NewPlayerInventoryWithDelivery(id, testItemTemplates(), delivery[0], nil)
		}
	})
}

// newTestLivePlayerWith is newTestLivePlayer over the fake collaborators
// adjust changes in p's assembly.
func newTestLivePlayerWith(t testing.TB, id int32, capture *testsupport.FrameCapture, adjust func(p *livePlayer, a *player.Assembly)) *livePlayer {
	t.Helper()
	tmpl, ok := testTemplates(t).Get(0)
	if !ok {
		t.Fatal("missing test class template")
	}
	ch := &player.Character{
		ID:        id,
		Race:      player.RaceHuman,
		CharLevel: 1,
		Location:  location.Location{X: int(id) * 100, Y: 0, Z: 0},
	}
	ch.SetName("Player")
	ch.SetResourceValues(player.Resources{MaxHP: 80, CurrentHP: 80, MaxMP: 30, CurrentMP: 30})
	p := &livePlayer{Character: ch, session: capture.Send, visibilitySend: capture.Send}
	playertest.Assemble(ch, func(a *player.Assembly) {
		a.Template = tmpl
		a.Inventory = itemcontainer.NewPlayerInventory(ch.ID, testItemTemplates())
		adjust(p, a)
	})
	control := &testControllerSink{}
	moveCtl, err := move.NewController(ch.Move(), ch, control, nil)
	if err != nil {
		t.Fatal(err)
	}
	attackCtl := attack.New(ch, control, nil)
	combat := ai.NewPlayerAttack(ch, moveCtl, attackCtl)
	control.combat = combat

	p.attack, p.move, p.combat = attackCtl, moveCtl, combat
	access := (*admin.Data)(nil).Resolve(ch.AccessLevel)
	p.rights.Grant(access)
	return p
}

// testControllerSink receives a fixture player's attack and movement
// controller events: an arrival or a finished swing only re-thinks the attack
// intention.
type testControllerSink struct {
	combat *ai.PlayerAttack
}

func (s *testControllerSink) Emit(ev event.Event) {
	switch ev.(type) {
	case event.Arrived, event.AttackFinished:
		s.combat.Think()
	}
}

func newTestHostileNPC(t *testing.T, id int32) *npc.Hostile {
	t.Helper()
	tmpl := &npc.Template{
		ID:              100,
		TemplateID:      100,
		Type:            "Monster",
		Level:           1,
		HPMax:           100,
		AtkSpd:          300,
		RunSpeed:        120,
		WalkSpeed:       60,
		CollisionRadius: 8,
		CollisionHeight: 20,
	}
	inst, err := npc.NewInstance(id, tmpl)
	if err != nil {
		t.Fatal(err)
	}
	live, err := creature.NewLive(location.Location{}, 100, testHostileGeo{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	live.SetQueue(idleQueue())
	hostile, err := npc.NewHostile(inst, live, testHostileMove{}, testHostileAttack{})
	if err != nil {
		t.Fatal(err)
	}
	return hostile
}

type testHostileGeo struct{}

func (testHostileGeo) CanMove(_, _, _, _, _, _ int) bool { return true }
func (testHostileGeo) Height(_, _, _ int) int16          { return 0 }

func (testHostileGeo) FindPath(_, _ location.Location) ([]location.Location, bool) { return nil, false }
func (testHostileGeo) Walkable(int, int, int) bool                                 { return true }

func (g testHostileGeo) CanFly(ox, oy, oz int, _ float64, tx, ty, tz int) bool {
	return g.CanMove(ox, oy, oz, tx, ty, tz)
}

func (g testHostileGeo) ValidFlyLocation(ox, oy, oz int, _ float64, tx, ty, tz int) location.Location {
	return g.ValidLocation(ox, oy, oz, tx, ty, tz)
}

func (testHostileGeo) ValidLocation(ox, oy, oz, _, _, _ int) location.Location {
	return location.Location{X: ox, Y: oy, Z: oz}
}

type testHostileMove struct{}

func (testHostileMove) MaybeStartOffensiveFollow(attackable.Combatant, int) (bool, error) {
	return false, nil
}
func (testHostileMove) MoveHome(location.Location) error { return nil }
func (testHostileMove) Stop()                            {}
func (testHostileMove) CancelFollow()                    {}

type testHostileAttack struct{}

func (testHostileAttack) BowCoolingDown() bool                { return false }
func (testHostileAttack) AttackingNow() bool                  { return false }
func (testHostileAttack) CanAttack(attackable.Combatant) bool { return false }
func (testHostileAttack) DoAttack(attackable.Combatant)       {}
func (testHostileAttack) Stop()                               {}

func (testHostileMove) CanMoveTo(location.Location) bool { return true }

func (testHostileMove) MoveToLocation(location.Location) (bool, error) { return false, nil }
func (testHostileMove) MoveStraightToLocation(location.Location) (bool, error) {
	return false, nil
}

// testQueues runs each linked player's work on a real pool, stopped once the
// test's connection handlers have returned.
func testQueues(t *testing.T) *countedQueues {
	t.Helper()
	pool := sim.NewPool(2, zerolog.Nop())
	pool.Start(context.Background())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := pool.Stop(ctx); err != nil {
			t.Errorf("stop pool: %v", err)
		}
	})
	return &countedQueues{Pool: pool}
}

func idleQueue() *sim.Queue { return sim.NewInline(time.Unix(0, 0)).NewQueue("test") }

// Without an effect activity registry no player or summon effect would ever
// expire.
func TestNewGameClientLinkRejectsMissingEffectRegistry(t *testing.T) {
	_, err := NewGameClientLink(GameClientLinkConfig{Queues: testQueues(t)})
	if err == nil || !strings.Contains(err.Error(), "Effects.Activity") {
		t.Fatalf("NewGameClientLink() error = %v, want missing Effects.Activity", err)
	}
}
