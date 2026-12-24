package manager

import (
	"slices"
	"testing"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// failingSkillHandler lands no skill: it only reports the attack failed.
type failingSkillHandler struct{}

func (failingSkillHandler) Types() []modelskill.SkillType { return []modelskill.SkillType{"FAIL"} }
func (failingSkillHandler) Use(handlerskill.Cast)         {}
func (failingSkillHandler) UseResult(handlerskill.Cast) handlerskill.Result {
	return handlerskill.Result{Messages: []handlerskill.Message{handlerskill.AttackFailedMessage{}}}
}

func skillMessageHostile(t *testing.T, castDefs actorcast.Definitions) *npc.Hostile {
	t.Helper()
	inst := &npc.Instance{
		ObjectID: 1,
		Template: &npc.Template{ID: 9001, Type: "Monster", RunSpeed: 100, NoSleepMode: true},
	}
	effects := actorcast.EffectHandlers{Skills: handlerskill.NewRegistry(failingSkillHandler{})}
	hostile, _, err := newLiveHostile(inst, 100, blockedHomeGeo{}, task.NewPositionUpdates(world.New()), &testLog, castDefs, &effects, nil, 0, nil, nil, npcQueues().NewQueue("npc"))
	if err != nil {
		t.Fatalf("newLiveHostile() error: %v", err)
	}
	return hostile
}

// TestLiveHostileReportsSkillMessages pins the other half of issue #2350's
// fix: the cast controller newLiveHostile installs passes its skill messages
// on to the NPC's own sink, or a hostile NPC's MagicResist and ManaDrain
// stop reaching the players they name.
func TestLiveHostileReportsSkillMessages(t *testing.T) {
	ref := modelskill.Ref{ID: 7, Level: 1}
	hostile := skillMessageHostile(t, modelskill.NewTable([]modelskill.Definition{{ID: 7, Level: 1, SkillType: "FAIL"}}))
	rec := &event.Recorder{}
	hostile.Attach(npc.Runtime{World: world.New(), Sink: rec})

	caller, ok := hostile.AI().CastController().(interface {
		CallSkill(attackable.Combatant, modelskill.Ref)
	})
	if !ok {
		t.Fatalf("CastController() = %T, want one that calls skills", hostile.AI().CastController())
	}
	caller.CallSkill(hostile, ref)

	want := []event.SkillMessage{{Message: handlerskill.AttackFailedMessage{}}}
	if got := event.Of[event.SkillMessage](rec); !slices.Equal(got, want) {
		t.Fatalf("SkillMessage events = %+v, want %+v", got, want)
	}
}

// TestLiveHostileHasNoCastControllerWithoutCastDefs pins the nil-castDefs
// no-skills-to-cast contract: no AIController is installed at all.
func TestLiveHostileHasNoCastControllerWithoutCastDefs(t *testing.T) {
	if controller := skillMessageHostile(t, nil).AI().CastController(); controller != nil {
		t.Fatalf("CastController() = %v, want nil with no castDefs", controller)
	}
}
