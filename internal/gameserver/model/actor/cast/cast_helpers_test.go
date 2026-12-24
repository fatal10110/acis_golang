package cast

import (
	"cmp"
	"testing"
	"time"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/handler/skill/skilltest"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	modelactor "github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/testsupport/playertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
	"github.com/fatal10110/acis_golang/shared/skill/statbonus"
)

// ---- from abort_test.go ----
// abortActor adds the two optional owner surfaces the abort funnel consults
// to the shared cast test actor.
type abortActor struct {
	*testActor
	allDisabled bool
	enableCalls int
	signetExits int
}

func (a *abortActor) AllSkillsDisabled() bool { return a.allDisabled }

func (a *abortActor) EnableAllSkills() {
	a.enableCalls++
	a.allDisabled = false
}

func (a *abortActor) ExitSignetGround() { a.signetExits++ }

// castingPlayer is a real character as a caster, with its swing in flight or
// not: the live player that embeds the character owns the swing.
type castingPlayer struct {
	*player.Character
	swinging bool
}

func (p castingPlayer) AttackingNow() bool { return p.swinging }

func newAbortController() (*Controller, *abortActor, *event.Recorder) {
	actor := &abortActor{testActor: scalingActor()}
	rec := &event.Recorder{}
	ctrl := NewController(actor, rec, nil)
	return ctrl, actor, rec
}

// fakeCastCreature satisfies both attackable.Combatant (the ai package's
// desire/target surface) and skilltarget.Actor (the target-resolution
// surface ApplyEffects needs), so the same fake can stand in for an
// AIController's target on both sides of the bridge it builds.
//
// Kept per docs/agents/test-strategy.md: *player.Character and
// *npc.Hostile implement the same surface, but these tests pin cast
// timing and target hand-off against targets of any kind that are always
// attackable and seen. A real player target would bring in its own
// attackability (karma, PvP flag, party) and line-of-sight state, and a
// real NPC is no area target of an NPC caster at all, which is not what
// these tests are about. Where the caster's own behavior is the subject
// (its cast broadcasts) the tests use a real *npc.Hostile (newAICaster).
type fakeCastCreature struct {
	world.Presence
	skilltest.Creature
	id      int32
	x, y, z int
	dead    bool
	kind    modelactor.Kind
}

func (f *fakeCastCreature) ObjectID() int32 { return f.id }

// Spawned is true: the fixture stands in the world without being placed on
// a grid.
func (f *fakeCastCreature) Spawned() bool { return true }

func (f *fakeCastCreature) Position() (int, int, int) { return f.x, f.y, f.z }

func (f *fakeCastCreature) Heading() int { return 0 }

func (f *fakeCastCreature) Dead() bool { return f.dead }

func (f *fakeCastCreature) Kind() modelactor.Kind { return f.kind }

func (f *fakeCastCreature) SiegeGuard() bool { return false }

func (f *fakeCastCreature) AlikeDead() bool { return f.dead }

func (f *fakeCastCreature) AttackableBy(skilltarget.Actor) bool { return true }

func (f *fakeCastCreature) AttackableWithoutForceBy(skilltarget.Actor) bool { return true }

var (
	_ attackable.Combatant = (*fakeCastCreature)(nil)
	_ skilltarget.Actor    = (*fakeCastCreature)(nil)
	_ Target               = (*fakeCastCreature)(nil)
)

// effectsKnown is a fixed roster used as the radius-scan source for
// area/aura target handlers under test.
type effectsKnown []skilltarget.Actor

func (k effectsKnown) ForEachKnownCreatureInRadius(anchor skilltarget.Actor, _ int, fn func(skilltarget.Actor)) {
	for _, c := range k {
		if c.ObjectID() == anchor.ObjectID() {
			continue
		}
		fn(c)
	}
}

// recordingSkillHandler records every Cast it receives instead of applying
// any actual skill logic, so tests can assert on exactly what ApplyEffects
// resolved and handed off.
//
// Kept per docs/agents/test-strategy.md: the cast package's contract is
// that hand-off (which targets reach the skill handler, and when: frozen at
// launch, only at the hit, never for FUSION), and the handler is the seam
// it hands off to. What the production handlers then do to their targets
// is covered by the handler/skill tests and tests/skills.
type recordingSkillHandler struct {
	skillTypes []modelskill.SkillType
	calls      []handlerskill.Cast
	result     handlerskill.Result
}

func (h *recordingSkillHandler) Types() []modelskill.SkillType { return h.skillTypes }

func (h *recordingSkillHandler) Use(c handlerskill.Cast) { h.calls = append(h.calls, c) }

func (h *recordingSkillHandler) UseResult(c handlerskill.Cast) handlerskill.Result {
	h.Use(c)
	return h.result
}

