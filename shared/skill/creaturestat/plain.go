package creaturestat

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// A caller with no running creature, such as a client planning a fight,
// builds one from plain values with NewPlainPlayer, NewPlainNPC or
// NewPlainSummon and passes its Chain and Facts to the finals of its kind:
//
//	p, unevaluated, err := creaturestat.NewPlainPlayer(in)
//	pAtk := creaturestat.PlayerPAtk(p.Chain, p.Facts, nil)
//
// A plain creature is never changed once built, so any number of goroutines
// may read it; build a new one when the input changes. The one thing it reads
// live is the enchant level of a worn item's instance.
//
// The modifiers of a stat are held in a fixed order, which each constructor
// documents. The order matters only between modifiers of one calculation
// phase, whose additions and multiplications do not round alike in every
// order: a creature holding the same modifiers in another order can differ in
// the last bit of a value.

// Plain is a creature built from plain values.
type Plain[F stat.Actor] struct {
	// Chain is the creature's modifiers around the builtin steps of its kind.
	Chain Resolver
	// Facts is the creature as the finals of its kind read it.
	Facts F
	// Self is the creature as a condition tests it, the target to pass to
	// another creature's final. It is nil when the input held no situation.
	Self conditions.Actor
}

// Situation is what a data condition asks about a creature at the moment its
// stats are computed, beyond what its constructor works out from the rest of
// the input. Every field is read as given: a zero HPRatio is a creature with
// no HP left.
type Situation struct {
	// HPRatio and MPRatio are the current points over the maximum, in [0,1].
	HPRatio, MPRatio float64
	// X, Y, Z and Heading place the creature and say which way it faces.
	X, Y, Z, Heading int
	Moving, Running  bool
	Night            bool
	// Effects maps the skill id of each effect on the creature to its level.
	Effects map[int]int
}

// situated answers the conditions a Situation settles for every kind of
// creature.
type situated struct{ s *Situation }

func (c situated) HPRatio() float64    { return c.s.HPRatio }
func (c situated) MPRatio() float64    { return c.s.MPRatio }
func (c situated) X() int              { return c.s.X }
func (c situated) Y() int              { return c.s.Y }
func (c situated) Z() int              { return c.s.Z }
func (c situated) CurrentHeading() int { return c.s.Heading }
func (c situated) IsMoving() bool      { return c.s.Moving }
func (c situated) IsRunning() bool     { return c.s.Running }
func (c situated) IsNight() bool       { return c.s.Night }

func (c situated) ActiveEffectLevel(skillID int) (int, bool) {
	level, ok := c.s.Effects[skillID]
	return level, ok
}

func (c situated) IsBehind(other conditions.Actor) bool {
	return facingOf(other).IsBehind(location.Location{X: c.s.X, Y: c.s.Y, Z: c.s.Z})
}

func (c situated) IsInFrontOf(other conditions.Actor) bool {
	return facingOf(other).IsInFrontOf(location.Location{X: c.s.X, Y: c.s.Y, Z: c.s.Z})
}

func facingOf(a conditions.Actor) location.OrientedLocation {
	return location.OrientedLocation{
		Location: location.Location{X: a.X(), Y: a.Y(), Z: a.Z()},
		Heading:  a.CurrentHeading(),
	}
}

// plainChain is the Resolver of a plain creature.
type plainChain struct {
	kind Kind
	mods *modifier.StatMods[modbuild.Owner]
}

func (c *plainChain) Calc(s stat.Stat, actor stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	return c.mods.Calc(s, Builtin(c.kind, s), actor, base, target, skill)
}

// effectMods returns effects as attached: whether an effect's attached
// condition held was settled when it was applied, so nothing asks it again.
func effectMods(effects []modifier.Mod[modbuild.Owner]) []modifier.Mod[modbuild.Owner] {
	out := make([]modifier.Mod[modbuild.Owner], len(effects))
	for i, m := range effects {
		m.Attach, m.AttachSkill = nil, nil
		out[i] = m
	}
	return out
}
