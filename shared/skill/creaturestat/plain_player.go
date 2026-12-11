package creaturestat

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// PlayerInput is a player as plain values.
type PlayerInput struct {
	// Template holds the numbers of the player's class. The class's maximum HP,
	// MP and CP at the player's level are not among them: PlayerMaxHP and its
	// kin take them.
	Template  PlayerTemplate
	Level     int
	MageClass bool
	// Henna is what the player's hennas add to each base attribute, as the
	// server grants it.
	Henna PlayerHenna
	// Fists is the weapon of the player's class with nothing in its right hand,
	// nil when unknown.
	Fists *item.Template
	// Worn is every item the player wears, in any order, except that of two
	// rings or two earrings the first takes the left side.
	Worn []PlayerWornItem
	// Skills is every skill the player knows, learned or granted by what it
	// wears, one level per id. The passive ones contribute their functions; the
	// level of Expertise (PlayerExpertiseSkillID) sets the grade penalty.
	Skills []*modelskill.Definition
	// Effects are the stat functions of the effects on the player, in the order
	// the effects were applied (see modbuild.StatFuncs). Their attached
	// conditions are not asked.
	Effects []modifier.Mod[modbuild.Owner]
	// Mount is the mount the player rides, nil on foot.
	Mount *PlayerMount
	// WeightPenalty is the player's overload band, 0 (none) to 4.
	WeightPenalty int
	// SwampMoveBonus is the percentage the swamp the player stands in adds to
	// its move speed, 0 outside one.
	SwampMoveBonus int32
	// Situation is what the player's conditions ask about the moment. Without
	// one no data condition can be asked: every modifier that carries one is
	// left out and reported.
	Situation *PlayerSituation
}

// PlayerHenna is a bonus to each base attribute.
type PlayerHenna struct {
	STR, CON, DEX, INT, WIT, MEN int
}

// PlayerWornItem is one worn item.
type PlayerWornItem struct {
	// Item is the instance, which holds the enchant level, and its template.
	Item modbuild.ItemOwner
	// Augmentation is the stat functions of the item's augmentation that apply,
	// owned by modbuild.OwnerAugmentation.
	Augmentation []modifier.Mod[modbuild.Owner]
}

// PlayerSituation is a Situation with what only a player is asked.
type PlayerSituation struct {
	Situation

	Sitting, Olympiad, Hero bool
	PKKills, PledgeClass    int
	HasClan, ClanLeader     bool
	// ClanCastleID and ClanHallID are what the player's clan owns, 0 for none.
	ClanCastleID, ClanHallID int
	// Race and Sex are the player's ordinals.
	Race, Sex                              int
	InventorySize, InventoryLimit, Charges int
}

