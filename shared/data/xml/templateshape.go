package xml

import (
	"maps"
	"slices"
)

// The shapes of item and skill files, which OnProblem checks them against.
// Tags match ignoring case and attribute names exactly, as the decoders read
// them. A condition tree is taken whole: whatever sits under a <cond> or a
// stat func is kept as condition nodes.

// itemFileShape is an item file: its root is a <list>.
var itemFileShape = folded(map[string]shape{
	"list": folded(map[string]shape{"item": itemShape}),
})

// skillFileShape is a skill file: its root is a <list> or one <skill>.
var skillFileShape = folded(map[string]shape{
	"list":  folded(map[string]shape{"skill": skillShape}),
	"skill": skillShape,
})

var itemShape = folded(map[string]shape{
	"table": tableShape,
	"set":   setShape,
	"for":   forShape,
	"cond":  condShape,
}, "id", "type", "name")

var skillShape = folded(map[string]shape{
	"table":        tableShape,
	"set":          setShape,
	"enchant1":     setShape,
	"enchant2":     setShape,
	"cond":         condShape,
	"for":          forShape,
	"enchant1cond": enchantCondShape,
	"enchant1for":  forShape,
	"enchant2cond": enchantCondShape,
	"enchant2for":  forShape,
}, "id", "name", "levels", "enchantLevels1", "enchantLevels2")

var (
	tableShape = shape{attrs: []string{"name"}}
	// setShape is a <set>, or an <enchant1> or <enchant2> of a skill.
	setShape  = shape{attrs: []string{"name", "val"}}
	condShape = shape{attrs: []string{"msg", "msgId", "addName"}, anyChild: true}
	// An enchant condition's msgId and addName are never read.
	enchantCondShape = shape{attrs: []string{"msg"}, anyChild: true}
)

// forShape is a <for> block, or an <enchant1for> or <enchant2for> of a skill.
var forShape = statBlock(map[string]shape{"cond": condShape, "effect": effectShape})

var effectShape = statBlock(map[string]shape{"cond": condShape},
	slices.Concat(effectAttrs, unreadEffectAttrs)...)

// effectAttrs are the attributes readEffectTemplate reads.
var effectAttrs = []string{
	"name", "val", "count", "time", "self", "noicon", "stackType", "stackOrder", "effectPower",
	"effectType", "triggeredId", "triggeredLevel", "chanceType", "activationChance", "abnormal",
}

// unreadEffectAttrs are carried by shipped <effect> elements and read by
// nothing, so their presence is not a mistake in the file.
var unreadEffectAttrs = []string{"special", "abnormalLvl", "abnormalTime", "abnormalType", "activationMinDamage"}

// statBlock is the shape of a block holding stat funcs beside children.
func statBlock(children map[string]shape, attrs ...string) shape {
	all := maps.Clone(children)
	fn := shape{attrs: []string{"stat", "val"}, anyChild: true}
	for _, op := range []string{"add", "addMul", "sub", "subDiv", "mul", "basemul", "div", "set", "enchant", "baseadd"} {
		all[op] = fn
	}
	return folded(all, attrs...)
}

// folded is the shape of an element whose child tags match ignoring case.
func folded(children map[string]shape, attrs ...string) shape {
	return shape{attrs: attrs, children: children, foldTags: true}
}
