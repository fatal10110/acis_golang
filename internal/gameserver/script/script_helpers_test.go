package script

import (
	"context"
	"slices"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/questlog"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

type acceptingJournal struct{}

func (acceptingJournal) ApplyJournal(context.Context, int32, []questlog.Write) error { return nil }

// SetInt stores the number in decimal, as GetInt reads it back.
func TestQuestStateSetInt(t *testing.T) {
	c, err := player.NewCharacter(1,
		&player.Template{HPTable: []float64{1}, MPTable: []float64{1}, CPTable: []float64{1}},
		"account", "name", 0, 0, 0, player.SexMale)
	if err != nil {
		t.Fatal(err)
	}
	lanes := persist.New(zerolog.Nop())
	t.Cleanup(func() {
		if err := lanes.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	st := NewQuests(acceptingJournal{}, lanes, zerolog.Nop()).NewState(c, &Script{Name: "Q001_LettersOfLove", QuestID: 1})

	for v, want := range map[int32]string{0: "0", -5: "-5", 2147483647: "2147483647", -2147483648: "-2147483648"} {
		st.SetInt("key", v)
		if got, ok := st.Get("key"); !ok || got != want || st.GetInt("key") != v {
			t.Errorf("SetInt(%d) stored %q, %v; want %q", v, got, ok, want)
		}
	}
}

// RndBetween takes exactly one draw over the hi-lo+1 values of [lo, hi].
func TestRndBetween(t *testing.T) {
	rand, bounds := draws(0, 3, 150, 0)
	s := &Script{env: &Env{Rand: rand}}

	got := []int{s.RndBetween(1836, 1839), s.RndBetween(1836, 1839), s.RndBetween(-150, 150), s.RndBetween(7, 7)}

	if want := []int{1836, 1839, 0, 7}; !slices.Equal(got, want) {
		t.Fatalf("RndBetween = %v, want %v", got, want)
	}
	if want := []int{4, 4, 301, 1}; !slices.Equal(*bounds, want) {
		t.Fatalf("draw bounds %v, want %v", *bounds, want)
	}
}

// gatedCast is a civilian NPC's cast runtime that queues every cast at the
// requested target, unless refuse has its condition checks fail.
type gatedCast struct {
	npc.FolkCastAI
	refuse bool
}

func (g *gatedCast) CanDesire(attackable.Combatant, skill.Ref) bool { return !g.refuse }

func (g *gatedCast) FinalTarget(target attackable.Combatant, _ skill.Ref) attackable.Combatant {
	return target
}

// CastByType asks for a cast of the skill the template lists under the type,
// with the reuse and cost checks, closing in on the target. A type the
// template does not list asks nothing.
func TestNPCCastByType(t *testing.T) {
	ref := skill.Ref{ID: 4045, Level: 3}
	inst, err := npc.NewInstance(100, &npc.Template{
		ID: 30001, TemplateID: 30001, Type: "Merchant", Name: "Grocer", Level: 1, HPMax: 10,
		SkillsByType: map[npc.SkillType]skill.Ref{npc.SkillTypeBuff: ref},
	})
	if err != nil {
		t.Fatal(err)
	}
	f, err := npc.NewFolk(inst)
	if err != nil {
		t.Fatal(err)
	}
	gate := &gatedCast{}
	f.SetCaster(nil, gate)
	n := NPCOf(f)

	n.CastByType(n, npc.SkillTypeDebuff, 1000000)
	gate.refuse = true
	n.CastByType(n, npc.SkillTypeBuff, 1000000)
	if got := f.Desires().Len(); got != 0 {
		t.Fatalf("an unlisted type or a refused cast queued %d desires", got)
	}

	gate.refuse = false
	n.CastByType(n, npc.SkillTypeBuff, 1000000)
	d, ok := f.Desires().Peek()
	if !ok || d.Kind() != ai.IntentionCast || d.Action.(ai.CastAction).Skill != ref || d.Weight != 1000000 || !ai.MovesToTarget(d.Action) ||
		d.FinalTarget() != attackable.Combatant(f) {
		t.Fatalf("queued desire = %+v, %v", d, ok)
	}
}