// NewPlainPlayer builds a player from in.
//
// Its modifiers are held in this order: the passive skills' by ascending skill
// id, then each worn item's own and its augmentation's, in the order the items
// sit on the paperdoll, then the effects' as given.
//
// unevaluated lists the modifiers that carry a data condition when in has no
// Situation to ask it of. The player's stats leave them out, so they are
// wrong whenever it is not empty.
func NewPlainPlayer(in PlayerInput) (p Plain[PlayerFacts], unevaluated []modifier.Mod[modbuild.Owner], err error) {
	skills, err := sortedSkills(in.Skills)
	if err != nil {
		return p, nil, err
	}
	worn, err := wornPositions(in.Worn)
	if err != nil {
		return p, nil, err
	}

	base := &plainPlayer{
		template: in.Template, level: in.Level, mage: in.MageClass, henna: in.Henna,
		fists: in.Fists, swamp: in.SwampMoveBonus, weightPenalty: in.WeightPenalty,
		chain: plainChain{kind: Player},
	}
	if in.Mount != nil {
		base.mount, base.mounted = *in.Mount, true
	}

	var held []modifier.Mod[modbuild.Owner]
	known := make(map[int]int, len(skills))
	for _, def := range skills {
		known[int(def.ID)] = def.Level
		if def.Activation != modelskill.ActivationPassive {
			continue
		}
		fns, err := modbuild.PassiveFuncs(*def, modbuild.OwnerSkill)
		if err != nil {
			return p, nil, fmt.Errorf("skill %d level %d: %w", def.ID, def.Level, err)
		}
		held = append(held, fns...)
	}

	var templates []*item.Template
	for position, w := range worn {
		if w == nil {
			continue
		}
		base.worn[position] = w.Item.Tmpl
		templates = append(templates, w.Item.Tmpl)
		fns, err := modbuild.ItemModifierFuncs(w.Item, modbuild.OwnerItem)
		if err != nil {
			return p, nil, err
		}
		held = append(append(held, fns...), w.Augmentation...)
	}
	base.weaponPenalty, base.armorPenalty = PlayerGradePenalty(known[PlayerExpertiseSkillID], templates)

	var facts PlayerFacts = base
	if in.Situation != nil {
		situation := *in.Situation
		situation.Effects = maps.Clone(situation.Effects)
		s := &situatedPlayer{
			plainPlayer: base,
			situated:    situated{&situation.Situation},
			p:           &situation,
			skills:      known,
		}
		facts, p.Self = s, s
	}
	base.facts = facts

	effects := effectMods(in.Effects)
	unevaluated = modbuild.Unevaluable(append(slices.Clip(held), effects...), facts)
	base.chain.mods = modifier.GroupStatMods(append(modbuild.Attachable(held, p.Self), effects...))
	p.Chain, p.Facts = &base.chain, facts
	return p, unevaluated, nil
}

// sortedSkills returns skills by ascending id.
func sortedSkills(skills []*modelskill.Definition) ([]*modelskill.Definition, error) {
	if slices.Contains(skills, nil) {
		return nil, fmt.Errorf("nil skill definition")
	}
	out := slices.Clone(skills)
	slices.SortFunc(out, func(a, b *modelskill.Definition) int { return cmp.Compare(a.ID, b.ID) })
	for i := 1; i < len(out); i++ {
		if out[i].ID == out[i-1].ID {
			return nil, fmt.Errorf("skill %d listed twice", out[i].ID)
		}
	}
	return out, nil
}

// wornPositions places each of worn at its paperdoll position.
func wornPositions(worn []PlayerWornItem) (positions [item.PaperdollSlots]*PlayerWornItem, err error) {
	for i := range worn {
		tmpl := worn[i].Item.Tmpl
		if tmpl == nil || worn[i].Item.Inst == nil {
			return positions, fmt.Errorf("worn item %d lacks its instance or template", i)
		}
		slot := tmpl.Slot
		switch slot {
		case item.SlotLREar:
			slot = freeSide(&positions, item.SlotLEar, item.SlotREar)
		case item.SlotLRFinger:
			slot = freeSide(&positions, item.SlotLFinger, item.SlotRFinger)
		}
		position, ok := slot.PaperdollIndex()
		if !ok {
			return positions, fmt.Errorf("item %d cannot be worn by a player", tmpl.ID)
		}
		if positions[position] != nil {
			return positions, fmt.Errorf("item %d: its paperdoll position is taken", tmpl.ID)
		}
		positions[position] = &worn[i]
	}
	return positions, nil
}

// freeSide is left, or right once left is taken.
func freeSide(positions *[item.PaperdollSlots]*PlayerWornItem, left, right item.Slot) item.Slot {
	if position, ok := left.PaperdollIndex(); ok && positions[position] == nil {
		return left
	}
	return right
}

