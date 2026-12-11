package modbuild

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// ItemOwner is one equipped item instance and its template: what the item's
// stat functions are built from, and where their enchant amounts come from.
// As an owner it is Inst alone, so removing by owner drops only the
// functions attached for that specific instance even when another equipped
// item shares its template, and drops them whatever template it is given:
// Tmpl is the template the functions were attached with, which an item
// template reload may since have replaced or removed.
// EnchantLevel reads Inst's live snapshot on every call rather than a value
// captured at attach time, so a scroll of enchant used on an
// already-equipped item needs no explicit re-attach.
type ItemOwner struct {
	Inst *item.Instance
	Tmpl *item.Template
}

// EnchantLevel reads Inst's live enchant level.
func (o ItemOwner) EnchantLevel() int {
	if o.Inst == nil {
		return 0
	}
	return o.Inst.Snapshot().EnchantLevel
}

// Weapon reports Tmpl's weapon type, if any.
func (o ItemOwner) Weapon() (item.WeaponType, bool) {
	if o.Tmpl == nil || o.Tmpl.Weapon == nil {
		return 0, false
	}
	return o.Tmpl.Weapon.Type, true
}

// Crystal reports Tmpl's crystal grade.
func (o ItemOwner) Crystal() item.CrystalType {
	if o.Tmpl == nil {
		return item.CrystalNone
	}
	return o.Tmpl.Crystal
}

// EnchantedItem is what an enchant op of this item reads, its enchant level
// live. The zero ItemOwner reads as level zero.
func (o ItemOwner) EnchantedItem() modifier.EnchantedItem {
	weapon, isWeapon := o.Weapon()
	return modifier.EnchantedItem{
		Level:    o.EnchantLevel(),
		Crystal:  o.Crystal(),
		Weapon:   weapon,
		IsWeapon: isWeapon,
	}
}

// ItemModifierFuncs builds the stat functions src.Tmpl.Modifiers contributes
// while equipped, attributed to ownerOf(src), in modifier order.
func ItemModifierFuncs[O modifier.Owner[O]](src ItemOwner, ownerOf func(ItemOwner) O) ([]modifier.Mod[O], error) {
	if src.Tmpl == nil {
		return nil, nil
	}
	owner := ownerOf(src)
	mods := make([]modifier.Mod[O], 0, len(src.Tmpl.Modifiers))
	for _, mod := range src.Tmpl.Modifiers {
		gate, attach, err := itemModifierCondition(mod)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", src.Tmpl.ID, err)
		}
		s, err := stat.ByName(mod.Stat)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", src.Tmpl.ID, err)
		}
		op, err := itemOp(mod.Op)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", src.Tmpl.ID, err)
		}
		mods = append(mods, modifier.Mod[O]{Stat: s, Op: op, Value: mod.Value, Cond: gate, Owner: owner, Attach: attach})
	}
	return mods, nil
}

// itemModifierCondition builds the same gate and attached condition as a
// skill func template's, converting item.StatModifier's own
// Condition/AttachCondition (an XML-shape twin of modelskill.Condition/
// ConditionClause, parsed independently for item templates) to the shared
// tree first. An item's func has no owning skill: its attached <cond> is
// tested with none.
func itemModifierCondition(mod item.StatModifier) (modifier.Condition, conditions.Condition, error) {
	gate, err := gateOf(conditions.CompiledItemNode(mod.Condition))
	if err != nil {
		return nil, nil, err
	}
	attach, err := conditions.CompiledItemUse(mod.AttachCondition)
	return gate, attach, err
}

func itemOp(op item.FuncOp) (modifier.Op, error) {
	switch op {
	case item.FuncAdd:
		return modifier.OpAdd, nil
	case item.FuncAddMul:
		return modifier.OpAddMul, nil
	case item.FuncSub:
		return modifier.OpSub, nil
	case item.FuncSubDiv:
		return modifier.OpSubDiv, nil
	case item.FuncMul:
		return modifier.OpMul, nil
	case item.FuncBaseMul:
		return modifier.OpBaseMul, nil
	case item.FuncDiv:
		return modifier.OpDiv, nil
	case item.FuncSet:
		return modifier.OpSet, nil
	case item.FuncBaseAdd:
		return modifier.OpBaseAdd, nil
	case item.FuncEnchant:
		return modifier.OpEnchant, nil
	default:
		return 0, fmt.Errorf("unknown item stat modifier op %s", op)
	}
}
