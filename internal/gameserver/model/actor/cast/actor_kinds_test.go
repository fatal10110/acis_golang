package cast

import (
	"testing"
	"time"

	modelactor "github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// The live creatures the controller casts for, as they are. The live player
// that is a PlayerActor belongs to its connection, which asserts it.
var (
	_ Actor         = (*npc.Folk)(nil)
	_ Actor         = (*npc.Hostile)(nil)
	_ PlayableActor = (*summon.Actor)(nil)
	_ PlayerActor   = castingPlayer{}
	_ PlayerCaster  = (*player.Character)(nil)

	_ npc.FolkCastAI = (*AIController)(nil)
	_ AICaster       = (*npc.Folk)(nil)
	_ SkillCaster    = (*npc.Folk)(nil)
)

// The kinds with a reaction must match its interface, or a landed skill
// would silently skip them.
var (
	_ attackerRecorder = (*npc.Hostile)(nil)

	_ attackedReactor = (*npc.Hostile)(nil)
	_ attackedReactor = (*npc.Folk)(nil)
	_ attackedReactor = (*player.Character)(nil)
	_ attackedReactor = (*summon.Actor)(nil)

	_ skillAttackedReactor = (*npc.Hostile)(nil)
	_ skillAttackedReactor = (*npc.Folk)(nil)
)

// The creatures that hold chance procs.
var (
	_ chanceOwner = (*player.Character)(nil)
	_ skillKnower = (*player.Character)(nil)
	_ chanceOwner = (*npc.Hostile)(nil)
	_ chanceOwner = (*npc.Folk)(nil)
	_ chanceOwner = (*summon.Actor)(nil)
)

// TestOnlyNPCCastsKeepTheFinishPad pins NpcCast's finish timing: an NPC's cast
// stays in flight a quarter second past its cool time, a playable's ends with
// it.
func TestOnlyNPCCastsKeepTheFinishPad(t *testing.T) {
	def := modelskill.Definition{ID: 10, Level: 1, StaticHitTime: true, HitTime: 1000, CoolTime: 300}
	for kind, want := range map[modelactor.Kind]time.Duration{
		modelactor.KindNPC:    550 * time.Millisecond,
		modelactor.KindSummon: 300 * time.Millisecond,
		modelactor.KindPlayer: 300 * time.Millisecond,
	} {
		plan := NewController(&testActor{kind: kind}, nil, nil).buildPlan(&def)
		if plan.FinalDelay != want {
			t.Errorf("kind %d: FinalDelay = %v, want %v", kind, plan.FinalDelay, want)
		}
	}
}

// TestSkillItemCostByCasterKind pins who pays a skill's item cost: a player
// from its own stack, a summon nothing although its owner must carry it, and
// an NPC, which carries nothing, never casts such a skill.
func TestSkillItemCostByCasterKind(t *testing.T) {
	def := modelskill.Definition{ID: 10, Level: 1, StaticHitTime: true, HitTime: 1000, ItemConsumeID: 57, ItemConsumeCount: 2}
	for _, tt := range []struct {
		kind modelactor.Kind
		err  error
		left int
	}{
		{kind: modelactor.KindPlayer, left: 3},
		{kind: modelactor.KindSummon, left: 5},
		{kind: modelactor.KindNPC, err: ErrNotEnoughItems, left: 5},
	} {
		actor := &testActor{kind: tt.kind, mp: 10, hp: 10, items: map[int]int{57: 5}}
		_, err := NewController(actor, nil, nil).Start(time.Unix(1000, 0), testTarget{}, &def)
		if err != tt.err || actor.items[57] != tt.left {
			t.Errorf("kind %d: Start = %v with %d items left, want %v with %d", tt.kind, err, actor.items[57], tt.err, tt.left)
		}
	}
}

// TestPlayerSideComesWithTheKind pins that a caster missing what its kind's
// casts need fails where it is wired, not by silently passing its gates.
func TestPlayerSideComesWithTheKind(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewController accepted a player without the player side")
		}
	}()
	NewController(struct{ Actor }{&testActor{}}, nil, nil)
}