func newEffectHandlers(known skilltarget.Known, skillType modelskill.SkillType, rec *recordingSkillHandler) EffectHandlers {
	rec.skillTypes = []modelskill.SkillType{skillType}
	return EffectHandlers{
		Targets: skilltarget.NewRegistry(known),
		Skills:  handlerskill.NewRegistry(rec),
	}
}

// ---- from player_actor_test.go ----
// permissiveGeo is a test-only move.Geo that permits every move, needed
// only because creature.NewLive requires a non-nil Geo.
type permissiveGeo struct{}

func (permissiveGeo) CanMove(ox, oy, oz, tx, ty, tz int) bool { return true }

func (permissiveGeo) Height(x, y, z int) int16 { return int16(z) }

func (permissiveGeo) FindPath(origin, target location.Location) ([]location.Location, bool) {
	return nil, false
}

func (permissiveGeo) Walkable(int, int, int) bool { return true }

func (g permissiveGeo) CanFly(ox, oy, oz int, _ float64, tx, ty, tz int) bool {
	return g.CanMove(ox, oy, oz, tx, ty, tz)
}

func (g permissiveGeo) ValidFlyLocation(ox, oy, oz int, _ float64, tx, ty, tz int) location.Location {
	return g.ValidLocation(ox, oy, oz, tx, ty, tz)
}

func (permissiveGeo) ValidLocation(ox, oy, oz, tx, ty, tz int) location.Location {
	return location.Location{X: tx, Y: ty, Z: tz}
}

// ---- from testfakes_test.go ----
type testTarget struct{}

func (testTarget) ObjectID() int32 { return 1 }

func (testTarget) Position() (x, y, z int) { return 0, 0, 0 }

type testActor struct {
	kind   modelactor.Kind
	mp, hp int

	mAtkSpd, pAtkSpd                  int
	magicReuseRate, physicalReuseRate float64
	spiritshot, blessedSpiritshot     bool
	magicMuted, physicalMuted         bool
	mastery                           bool

	items        map[int]int
	disabledKeys map[int32]bool
	disabled     []testCooldown
	reuses       []testReuse

	allDisabled bool
	held        int32
}

func (a *testActor) HeldItemTypeMask() int32 { return a.held }

func (a *testActor) AllSkillsDisabled() bool { return a.allDisabled }

func (a *testActor) EnableAllSkills() { a.allDisabled = false }

type testCooldown struct {
	key   int32
	delay time.Duration
}

type testReuse struct {
	ref   modelskill.Ref
	key   int32
	delay time.Duration
}

func (a *testActor) Kind() modelactor.Kind {
	if a.kind == 0 {
		return modelactor.KindPlayer
	}
	return a.kind
}

func (a *testActor) MagicAttackSpeed() int { return cmp.Or(a.mAtkSpd, 333) }

func (a *testActor) AttackSpeed() int { return cmp.Or(a.pAtkSpd, 333) }

func (a *testActor) CalcStat(st stat.Stat, base float64) float64 {
	switch st {
	case stat.MagicReuseRate:
		return base * cmp.Or(a.magicReuseRate, 1)
	case stat.PReuse:
		return base * cmp.Or(a.physicalReuseRate, 1)
	}
	return base
}

// EffectList holds one effect for each mute the actor is under.
func (a *testActor) EffectList() *effect.List {
	list := effect.NewList(nil)
	list.SetQueue(idleQueue())
	if a.magicMuted {
		list.Add(&effect.Effect{Skill: effect.Skill{ID: 1}, Type: effect.TypeBuff, Flag: effect.FlagMuted})
	}
	if a.physicalMuted {
		list.Add(&effect.Effect{Skill: effect.Skill{ID: 2}, Type: effect.TypeBuff, Flag: effect.FlagPhysicalMuted})
	}
	return list
}

func (a *testActor) MPValue() float64 { return float64(a.mp) }

func (a *testActor) HP() float64 { return float64(a.hp) }

func (a *testActor) ConsumeMP(n float64) { a.mp -= int(n) }

func (a *testActor) ConsumeHP(n float64) { a.hp -= int(n) }

func (a *testActor) SkillDisabled(key int32) bool {
	return a.disabledKeys[key]
}

func (a *testActor) DisableSkill(key int32, delay time.Duration) {
	a.disabled = append(a.disabled, testCooldown{key: key, delay: delay})
}

func (a *testActor) AddSkillReuse(ref modelskill.Ref, key int32, delay time.Duration) {
	a.reuses = append(a.reuses, testReuse{ref: ref, key: key, delay: delay})
}

func (a *testActor) SpiritshotCharged() bool { return a.spiritshot }

func (a *testActor) BlessedSpiritshotCharged() bool { return a.blessedSpiritshot }

func (a *testActor) SkillMastery(*modelskill.Definition) bool {
	return a.mastery
}

func (a *testActor) SkillItemCount(itemID int) int {
	if a.items == nil {
		return 0
	}
	return a.items[itemID]
}

