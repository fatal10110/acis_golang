package effect

import (
	"iter"

	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// The modifier chain, its arithmetic and its order live in
// shared/skill/modifier; these are its types over this server's owners.
type (
	// Op identifies one data-driven stat modifier's arithmetic.
	Op = modifier.Op
	// Condition gates whether a Mod's calculation applies.
	Condition = modifier.Condition
	// Mod is one data-driven stat modifier.
	Mod = modifier.Mod[ModOwner]
	// Calculator computes one stat from its Mods and static finalize step.
	Calculator = modifier.Calculator[ModOwner]
	// StatMods is a fixed set of Mods grouped by stat.
	StatMods = modifier.StatMods[ModOwner]
)

// The ops, as modifier names them.
const (
	OpInvalid = modifier.OpInvalid
	OpSet     = modifier.OpSet
	OpBaseMul = modifier.OpBaseMul
	OpBaseAdd = modifier.OpBaseAdd
	OpEnchant = modifier.OpEnchant
	OpMul     = modifier.OpMul
	OpDiv     = modifier.OpDiv
	OpAdd     = modifier.OpAdd
	OpSub     = modifier.OpSub
	OpAddMul  = modifier.OpAddMul
	OpSubDiv  = modifier.OpSubDiv
)

// NewCalculator returns a Calculator whose static finalize step is
// builtin (nil for a Stat with no builtin).
func NewCalculator(builtin funcs.Func) Calculator {
	return modifier.NewCalculator[ModOwner](builtin)
}

// CalcBuiltin is Calculator.Calc for a chain with no Mod attached: builtin
// (nil for none) alone, run without a Calculator.
func CalcBuiltin(builtin funcs.Func, actor stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	return modifier.CalcBuiltin[ModOwner](builtin, actor, base, target, skill)
}

// GroupStatMods groups fns by stat, or returns nil when fns is empty.
func GroupStatMods(fns []Mod) *StatMods {
	return modifier.GroupStatMods(fns)
}

// ModOwner identifies whatever attached a Mod, so a Calculator can later
// remove every Mod a given owner attached. It is a closed, comparable sum
// of the four things a Mod is ever attributed to: a running buff/debuff
// effect, a learned passive skill, an equipped item, or the augmentation an
// equipped item carries. The zero ModOwner never equals a real owner (a nil
// *Effect, a zero modelskill.Ref, a zero ItemOwner and a nil augmented
// instance are all impossible for a genuinely attached Mod), so it
// is safe as a "no owner" placeholder without a separate flag.
type ModOwner struct {
	effect  *Effect
	skill   modelskill.Ref
	item    ItemOwner
	augment *item.Instance
}

// ModOwnerEffect identifies a Mod attached by a running buff/debuff effect.
func ModOwnerEffect(e *Effect) ModOwner { return ModOwner{effect: e} }

// ModOwnerSkill identifies a Mod attached by a learned passive skill.
func ModOwnerSkill(ref modelskill.Ref) ModOwner { return ModOwner{skill: ref} }

// ModOwnerItem identifies a Mod attached by an equipped item instance.
func ModOwnerItem(owner ItemOwner) ModOwner { return ModOwner{item: owner} }

// ModOwnerAugmentation identifies a Mod attached by the augmentation an
// equipped item instance carries: its bonuses are attached and removed
// apart from the item's own functions.
func ModOwnerAugmentation(inst *item.Instance) ModOwner { return ModOwner{augment: inst} }

// Is reports whether o is owner. An item owner is its instance alone (see
// ItemOwner).
func (o ModOwner) Is(owner ModOwner) bool {
	if o.item.Inst != nil || owner.item.Inst != nil {
		return o.item.Inst == owner.item.Inst
	}
	return o == owner
}

// EnchantedItem reads the item of an item owner for an enchant op, its
// enchant level live. Any other owner has no item and reads as level zero.
func (o ModOwner) EnchantedItem() modifier.EnchantedItem {
	weapon, isWeapon := o.item.Weapon()
	return modifier.EnchantedItem{
		Level:    o.item.EnchantLevel(),
		Crystal:  o.item.Crystal(),
		Weapon:   weapon,
		IsWeapon: isWeapon,
	}
}

// OwnedStats yields, in stat order and each once, the stats a holder scans
// to drop o's Mods: an effect's Mods are its own Funcs, so only their stats.
// An owner that does not know its stats (a passive skill, an item, an
// augmentation, an effect with no Funcs) yields every stat.
func (o ModOwner) OwnedStats() iter.Seq[stat.Stat] {
	if o.effect == nil || len(o.effect.Funcs) == 0 {
		return func(yield func(stat.Stat) bool) {
			for s := range stat.Count {
				if !yield(stat.Stat(s)) {
					return
				}
			}
		}
	}
	fns := o.effect.Funcs
	return func(yield func(stat.Stat) bool) {
		// Funcs are few: pick the next larger stat each round rather than
		// sort a copy.
		for prev := -1; ; {
			next := -1
			for _, m := range fns {
				if s := int(m.Stat); s > prev && (next < 0 || s < next) {
					next = s
				}
			}
			if next < 0 || !yield(stat.Stat(next)) {
				return
			}
			prev = next
		}
	}
}

// Stripped reports whether o is an effect a stop-all is ending
// (List.StopAll, List.StopAllExceptThoseThatLastThroughDeath). A holder
// drops such an owner's Mods without announcing the stat change; whoever
// ran the stop-all sends the one closing refresh.
func (o ModOwner) Stripped() bool { return o.effect != nil && o.effect.strippedAll.Load() }

// IsEffect reports whether o is a running buff/debuff effect. Such an
// owner's Mods are attached and removed only inside its effect list's
// add/remove pass, which ends with the list's own icon refresh.
func (o ModOwner) IsEffect() bool { return o.effect != nil }
