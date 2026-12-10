// Package modifier computes one stat from a base value: data modifiers run
// in a fixed phase order around the stat's static finalize step (see
// shared/skill/funcs).
//
// The types are generic over the owner of a modifier. The chain never looks
// inside an owner (see Owner), so whoever holds the modifiers keeps its own
// bookkeeping about what attached them.
package modifier

import (
	"slices"
	"sync"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// Op identifies one data-driven stat modifier's arithmetic, parsed from an
// XML FuncTemplate (skill) or StatModifier (item) op attribute.
type Op int

const (
	OpInvalid Op = iota // zero value: not a real op, so a Mod{} that forgot
	// to set Op is a silent no-op rather than a silent, base-discarding Set
	OpSet     // override the base (template) value entirely
	OpBaseMul // add a flat ratio of the base value
	OpBaseAdd // add a flat amount to the base value
	OpEnchant // add an enchant-level-driven amount
	OpMul     // multiply the running value
	OpDiv     // divide the running value
	OpAdd     // add a flat amount to the running value
	OpSub     // subtract a flat amount from the running value
	OpAddMul  // reduce the running value by a percentage
	OpSubDiv  // AddMul's inverse: divide by the percentage complement
)

// Calculation-order phases a Calculator runs in, lowest first. The values
// themselves (not just their relative sequence) are part of the contract:
// orderFinalize is the phase reserved exclusively for the static,
// attribute-driven builtin pipeline (skill/funcs) — no data Mod ever
// occupies it.
const (
	orderSet      = 0
	orderBaseMul  = 1
	orderBaseAdd  = 2
	orderEnchant  = 3
	orderFinalize = 10
	orderMulDiv   = 20
	orderAddSub   = 30
	orderAddMul   = 40
)

// order returns op's calculation-order phase.
func (op Op) order() int {
	switch op {
	case OpSet:
		return orderSet
	case OpBaseMul:
		return orderBaseMul
	case OpBaseAdd:
		return orderBaseAdd
	case OpEnchant:
		return orderEnchant
	case OpMul, OpDiv:
		return orderMulDiv
	case OpAdd, OpSub:
		return orderAddSub
	default: // OpAddMul, OpSubDiv
		return orderAddMul
	}
}

// Condition gates whether a Mod's calculation applies: effector is the stat
// owner, effected the calculation's target (nil when it runs against no
// target) and skill the skill it runs for (nil when it runs for no skill).
type Condition interface {
	Test(effector stat.Actor, effected conditions.Actor, skill conditions.Skill) bool
}

// Owner is whatever attached a Mod. The chain asks it two things: whether it
// is another owner, so a Calculator can remove every Mod one owner attached,
// and, for an OpEnchant Mod, which item the amount comes from.
type Owner[O any] interface {
	// Is reports whether the receiver and other are the same owner.
	Is(other O) bool
	// EnchantedItem reads the item an OpEnchant Mod of this owner takes its
	// amount from. It is read on every calculation; an owner that is no item
	// returns the zero value, which adds nothing.
	EnchantedItem() EnchantedItem
}

// EnchantedItem is what an OpEnchant Mod's amount depends on.
type EnchantedItem struct {
	Level    int // the item's current enchant level
	Crystal  item.CrystalType
	Weapon   item.WeaponType // meaningful only when IsWeapon
	IsWeapon bool
}

// Mod is one data-driven stat modifier: a single (stat, op, value,
// condition, owner) tuple with no behavior of its own beyond the pure
// arithmetic Op names.
type Mod[O Owner[O]] struct {
	Stat  stat.Stat
	Op    Op
	Value float64
	Cond  Condition // nil always applies
	Owner O

	// Attach is the <cond> attached to the func's enclosing <for>/<effect>
	// group (nil when none), tested with AttachSkill, the skill owning the
	// func, once, when the func is attached (see Attaches). A calculation
	// reads neither.
	Attach      conditions.Condition
	AttachSkill conditions.Skill
}

// Attaches reports whether m's attached <cond> holds, tested with effector
// and effected (nil for none) and the skill owning m. A func whose attached
// condition fails is not attached at all, so the outcome stays fixed until
// the func is attached again.
func (m Mod[O]) Attaches(effector, effected conditions.Actor) bool {
	return m.Attach == nil || (effector != nil && m.Attach.Test(effector, effected, m.AttachSkill))
}

// apply runs m against the calculation chain's running value, gated by its
// Cond.
func apply[O Owner[O]](m Mod[O], actor stat.Actor, target conditions.Actor, skill conditions.Skill, base, value float64) float64 {
	if m.Cond != nil && !m.Cond.Test(actor, target, skill) {
		return value
	}
	switch m.Op {
	case OpSet:
		return m.Value
	case OpBaseMul:
		// The conversion rounds the product before the add; without it arm64
		// fuses the two into one differently rounded instruction. The same
		// holds for every float64(x*y) feeding a + or - in the stat math.
		return value + float64(base*m.Value)
	case OpBaseAdd:
		return value + m.Value
	case OpEnchant:
		return applyEnchant(m, value)
	case OpMul:
		return value * m.Value
	case OpDiv:
		return value / m.Value
	case OpAdd:
		return value + m.Value
	case OpSub:
		return value - m.Value
	case OpAddMul:
		return value * (1 - m.Value/100)
	case OpSubDiv:
		return value / (1 - m.Value/100)
	default:
		return value
	}
}

// applyEnchant adds an amount driven by m.Owner's item's live enchant
// level: a flat per-level bonus to P.Def/M.Def, a crystal-grade-scaled
// bonus to M.Atk, or a crystal-grade-and-weapon-type-scaled bonus to P.Atk
// for weapons. m.Value is unused — the amount is entirely item-driven.
// m.Owner must be an item; building an Enchant Mod with any other owner is a
// construction bug, not a runtime state this function needs to defend
// against beyond a zero enchant level reading as "no bonus".
func applyEnchant[O Owner[O]](m Mod[O], value float64) float64 {
	src := m.Owner.EnchantedItem()

	enchant := src.Level
	if enchant <= 0 {
		return value
	}

	overenchant := 0
	if enchant > 3 {
		overenchant = enchant - 3
		enchant = 3
	}

	if m.Stat == stat.MagicDefence || m.Stat == stat.PowerDefence {
		return value + float64(enchant) + float64(3*overenchant)
	}

	if m.Stat == stat.MagicAttack {
		switch src.Crystal {
		case item.CrystalS:
			value += float64(4*enchant + 8*overenchant)
		case item.CrystalA, item.CrystalB, item.CrystalC:
			value += float64(3*enchant + 6*overenchant)
		case item.CrystalD:
			value += float64(2*enchant + 4*overenchant)
		}
		return value
	}

	if !src.IsWeapon {
		return value
	}
	wType := src.Weapon

	isBigOrDual := wType == item.WeaponBigBlunt || wType == item.WeaponBigSword || wType == item.WeaponDualFist || wType == item.WeaponDual

	switch src.Crystal {
	case item.CrystalS:
		switch {
		case wType == item.WeaponBow:
			value += float64(10*enchant + 20*overenchant)
		case isBigOrDual:
			value += float64(6*enchant + 12*overenchant)
		default:
			value += float64(5*enchant + 10*overenchant)
		}
	case item.CrystalA:
		switch {
		case wType == item.WeaponBow:
			value += float64(8*enchant + 16*overenchant)
		case isBigOrDual:
			value += float64(5*enchant + 10*overenchant)
		default:
			value += float64(4*enchant + 8*overenchant)
		}
	case item.CrystalB, item.CrystalC:
		switch {
		case wType == item.WeaponBow:
			value += float64(6*enchant + 12*overenchant)
		case isBigOrDual:
			value += float64(4*enchant + 8*overenchant)
		default:
			value += float64(3*enchant + 6*overenchant)
		}
	case item.CrystalD:
		switch {
		case wType == item.WeaponBow:
			value += float64(4*enchant + 8*overenchant)
		default:
			value += float64(2*enchant + 4*overenchant)
		}
	}

	return value
}

// Calculator dynamically computes the effect of one Stat: a slice of data
// Mods kept sorted by Op's order (lowest first, same-order Mods in stable
// insertion order — float addition is not associative, so that insertion
// sequence is observable and load-bearing), plus a static builtin
// finalize step (see skill/funcs) that always runs at order 10, between
// Mods below and above that order. A builtin is attached once at
// construction and is never removed: unlike a Mod it carries no owner.
//
// mu guards mods; mutators publish fresh slices so Calc can use a stable
// snapshot while another goroutine attaches or detaches Mods. A Calculator
// must not be copied after first use.
type Calculator[O Owner[O]] struct {
	mu      sync.RWMutex
	mods    []Mod[O]
	builtin funcs.Func
}

// NewCalculator returns a Calculator whose static finalize step is
// builtin (nil for a Stat with no builtin).
func NewCalculator[O Owner[O]](builtin funcs.Func) Calculator[O] {
	return Calculator[O]{builtin: builtin}
}

// Size returns the number of data Mods currently attached (excluding the
// static builtin, which isn't a Mod).
func (c *Calculator[O]) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.mods)
}

