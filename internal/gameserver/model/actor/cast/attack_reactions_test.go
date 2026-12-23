package cast

import (
	"fmt"
	"slices"
	"testing"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	modelactor "github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// reactingActor logs the reactions a landed skill calls on it.
type reactingActor struct {
	effectsActor
	log *[]string
}

func (a *reactingActor) note(call string) { *a.log = append(*a.log, fmt.Sprintf("%s %d", call, a.id)) }

func (a *reactingActor) RecordAttacker(attackable.Combatant) { a.note("record") }
func (a *reactingActor) NotifyAttacked(attackable.Combatant) { a.note("attacked") }
func (a *reactingActor) SkillAttacked(attackable.Combatant, modelskill.Definition) {
	a.note("skill attacked")
}

// loggingSkillHandler logs when the skill's effects run.
type loggingSkillHandler struct {
	recordingSkillHandler
	log *[]string
}

func (h *loggingSkillHandler) UseResult(handlerskill.Cast) handlerskill.Result {
	*h.log = append(*h.log, "effects")
	return handlerskill.Result{}
}

// TestOffensiveSkillReactionOrder pins which reactions a landed skill calls
// on its targets and where they fall around its effects. The plain target
// between the two reacting ones has no reaction of its own.
func TestOffensiveSkillReactionOrder(t *testing.T) {
	t.Parallel()
	attacked := []string{"record 2", "attacked 2", "record 4", "attacked 4", "effects"}
	for _, tc := range []struct {
		name string
		def  modelskill.Definition
		want []string
	}{
		{"offensive", modelskill.Definition{Offensive: true, SkillType: "DUMMY"}, attacked},
		{"offensive debuff", modelskill.Definition{Offensive: true, Debuff: true, SkillType: "DUMMY"}, slices.Concat(attacked, []string{"skill attacked 2", "skill attacked 4"})},
		{"offensive with aggro points", modelskill.Definition{Offensive: true, AggroPoints: 1, SkillType: "DUMMY"}, slices.Concat(attacked, []string{"skill attacked 2", "skill attacked 4"})},
		{"aggro reduction", modelskill.Definition{Offensive: true, SkillType: modelskill.SkillTypeAggReduce}, []string{"effects"}},
		{"beneficial", modelskill.Definition{AggroPoints: 1, SkillType: "DUMMY"}, []string{"effects"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var log []string
			handler := &loggingSkillHandler{log: &log}
			handler.skillTypes = []modelskill.SkillType{tc.def.SkillType}
			target := func(id int32) *reactingActor {
				return &reactingActor{effectsActor: effectsActor{id: id, kind: modelactor.KindNPC}, log: &log}
			}
			affected := []skilltarget.Actor{target(2), &effectsActor{id: 3, kind: modelactor.KindDoor}, target(4)}

			ApplyResolvedEffectsResult(EffectHandlers{Skills: handlerskill.NewRegistry(handler)},
				&effectsActor{id: 1, kind: modelactor.KindNPC}, affected, tc.def)
			if !slices.Equal(log, tc.want) {
				t.Fatalf("calls = %q, want %q", log, tc.want)
			}
		})
	}
}
