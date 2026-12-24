package manager

import (
	"slices"
	"testing"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// reactingHostile logs the reactions a landed skill calls on it.
type reactingHostile struct {
	*npc.Hostile
	calls []string
}

func (h *reactingHostile) RecordAttacker(attackable.Combatant) { h.calls = append(h.calls, "record") }

func (h *reactingHostile) NotifyAttacked(attackable.Combatant) { h.calls = append(h.calls, "attacked") }

func (h *reactingHostile) SkillAttacked(attackable.Combatant, modelskill.Definition) {
	h.calls = append(h.calls, "skill attacked")
}

type noopSkillHandler struct{}

func (noopSkillHandler) Types() []modelskill.SkillType { return []modelskill.SkillType{"DUMMY"} }
func (noopSkillHandler) Use(handlerskill.Cast)         {}

// TestSkillAtAttackerRefReachesItsReactions casts an offensive debuff at the
// reference a hostile NPC's victims know it by: the NPC behind it reacts as
// it does when it is the target itself.
func TestSkillAtAttackerRefReachesItsReactions(t *testing.T) {
	t.Parallel()
	state := world.New()
	caster, _ := newTeleportTestHostile(t, 1, fakeGeo{}, nil, state)
	target, _ := newTeleportTestHostile(t, 2, fakeGeo{}, nil, state)
	reacting := &reactingHostile{Hostile: target}

	actorcast.ApplyResolvedEffectsResult(
		actorcast.EffectHandlers{Skills: handlerskill.NewRegistry(noopSkillHandler{})},
		caster, []skilltarget.Actor{&creatureActorRef{reacting}},
		modelskill.Definition{Offensive: true, Debuff: true, SkillType: "DUMMY"})

	if want := []string{"record", "attacked", "skill attacked"}; !slices.Equal(reacting.calls, want) {
		t.Fatalf("reactions = %q, want %q", reacting.calls, want)
	}
}