// AddMod inserts m into the chain, keeping it sorted by Op's order: m
// lands after every existing Mod whose order is <= m's, preserving the
// relative order of Mods already at that order.
func (c *Calculator[O]) AddMod(m Mod[O]) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mods = insertMod(c.mods, m)
}

// insertMod returns a fresh slice of mods with m placed after every Mod
// whose order is <= m's. mods itself is left untouched, so a chain shared
// between Calculators (see StatMods) never sees another's insert.
func insertMod[O Owner[O]](mods []Mod[O], m Mod[O]) []Mod[O] {
	order := m.Op.order()
	i := 0
	for i < len(mods) && order >= mods[i].Op.order() {
		i++
	}

	next := make([]Mod[O], len(mods)+1)
	copy(next, mods[:i])
	next[i] = m
	copy(next[i+1:], mods[i:])
	return next
}

// Owns reports whether any attached Mod's Owner is owner.
func (c *Calculator[O]) Owns(owner O) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, m := range c.mods {
		if m.Owner.Is(owner) {
			return true
		}
	}
	return false
}

// RemoveOwner removes every Mod whose Owner is owner and returns how many it
// removed.
func (c *Calculator[O]) RemoveOwner(owner O) int {
	c.mu.Lock()
	defer c.mu.Unlock()

	first := slices.IndexFunc(c.mods, func(m Mod[O]) bool { return m.Owner.Is(owner) })
	if first < 0 {
		return 0
	}
	// The chain is replaced, never edited in place: a Calc running beside
	// this keeps reading the chain it started with.
	kept := make([]Mod[O], first, len(c.mods)-1)
	copy(kept, c.mods[:first])
	for _, m := range c.mods[first+1:] {
		if !m.Owner.Is(owner) {
			kept = append(kept, m)
		}
	}
	removed := len(c.mods) - len(kept)
	c.mods = kept
	return removed
}

