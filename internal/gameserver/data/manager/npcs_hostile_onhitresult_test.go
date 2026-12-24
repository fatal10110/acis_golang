package manager

import (
	"testing"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// fakeHostileCastDefs is a minimal non-nil actorcast.Definitions: this test
// only needs newLiveHostile to take the castDefs != nil branch, not to
// resolve a real skill.
type fakeHostileCastDefs struct{}

func (fakeHostileCastDefs) Definition(modelskill.Ref) (*modelskill.Definition, bool) {
	return nil, false
}

// TestNewLiveHostileWiresOnHitResultFromEffects pins the other half of issue
// #2350's fix: newLiveHostile must copy EffectHandlers.OnHitResult onto the
// AIController it installs, or a hostile NPC's MagicResist/ManaDrain
// messages silently stop reaching real online targets again. Reverting
// npcs_hostile.go's `OnHitResult: castEffects.OnHitResult` to the old unset
// form fails this test.
func TestNewLiveHostileWiresOnHitResultFromEffects(t *testing.T) {
	inst := &npc.Instance{
		ObjectID: 1,
		Template: &npc.Template{
			ID:          9001,
			Type:        "Monster",
			RunSpeed:    100,
			NoSleepMode: true,
		},
	}

	state := world.New()
	positions := task.NewPositionUpdates(state)

	var got actorcast.EffectResult
	var calls int
	effects := actorcast.EffectHandlers{
		OnHitResult: func(result actorcast.EffectResult) {
			got = result
			calls++
		},
	}

	hostile, _, err := newLiveHostile(inst, 100, blockedHomeGeo{}, positions, &testLog, fakeHostileCastDefs{}, &effects, nil, 0, nil, nil, npcQueues().NewQueue("npc"))
	if err != nil {
		t.Fatalf("newLiveHostile() error: %v", err)
	}

	controller := hostile.AI().CastController()
	cast, ok := controller.(*hostileCast)
	if !ok || cast == nil {
		t.Fatalf("CastController() = %T, want non-nil *hostileCast", controller)
	}
	aiController := &cast.AIController
	if aiController.OnHitResult == nil {
		t.Fatal("AIController.OnHitResult is nil, want it wired from EffectHandlers.OnHitResult")
	}

	aiController.OnHitResult(actorcast.EffectResult{Messages: []handlerskill.Message{handlerskill.AttackFailedMessage{}}})
	if calls != 1 {
		t.Fatalf("OnHitResult calls = %d, want 1", calls)
	}
	if len(got.Messages) != 1 {
		t.Fatalf("OnHitResult Messages = %+v, want one attack failure", got.Messages)
	}
}

// TestNewLiveHostileLeavesOnHitResultUnsetWithoutCastDefs pins the existing
// nil-castDefs no-skills-to-cast contract: no AIController is installed at
// all, so there is nothing to wire an OnHitResult hook onto.
func TestNewLiveHostileLeavesOnHitResultUnsetWithoutCastDefs(t *testing.T) {
	inst := &npc.Instance{
		ObjectID: 2,
		Template: &npc.Template{
			ID:          9002,
			Type:        "Monster",
			RunSpeed:    100,
			NoSleepMode: true,
		},
	}

	state := world.New()
	positions := task.NewPositionUpdates(state)

	hostile, _, err := newLiveHostile(inst, 100, blockedHomeGeo{}, positions, &testLog, nil, &actorcast.EffectHandlers{}, nil, 0, nil, nil, npcQueues().NewQueue("npc"))
	if err != nil {
		t.Fatalf("newLiveHostile() error: %v", err)
	}

	if controller := hostile.AI().CastController(); controller != nil {
		t.Fatalf("CastController() = %v, want nil with no castDefs", controller)
	}
}
