package creaturestat

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
)

// NPCInput is a non-player creature as plain values.
type NPCInput struct {
	// Numbers and the six attributes are its template's, Level its template's
	// level.
	Numbers                      NPCNumbers
	Level                        int
	STR, CON, DEX, INT, WIT, MEN int
	// Passives are the template's passive skills, in the template's order.
	// Their functions apply whatever each skill's activation.
	Passives []*modelskill.Definition
	// Effects are the stat functions of the effects on the creature, in the
	// order the effects were applied. Their attached conditions are not asked.
	Effects []modifier.Mod[modbuild.Owner]
	// Situation is what the creature's conditions ask about the moment. Without
	// one no data condition can be asked: every modifier that carries one is
	// left out and reported.
	Situation *NPCSituation
}

// NPCSituation is a Situation with what only a non-player creature is asked.
type NPCSituation struct {
	Situation

	// TemplateID and Race are the template's id and race ordinal, as a
	// condition on a target matches them.
	TemplateID, Race int
	// Skills maps the id of each skill the template grants to its level.
	Skills map[int]int
}

// NewPlainNPC builds a non-player creature from in. Its modifiers are held in
// this order: the passives', then the effects', each as given.
//
// unevaluated lists the modifiers that carry a data condition when in has no
// Situation to ask it of. The creature's stats leave them out, so they are
// wrong whenever it is not empty.
func NewPlainNPC(in NPCInput) (n Plain[NPCFacts], unevaluated []modifier.Mod[modbuild.Owner], err error) {
	var held []modifier.Mod[modbuild.Owner]
	for _, def := range in.Passives {
		if def == nil {
			return n, nil, errors.New("nil skill definition")
		}
		fns, err := modbuild.SkillStatFuncs(*def, modbuild.OwnerSkill)
		if errors.Is(err, modbuild.ErrEnchantNeedsItem) {
			continue
		}
		if err != nil {
			return n, nil, fmt.Errorf("template passive skill %d level %d: %w", def.ID, def.Level, err)
		}
		held = append(held, fns...)
	}

	base := &plainNPC{in: in}
	var facts NPCFacts = base
	if in.Situation != nil {
		situation := *in.Situation
		situation.Effects = maps.Clone(situation.Effects)
		situation.Skills = maps.Clone(situation.Skills)
		s := &situatedNPC{plainNPC: base, situated: situated{&situation.Situation}, n: &situation}
		facts, n.Self = s, s
	}

	effects := effectMods(in.Effects)
	unevaluated = modbuild.Unevaluable(append(slices.Clip(held), effects...), facts)
	chain := &plainChain{kind: NPC, mods: modifier.GroupStatMods(append(modbuild.Attachable(held, n.Self), effects...))}
	n.Chain, n.Facts = chain, facts
	return n, unevaluated, nil
}

// plainNPC is a plain non-player creature without a situation: the finals can
// read it, but it is no conditions.Actor.
type plainNPC struct{ in NPCInput }

var _ NPCFacts = (*plainNPC)(nil)

func (n *plainNPC) NPCNumbers() NPCNumbers { return n.in.Numbers }

func (n *plainNPC) STR() int { return n.in.STR }
func (n *plainNPC) CON() int { return n.in.CON }
func (n *plainNPC) DEX() int { return n.in.DEX }
func (n *plainNPC) INT() int { return n.in.INT }
func (n *plainNPC) WIT() int { return n.in.WIT }
func (n *plainNPC) MEN() int { return n.in.MEN }

func (n *plainNPC) Level() int        { return NPCLevel(n.in.Level) }
func (n *plainNPC) LevelMod() float64 { return NPCLevelMod(n.Level()) }
func (n *plainNPC) IsSummon() bool    { return false }

// situatedNPC is a plain non-player creature a condition can test.
type situatedNPC struct {
	*plainNPC
	situated
	n *NPCSituation
}

var (
	_ NPCFacts         = (*situatedNPC)(nil)
	_ conditions.Actor = (*situatedNPC)(nil)
)

// A non-player creature neither rides nor flies.
func (s *situatedNPC) IsRiding() bool { return false }
func (s *situatedNPC) IsFlying() bool { return false }

func (s *situatedNPC) ActiveSkillLevel(id int) (int, bool) {
	level, ok := s.n.Skills[id]
	return level, ok
}

func (s *situatedNPC) TargetID() (int, bool)    { return s.n.TemplateID, true }
func (s *situatedNPC) RaceOrdinal() (int, bool) { return s.n.Race, true }