// Calc runs the chain for actor, starting the running value from base, for
// a calculation against target (nil for none) run for skill (nil when it
// runs for no skill):
// every Mod ordered below the builtin finalize step, then the builtin (if
// any), then every Mod ordered above it. A Set overrides the base value
// seen by everything that runs after it, including the builtin, mirroring
// how a template override (e.g. a weapon's flat P.Atk) replaces rather
// than augments the starting point for what follows.
func (c *Calculator[O]) Calc(actor stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	c.mu.RLock()
	mods := c.mods
	builtin := c.builtin
	c.mu.RUnlock()
	return calcChain(mods, builtin, actor, base, target, skill)
}

// CalcBuiltin is Calc for a chain with no Mod attached: builtin (nil for
// none) alone, run without a Calculator.
func CalcBuiltin[O Owner[O]](builtin funcs.Func, actor stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	return calcChain[O](nil, builtin, actor, base, target, skill)
}

// calcChain runs mods, sorted by Op's order, around builtin as Calc
// describes.
func calcChain[O Owner[O]](mods []Mod[O], builtin funcs.Func, actor stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	value := base
	i := 0
	for ; i < len(mods) && mods[i].Op.order() < orderFinalize; i++ {
		value = apply(mods[i], actor, target, skill, base, value)
		if mods[i].Op == OpSet {
			base = value
		}
	}
	if builtin != nil {
		value = builtin(actor, base, value)
	}
	for ; i < len(mods); i++ {
		value = apply(mods[i], actor, target, skill, base, value)
	}
	return value
}