// plainPlayer is a plain player without a situation: the finals can read it,
// but it is no conditions.Actor.
type plainPlayer struct {
	template      PlayerTemplate
	level         int
	mage          bool
	henna         PlayerHenna
	fists         *item.Template
	worn          [item.PaperdollSlots]*item.Template
	mount         PlayerMount
	mounted       bool
	weaponPenalty bool
	armorPenalty  int
	weightPenalty int
	swamp         int32
	chain         plainChain
	// facts is the value the chain runs for: this player, or the
	// situatedPlayer around it.
	facts PlayerFacts
}

var _ PlayerFacts = (*plainPlayer)(nil)

func (p *plainPlayer) attribute(s stat.Stat) int { return PlayerAttribute(&p.chain, p.facts, s) }

func (p *plainPlayer) STR() int { return p.attribute(stat.StatSTR) }
func (p *plainPlayer) CON() int { return p.attribute(stat.StatCON) }
func (p *plainPlayer) DEX() int { return p.attribute(stat.StatDEX) }
func (p *plainPlayer) INT() int { return p.attribute(stat.StatINT) }
func (p *plainPlayer) WIT() int { return p.attribute(stat.StatWIT) }
func (p *plainPlayer) MEN() int { return p.attribute(stat.StatMEN) }

func (p *plainPlayer) Level() int          { return PlayerLevel(p.level) }
func (p *plainPlayer) LevelMod() float64   { return PlayerLevelMod(p.level) }
func (p *plainPlayer) CharacterLevel() int { return p.level }
func (p *plainPlayer) IsSummon() bool      { return false }
func (p *plainPlayer) IsMageClass() bool   { return p.mage }

func (p *plainPlayer) HennaBonus(s stat.Stat) float64 {
	switch s {
	case stat.StatSTR:
		return float64(p.henna.STR)
	case stat.StatCON:
		return float64(p.henna.CON)
	case stat.StatDEX:
		return float64(p.henna.DEX)
	case stat.StatINT:
		return float64(p.henna.INT)
	case stat.StatWIT:
		return float64(p.henna.WIT)
	case stat.StatMEN:
		return float64(p.henna.MEN)
	default:
		return 0
	}
}

func (p *plainPlayer) Template() (PlayerTemplate, bool) { return p.template, true }

func (p *plainPlayer) Mount() (PlayerMount, bool) { return p.mount, p.mounted }

// at is the template worn at the position of slot, nil for none.
func (p *plainPlayer) at(slot item.Slot) *item.Template {
	position, ok := slot.PaperdollIndex()
	if !ok {
		return nil
	}
	return p.worn[position]
}

func (p *plainPlayer) Wears(slot int) bool {
	var s item.Slot
	switch slot {
	case funcs.SlotLFinger:
		s = item.SlotLFinger
	case funcs.SlotRFinger:
		s = item.SlotRFinger
	case funcs.SlotLEar:
		s = item.SlotLEar
	case funcs.SlotREar:
		s = item.SlotREar
	case funcs.SlotNeck:
		s = item.SlotNeck
	case funcs.SlotHead:
		s = item.SlotHead
	case funcs.SlotChest:
		s = item.SlotChest
	case funcs.SlotLegs:
		s = item.SlotLegs
	case funcs.SlotGloves:
		s = item.SlotGloves
	case funcs.SlotFeet:
		s = item.SlotFeet
	default:
		return false
	}
	return p.at(s) != nil
}

func (p *plainPlayer) ChestItem() *item.Template { return p.at(item.SlotChest) }

func (p *plainPlayer) HasEquipped(slotMask int) bool { return PlayerHasEquipped(p, slotMask) }

func (p *plainPlayer) HasWeaponEquipped() bool { return PlayerHasWeapon(p.at(item.SlotRHand)) }

func (p *plainPlayer) Weapon() *item.Template {
	if held := p.at(item.SlotRHand); held != nil && held.Weapon != nil {
		return held
	}
	return p.fists
}

func (p *plainPlayer) WeaponGradePenalty() bool { return p.weaponPenalty }
func (p *plainPlayer) ArmorGradePenalty() int   { return p.armorPenalty }
func (p *plainPlayer) SwampMoveBonus() int32    { return p.swamp }

