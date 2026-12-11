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
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// SummonInput is a pet or servitor as plain values.
type SummonInput struct {
	// Numbers are the creature's own: a pet's of its level, a servitor's of
	// its template. Its regeneration is the template's for both.
	Numbers SummonNumbers
	// Level is the creature's level, and the six attributes are the ones its
	// data holds. A summon's stats are computed at least at level one, and
	// a missing attribute (zero or less) is read as its default.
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
	Situation *SummonSituation
}

// SummonSituation is a Situation with what only a summon is asked. A summon
// is no NPC or door, so a condition on its template id or race never matches
// it.
type SummonSituation struct {
	Situation

	// Skills maps the id of each skill the template grants, passive or not,
	// to its level.
	Skills map[int]int
}

// NewPlainSummon builds a pet or servitor from in. Its modifiers are held in
// this order: the passives', then the effects', each as given.
//
// The finals that take the pet's weight band, hunger or stance take them as
// arguments: they are not part of the input.
//
// unevaluated lists the modifiers that carry a data condition when in has no
// Situation to ask it of. The creature's stats leave them out, so they are
// wrong whenever it is not empty.
func NewPlainSummon(in SummonInput) (s Plain[SummonFacts], unevaluated []modifier.Mod[modbuild.Owner], err error) {
	var held []modifier.Mod[modbuild.Owner]
	for _, def := range in.Passives {
		if def == nil {
			return s, nil, errors.New("nil skill definition")
		}
		fns, err := modbuild.SkillStatFuncs(*def, modbuild.OwnerSkill)
		if errors.Is(err, modbuild.ErrEnchantNeedsItem) {
			continue
		}
		if err != nil {
			return s, nil, fmt.Errorf("template passive skill %d level %d: %w", def.ID, def.Level, err)
		}
		held = append(held, fns...)
	}

	base := &plainSummon{in: in}
	var facts SummonFacts = base
	if in.Situation != nil {
		situation := *in.Situation
		situation.Effects = maps.Clone(situation.Effects)
		situation.Skills = maps.Clone(situation.Skills)
		c := &situatedSummon{plainSummon: base, situated: situated{&situation.Situation}, s: &situation}
		facts, s.Self = c, c
	}

	effects := effectMods(in.Effects)
	unevaluated = modbuild.Unevaluable(append(slices.Clip(held), effects...), facts)
	chain := &plainChain{kind: Summon, mods: modifier.GroupStatMods(append(modbuild.Attachable(held, s.Self), effects...))}
	s.Chain, s.Facts = chain, facts
	return s, unevaluated, nil
}

// plainSummon is a plain summon without a situation: the finals can read it,
// but it is no conditions.Actor.
type plainSummon struct{ in SummonInput }

var _ SummonFacts = (*plainSummon)(nil)

func (s *plainSummon) SummonNumbers() SummonNumbers { return s.in.Numbers }

func (s *plainSummon) STR() int { return SummonAttribute(stat.StatSTR, s.in.STR) }
func (s *plainSummon) CON() int { return SummonAttribute(stat.StatCON, s.in.CON) }
func (s *plainSummon) DEX() int { return SummonAttribute(stat.StatDEX, s.in.DEX) }
func (s *plainSummon) INT() int { return SummonAttribute(stat.StatINT, s.in.INT) }
func (s *plainSummon) WIT() int { return SummonAttribute(stat.StatWIT, s.in.WIT) }
func (s *plainSummon) MEN() int { return SummonAttribute(stat.StatMEN, s.in.MEN) }

func (s *plainSummon) Level() int        { return SummonLevel(s.in.Level) }
func (s *plainSummon) LevelMod() float64 { return SummonLevelMod(s.Level()) }
func (s *plainSummon) IsSummon() bool    { return true }

// situatedSummon is a plain summon a condition can test.
type situatedSummon struct {
	*plainSummon
	situated
	s *SummonSituation
}

var (
	_ SummonFacts      = (*situatedSummon)(nil)
	_ conditions.Actor = (*situatedSummon)(nil)
)

// A summon neither rides nor flies.
func (s *situatedSummon) IsRiding() bool { return false }
func (s *situatedSummon) IsFlying() bool { return false }

func (s *situatedSummon) ActiveSkillLevel(id int) (int, bool) {
	level, ok := s.s.Skills[id]
	return level, ok
}

// A summon is no NPC or door: a condition on a target's id or race never
// matches it.
func (s *situatedSummon) TargetID() (int, bool)    { return 0, false }
func (s *situatedSummon) RaceOrdinal() (int, bool) { return 0, false }