func (a *testActor) ConsumeItem(itemID, count int) bool {
	if a.items == nil || a.items[itemID] < count {
		return false
	}
	a.items[itemID] -= count
	return true
}

func (*fakeCastCreature) CanSeeTarget(skilltarget.Actor) bool { return true }

func (testActor) DecreaseCharges(int) bool { return false }

func (testActor) ExitSignetGround() {}

func (testActor) GroundTargetUnset() bool { return false }

func (testActor) IncreaseCharges(int, int) bool { return false }

func (testActor) ConditionActor() conditions.Actor { return nil }

func (testActor) ActingPlayerInOlympiad() bool { return false }

func (testActor) HasSummon() bool { return false }

func (testActor) Mounted() bool { return false }

func (testActor) AttackingNow() bool { return false }

func (testActor) InBoat() bool { return false }

func (*fakeCastCreature) BroadcastSkillLaunched(int32, int32, []int32) {}

func (*fakeCastCreature) BroadcastSkillUse(int32, int, int, int, int32, int32, int, int) {}

var (
	_ SkillCaster = (*fakeCastCreature)(nil)
	_ SkillCaster = (*effectsActor)(nil)
	_ SkillCaster = (*pvpEffectsActor)(nil)
	_ SkillCaster = (*cursePvpEffectsActor)(nil)
	_ AICaster    = (*fakeCastCreature)(nil)
)

func (*fakeCastCreature) NotePvPSkillTargets([]attackable.Combatant, bool, modelskill.SkillType) {}

func (*fakeCastCreature) TestCursesOnSkillSee(modelskill.Definition, []skilltarget.Actor) bool {
	return false
}

func idleQueue() *sim.Queue { return sim.NewInline(time.Unix(0, 0)).NewQueue("test") }

// Production actors the cast tests drive instead of hand-written stand-ins:
// a hostile NPC as the AI caster whose cast broadcasts are asserted as the
// events it really emits, and a player, a servitor and an NPC as Life Cubic
// heal targets. See docs/agents/test-strategy.md.

// newAICaster returns a monster spawned at the origin of a new world,
// recording the events it emits, with targets spawned into that world at
// their own positions so the caster knows them.
func newAICaster(t *testing.T, id int32, targets ...*fakeCastCreature) (*npc.Hostile, *event.Recorder) {
	t.Helper()
	caster := newCastHostile(t, id, "Monster")
	state := world.New()
	state.Spawn(caster, 0, 0, 0, 0)
	rec := &event.Recorder{}
	caster.Attach(npc.Runtime{World: state, Sink: rec})
	for _, target := range targets {
		state.Spawn(target, target.x, target.y, target.z, 0)
	}
	return caster, rec
}

// definitions is the production skill table holding defs.
func definitions(defs ...modelskill.Definition) *modelskill.Table {
	return modelskill.NewTable(defs)
}

// newHealTargetPlayer returns a player at hp of 1000 max HP, recording the
// events it emits.
func newHealTargetPlayer(hp float64) (*player.Character, *event.Recorder) {
	ch := &player.Character{ID: 1}
	// The base HP the constitution's bonus makes 1000, the fraction dropped:
	// the fake's template has none, and an attribute reads as at least 1.
	ch.SetResourceValues(player.Resources{MaxHP: 1000.5 / statbonus.CONBonus[1], CurrentHP: hp, MaxMP: 100, CurrentMP: 100})
	rec := &event.Recorder{}
	playertest.Assemble(ch, func(a *player.Assembly) { a.Holder = playertest.Listened(ch, rec) })
	return ch, rec
}

// newHealTargetServitor returns a servitor at hp, recording the events it
// emits from then on.
func newHealTargetServitor(t *testing.T, hp float64) (*summon.Actor, *event.Recorder) {
	t.Helper()
	s, err := summon.NewServitor(summon.ServitorConfig{ObjectID: 1, Stats: summon.CombatStats{MaxHP: 1000, MaxMP: 100}})
	if err != nil {
		t.Fatal(err)
	}
	s.SetHP(hp)
	rec := &event.Recorder{}
	s.Attach(summon.Runtime{Sink: rec})
	return s, rec
}

// newHealTargetNPC returns a monster at hp, recording the
// events it emits from then on.
func newHealTargetNPC(t *testing.T, hp int) (*npc.Hostile, *event.Recorder) {
	t.Helper()
	live, err := creature.NewLive(location.Location{}, 100, permissiveGeo{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	live.SetQueue(idleQueue())
	h, err := npc.NewHostile(&npc.Instance{ObjectID: 1, Kind: npc.KindMonster, Template: &npc.Template{ID: 1, Type: "Monster", HPMax: 1000}}, live, castHostileMove{}, castHostileAttack{})
	if err != nil {
		t.Fatal(err)
	}
	h.SetCurrentHP(hp)
	rec := &event.Recorder{}
	h.Attach(npc.Runtime{Sink: rec})
	return h, rec
}