func (p *plainPlayer) WeightSpeedMultiplier() float64 {
	return PlayerWeightSpeedMultiplier(p.weightPenalty)
}

// wearingType reports whether the worn weapons and armor include a type of
// mask. A chest piece and a leg piece count only as a pair of one type.
func (p *plainPlayer) wearingType(mask int32) bool {
	chest, legs := p.at(item.SlotChest), p.at(item.SlotLegs)
	pair := chest != nil && legs != nil && chest.Mask() == legs.Mask()
	var worn int32
	for _, t := range p.worn {
		if t == nil || ((t.Slot == item.SlotChest || t.Slot == item.SlotLegs) && !pair) {
			continue
		}
		worn |= t.Mask()
	}
	return worn&mask != 0
}

// situatedPlayer is a plain player a condition can test.
type situatedPlayer struct {
	*plainPlayer
	situated
	p      *PlayerSituation
	skills map[int]int
}

var (
	_ PlayerFacts            = (*situatedPlayer)(nil)
	_ conditions.PlayerActor = (*situatedPlayer)(nil)
	_ conditions.SeedActor   = (*situatedPlayer)(nil)
	_ conditions.ForceActor  = (*situatedPlayer)(nil)
)

// IsRiding holds on a strider only: a wyvern rider is flying.
func (s *situatedPlayer) IsRiding() bool { return s.mounted && s.mount.Kind == PlayerMountStrider }
func (s *situatedPlayer) IsFlying() bool { return s.mounted && s.mount.Kind == PlayerMountWyvern }

func (s *situatedPlayer) ActiveSkillLevel(id int) (int, bool) {
	level := s.skills[id]
	return level, level > 0
}

// TargetID and RaceOrdinal name NPCs and doors only.
func (s *situatedPlayer) TargetID() (int, bool)    { return 0, false }
func (s *situatedPlayer) RaceOrdinal() (int, bool) { return 0, false }

func (s *situatedPlayer) IsSitting() bool             { return s.p.Sitting }
func (s *situatedPlayer) IsInOlympiadMode() bool      { return s.p.Olympiad }
func (s *situatedPlayer) IsHero() bool                { return s.p.Hero }
func (s *situatedPlayer) PkKills() int                { return s.p.PKKills }
func (s *situatedPlayer) PledgeClass() int            { return s.p.PledgeClass }
func (s *situatedPlayer) IsClanLeader() bool          { return s.p.ClanLeader }
func (s *situatedPlayer) HasClan() bool               { return s.p.HasClan }
func (s *situatedPlayer) ClanCastleID() int           { return s.p.ClanCastleID }
func (s *situatedPlayer) ClanHasAnyCastle() bool      { return s.p.ClanCastleID > 0 }
func (s *situatedPlayer) ClanHallID() int             { return s.p.ClanHallID }
func (s *situatedPlayer) ClanHasAnyClanHall() bool    { return s.p.ClanHallID > 0 }
func (s *situatedPlayer) Race() int                   { return s.p.Race }
func (s *situatedPlayer) Sex() int                    { return s.p.Sex }
func (s *situatedPlayer) WeightPenalty() int          { return s.weightPenalty }
func (s *situatedPlayer) InventorySize() int          { return s.p.InventorySize }
func (s *situatedPlayer) InventoryLimit() int         { return s.p.InventoryLimit }
func (s *situatedPlayer) Charges() int                { return s.p.Charges }
func (s *situatedPlayer) IsWearingType(mask int) bool { return s.wearingType(int32(mask)) }

// An elemental seed's power and a charged force's level are the level of its
// effect.
func (s *situatedPlayer) SeedPower(skillID int) int          { return s.s.Effects[skillID] }
func (s *situatedPlayer) ForceLevel(skillID int) (int, bool) { return s.ActiveEffectLevel(skillID) }
