package xml

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
)

// itemFile is the root element of one item template XML file: a <list> of
// <item> elements. It decodes itself (see templatedecode.go).
type itemFile struct {
	Items []itemElement
}

// itemElement is one <item> element: its own attributes and, in document
// order, the children the reader acts on. It decodes itself (see
// templatedecode.go).
type itemElement struct {
	Attrs    []xml.Attr
	Children []itemChild
}

// itemChild is one <table>, <set>, <for> or <cond> child of an <item>:
// exactly one field is set.
type itemChild struct {
	Table *tableElement
	Set   *templateSet
	For   *forElement
	Cond  *condElement
}

// forElement is one <for> block: a flat list of stat-modifier elements
// (<add>, <sub>, <set stat="..." .../>, ...), each captured generically
// since they share one attribute shape and differ only by tag name, plus
// <cond> and <effect>. It decodes itself (see templatenodes.go).
type forElement struct {
	Ops []funcElement
	// LeadingNode reports character data before the first element.
	LeadingNode bool
}

// funcElement is one element inside a <for> block; XMLName carries which
// operation it applies (see item.ParseFuncOp) or names a <cond>/<effect>.
// It decodes itself (see templatenodes.go).
type funcElement struct {
	XMLName  xml.Name
	Attrs    []xml.Attr
	Children []condNode
	// LeadingNode reports character data before the first child element.
	LeadingNode bool
}

// condElement is one <cond> block: its own message attributes plus the
// nested predicate tree that must hold for the item to be usable.
type condElement struct {
	Attrs    []xml.Attr `xml:",any,attr"`
	Children []condNode `xml:",any"`
}

// condNode is one node of a <cond> block's predicate tree (a combinator
// such as <and>, or a leaf predicate such as <player .../>), captured
// generically and recursively since this loader doesn't interpret
// condition semantics — see item.Condition. It decodes itself (see
// templatedecode.go).
type condNode struct {
	XMLName  xml.Name
	Attrs    []xml.Attr
	Children []condNode
	// Pos is the element's index among its parent's child nodes, as
	// decodeChildNodes counts them.
	Pos int
}

// LoadItemTemplates parses every ".xml" item template file directly under
// dir and returns a lookup table of the resulting templates keyed by item
// id. dir is expected to look like a shipped aCis_datapack
// "data/xml/items" directory: one flat list of files, each holding a flat
// list of <item> elements.
//
// A directory that can't be listed or a file whose XML is not well-formed
// fails the whole load: the caller gets an actionable error rather than a
// partially populated table. An individual <item> element that can't be
// turned into a Template is left out on its own and reported as a
// RejectedRow; the rest of the file and other files continue loading.
//
// The tables an item declares stay declared for the next items of its file
// until one of them loads: a skipped item's tables, up to the node that
// failed it, are visible to the items after it.
//
// The files match their tags without regard to case, so the unknown names
// OnProblem reports elsewhere are not looked for here.
func LoadItemTemplates(dir string, opts ...Option) (*item.Table, error) {
	o := newOptions(opts)
	docs, err := readTemplates[itemFile](dir, "item template")
	if err != nil {
		return nil, err
	}

	var templates []*item.Template
	for _, doc := range docs {
		tables := make(map[string][]string)
		for _, el := range doc.Data.Items {
			tpl, err := buildItemTemplate(el, tables)
			if err != nil {
				o.problem(Problem{Kind: RejectedRow, File: doc.Path, Element: "list/item", Err: err})
				continue
			}
			templates = append(templates, tpl)
			clear(tables)
		}
	}
	return item.NewTable(templates), nil
}

// buildItemTemplate resolves one parsed <item> element into a Template,
// reading its children in document order. Its value set starts from its id
// (as item_id) and name; each <table> adds a row to tables and each <set> a
// value, resolved against the tables declared so far. The first <for> or
// <cond> creates the template from those values, after which a <table> or
// <set> fails the item. An item with neither is created after its last
// child. tables is the file's table set, which the caller clears once an
// item loads.
func buildItemTemplate(el itemElement, tables map[string][]string) (*item.Template, error) {
	head := xmlread.NewValues(xmlread.Fold(el.Attrs), "item template")
	id := head.Int32("id")
	kind := head.Str("type")
	name := head.Str("name")
	if err := head.Err(); err != nil {
		return nil, err
	}

	vals := map[string]string{"item_id": strconv.Itoa(int(id)), "name": name}
	var tpl *item.Template
	create := func() error {
		if tpl != nil {
			return nil
		}
		var err error
		tpl, err = newItemTemplate(kind, vals)
		return err
	}
	for _, c := range el.Children {
		switch {
		case c.Table != nil:
			if tpl != nil {
				return nil, fmt.Errorf("item template %d: <table> after the item was created", id)
			}
			row, err := readValueTable(*c.Table)
			if err != nil {
				return nil, fmt.Errorf("item template %d: %w", id, err)
			}
			tables[c.Table.Name] = row
		case c.Set != nil:
			if tpl != nil {
				return nil, fmt.Errorf("item template %d: <set> after the item was created", id)
			}
			s, err := readTemplateSet(*c.Set)
			if err != nil {
				return nil, fmt.Errorf("item template %d: %w", id, err)
			}
			val, err := resolveTableValue(tables, s.name, s.val, 1)
			if err != nil {
				return nil, fmt.Errorf("item template %d: %w", id, err)
			}
			vals[s.name] = val
		case c.For != nil:
			if err := create(); err != nil {
				return nil, err
			}
			mods, err := buildItemFor(tpl.ID, *c.For, tables)
			if err != nil {
				return nil, err
			}
			tpl.Modifiers = append(tpl.Modifiers, mods...)
		case c.Cond != nil:
			if err := create(); err != nil {
				return nil, err
			}
			uc, null, err := buildUseCondition(tpl.ID, c.Cond.Attrs, c.Cond.Children)
			if err != nil {
				return nil, err
			}
			// A <cond> that holds no condition never bars the item.
			if !null {
				tpl.UseConditions = append(tpl.UseConditions, uc)
			}
		}
	}
	if err := create(); err != nil {
		return nil, err
	}
	return tpl, nil
}

// newItemTemplate creates an item of kind from its value set: every value is
// read and defaulted there, and the kind-specific detail is built from the
// same values.
func newItemTemplate(kind string, vals map[string]string) (*item.Template, error) {
	a := xmlread.NewValues(vals, "item template")
	id := a.Int32("item_id")
	if err := a.Err(); err != nil {
		return nil, err
	}
	a.Prefix = fmt.Sprintf("item template %d", id)

	tpl := &item.Template{
		ID:             id,
		Name:           a.Str("name"),
		Weight:         a.Int32Default("weight", 0),
		Material:       xmlread.EnumDefault(a, "material", item.ParseMaterialType, item.MaterialSteel),
		Duration:       a.Int32Default("duration", -1),
		ReferencePrice: a.Int32Default("price", 0),
		Crystal:        xmlread.EnumDefault(a, "crystal_type", item.ParseCrystalType, item.CrystalNone),
		CrystalCount:   a.Int32Default("crystal_count", 0),
		Stackable:      a.BoolDefault("is_stackable", false),
		Sellable:       a.BoolDefault("is_sellable", true),
		Dropable:       a.BoolDefault("is_dropable", true),
		Destroyable:    a.BoolDefault("is_destroyable", true),
		Tradable:       a.BoolDefault("is_tradable", true),
		Depositable:    a.BoolDefault("is_depositable", true),
		OlyRestricted:  a.BoolDefault("is_oly_restricted", false),
	}
	k, err := item.ParseKind(kind)
	if err != nil {
		a.Fail(err)
	}
	tpl.Kind = k
	tpl.Slot = xmlread.EnumDefault(a, "bodypart", item.ParseSlot, item.SlotNone)
	tpl.DefaultAction = xmlread.EnumDefault(a, "default_action", item.ParseActionType, item.ActionNone)

	if a.Has("item_skill") {
		skills, err := item.ParseSkillRefs(a.StrDefault("item_skill", ""))
		if err != nil {
			a.Fail(err)
		} else {
			tpl.AttachedSkills = skills
		}
	}

	switch tpl.Kind {
	case item.KindWeapon:
		tpl.Weapon = buildWeaponDetail(a)
	case item.KindArmor:
		tpl.Armor = item.NewArmorDetail(xmlread.EnumDefault(a, "armor_type", item.ParseArmorType, item.ArmorNone), tpl.Slot)
	case item.KindEtcItem:
		tpl.EtcItem = item.NewEtcItemDetail(xmlread.EnumDefault(a, "etcitem_type", item.ParseEtcItemType, item.EtcItemNone),
			xmlread.Intern(a.StrDefault("handler", "")),
			a.Int32Default("shared_reuse_group", -1),
			a.Int32Default("reuse_delay", 0),
			tpl.DefaultAction)
	}

	if err := a.Err(); err != nil {
		return nil, err
	}
	return tpl, nil
}

// buildWeaponDetail reads a KindWeapon template's weapon-specific attributes
// from a. Every field defaults to its shipped-data default when absent; a
// present-but-malformed value is recorded on a.
func buildWeaponDetail(a *xmlread.Values) *item.WeaponDetail {
	d := &item.WeaponDetail{
		Type:            xmlread.EnumDefault(a, "weapon_type", item.ParseWeaponType, item.WeaponNone),
		SoulshotCount:   a.Int32Default("soulshots", 0),
		SpiritshotCount: a.Int32Default("spiritshots", 0),
		RandomDamage:    a.Int32Default("random_damage", 0),
		MPConsume:       a.Int32Default("mp_consume", 0),
	}

	d.MPConsumeReduceRate, d.MPConsumeReduceValue = parseIntPairAttr(a, "mp_consume_reduce")

	d.ReuseDelay = a.Int32Default("reuse_delay", 0)
	d.Magical = a.BoolDefault("is_magical", false)

	d.ReducedSoulshotChance, d.ReducedSoulshotCount = parseIntPairAttr(a, "reduced_soulshot")

	if a.Has("enchant4_skill") {
		ref, err := item.ParseSkillRef(a.StrDefault("enchant4_skill", ""))
		if err != nil {
			a.Fail(err)
		} else {
			d.Enchant4Skill = &ref
		}
	}

	d.OnCastSkill = parseSkillTriggerAttr(a, "oncast_skill", "oncast_chance")
	d.OnCritSkill = parseSkillTriggerAttr(a, "oncrit_skill", "oncrit_chance")

	return d
}

// parseSkillTriggerAttr reads the optional (skillKey, chanceKey) pair a
// weapon uses to describe an on-cast/on-crit triggered skill: skillKey is an
// "id-level" SkillRef, chanceKey an optional percentage read only when
// skillKey is present (matching the shipped data's own contract: a chance
// value with no skill to gate is never read at all). Returns nil when
// skillKey is absent.
func parseSkillTriggerAttr(a *xmlread.Values, skillKey, chanceKey string) *item.SkillTrigger {
	if a.Err() != nil || !a.Has(skillKey) {
		return nil
	}
	ref, err := item.ParseSkillRef(a.StrDefault(skillKey, ""))
	if err != nil {
		a.Fail(err)
		return nil
	}

	chance := int32(-1)
	if a.Has(chanceKey) {
		chance = a.Int32(chanceKey)
	}
	if a.Err() != nil {
		return nil
	}
	return &item.SkillTrigger{Skill: ref, Chance: chance}
}

// parseIntPairAttr reads key as an "a,b" pair of int32s, returning (0, 0)
// when key is absent. A present value that isn't exactly two comma-separated
// integers is recorded on a. Deliberately strict (issue #4779): such a value
// fails the item instead of reading as (0, 0) or dropping extra parts.
func parseIntPairAttr(a *xmlread.Values, key string) (int32, int32) {
	if a.Err() != nil || !a.Has(key) {
		return 0, 0
	}
	raw := a.Vals[key]
	parts := strings.Split(raw, ",")
	if len(parts) != 2 {
		a.Fail(fmt.Errorf("attribute %q: want \"a,b\", got %q", key, raw))
		return 0, 0
	}
	rate, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 32)
	if err != nil {
		a.Fail(fmt.Errorf("attribute %q: %w", key, err))
		return 0, 0
	}
	value, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 32)
	if err != nil {
		a.Fail(fmt.Errorf("attribute %q: %w", key, err))
		return 0, 0
	}
	return int32(rate), int32(value)
}

// buildItemFor builds the stat modifiers of one <for> block of item id.
func buildItemFor(id int32, forEl forElement, tables map[string][]string) ([]item.StatModifier, error) {
	var modifiers []item.StatModifier
	var attachCond *item.UseCondition
	for i, opEl := range forEl.Ops {
		tag := opEl.XMLName.Local
		if strings.EqualFold(tag, "cond") {
			// Only a <cond> that is the block's first node gates it, and
			// only when its predicate holds a condition; any other one is
			// never read.
			if leadsWithCond(tag, i, forEl.LeadingNode) {
				uc, null, err := buildUseCondition(id, opEl.Attrs, opEl.Children)
				if err != nil {
					return nil, err
				}
				if !null {
					attachCond = &uc
				}
			}
			continue
		}

		if strings.EqualFold(tag, "effect") {
			// An item has no effect templates: the effect is read with
			// the skill grammar, then discarded.
			if err := validateItemEffect(id, opEl, tables); err != nil {
				return nil, err
			}
			continue
		}

		op, err := item.ParseFuncOp(tag)
		if err != nil {
			// Unrecognized <for> children are silently ignored.
			continue
		}
		mod, err := buildItemFunc(id, op, opEl.Attrs, opEl.Children, tables)
		if err != nil {
			return nil, err
		}
		mod.AttachCondition = attachCond
		modifiers = append(modifiers, mod)
	}
	return modifiers, nil
}

// buildItemFunc builds one stat func of an item, directly under <for> or
// inside an <effect>. Its val reads the item's own tables; its stat is read
// as written, and its condition may name no table.
func buildItemFunc(id int32, op item.FuncOp, attrs []xml.Attr, children []condNode, tables map[string][]string) (item.StatModifier, error) {
	vals := xmlread.Fold(attrs)
	if raw, ok := vals["val"]; ok {
		resolved, err := resolveTableValue(tables, "val", raw, 1)
		if err != nil {
			return item.StatModifier{}, fmt.Errorf("item template %d: %w", id, err)
		}
		vals["val"] = resolved
	}
	mod, err := buildStatModifier(op, vals)
	if err != nil {
		return item.StatModifier{}, fmt.Errorf("item template %d: %w", id, err)
	}
	if len(children) > 0 {
		cond, err := buildCondition(children[0], condRolePredicate)
		if err != nil {
			return item.StatModifier{}, fmt.Errorf("item template %d: %s: %w", id, op, err)
		}
		mod.Condition = &cond
	}
	return mod, nil
}

// validateItemEffect reads a <for> block's <effect> child with the skill
// effect grammar and discards it: an item has no effect templates, but a
// malformed effect still rejects the item. The effect's val and abnormal and
// its funcs' vals read the item's own tables; every other value the effect
// reader would resolve against a template's tables, its own or its <cond>
// and func conditions', fails instead, because neither an item nor the
// effect is such a template. stackType and a func's stat are read as
// written.
func validateItemEffect(id int32, opEl funcElement, tables map[string][]string) error {
	vals := xmlread.Fold(opEl.Attrs)
	for _, name := range itemEffectTableAttrs {
		if err := noTableRef(name, vals[name]); err != nil {
			return fmt.Errorf("item template %d: effect: %w", id, err)
		}
	}
	for _, name := range []string{"val", "abnormal"} {
		raw, ok := vals[name]
		if !ok {
			continue
		}
		resolved, err := resolveTableValue(tables, name, raw, 1)
		if err != nil {
			return fmt.Errorf("item template %d: effect: %w", id, err)
		}
		vals[name] = resolved
	}
	if _, err := readEffectTemplate(vals); err != nil {
		return fmt.Errorf("item template %d: %w", id, err)
	}
	for i, ch := range opEl.Children {
		tag := ch.XMLName.Local
		switch {
		case strings.EqualFold(tag, "cond"):
			// Only a <cond> that is the effect's first node is read.
			if !leadsWithCond(tag, i, opEl.LeadingNode) {
				continue
			}
			if _, _, err := buildUseCondition(id, ch.Attrs, ch.Children); err != nil {
				return err
			}
		case strings.EqualFold(tag, "effect"):
			return fmt.Errorf("item template %d: effect: %w", id, errNestedEffect)
		default:
			op, err := item.ParseFuncOp(tag)
			if err != nil {
				// Unrecognized effect children are silently ignored.
				continue
			}
			if _, err := buildItemFunc(id, op, ch.Attrs, ch.Children, tables); err != nil {
				return err
			}
		}
	}
	return nil
}

// itemEffectTableAttrs are the <effect> attributes whose value the effect
// reader resolves against the template's tables.
var itemEffectTableAttrs = []string{
	"name", "count", "time", "self", "noicon", "stackOrder", "effectPower",
	"effectType", "triggeredId", "triggeredLevel", "chanceType", "activationChance",
}

// buildStatModifier reads one stat-modifier element's "stat" and "val"
// values (both required) from vals. The stat must name a known stat.
func buildStatModifier(op item.FuncOp, vals map[string]string) (item.StatModifier, error) {
	a := xmlread.NewValues(vals, "stat modifier")
	mod := item.StatModifier{
		Op:    op,
		Stat:  readFuncStat(a),
		Value: a.Float64("val"),
	}
	if err := a.Err(); err != nil {
		return item.StatModifier{}, err
	}
	return mod, nil
}

// buildUseCondition reads a <cond> element. An item has no tables, so
// neither its msgId nor any condition value it reads may name one. A <cond>
// with no predicate, or whose predicate holds no condition
// (conditions.IsNull), reports null and reads none of msg, msgId and
// addName.
func buildUseCondition(id int32, attrs []xml.Attr, children []condNode) (uc item.UseCondition, null bool, err error) {
	if len(children) == 0 {
		return item.UseCondition{}, true, nil
	}
	root, err := buildCondition(children[0], condRolePredicate)
	if err != nil {
		return item.UseCondition{}, false, fmt.Errorf("item template %d: cond: %w", id, err)
	}
	if conditions.IsNull(conditions.ItemCondition(root)) {
		return item.UseCondition{}, true, nil
	}
	a := xmlread.NewValues(xmlread.Fold(attrs), fmt.Sprintf("item template %d: use condition", id))

	switch {
	case a.Has("msg"):
		uc.Message = a.StrDefault("msg", "")
	case a.Has("msgId"):
		if err := noTableRef("msgId", a.Str("msgId")); err != nil {
			return item.UseCondition{}, false, fmt.Errorf("item template %d: cond: %w", id, err)
		}
		uc.MessageID = a.Int32LiteralDefault("msgId", 0)
		if a.Has("addName") && uc.MessageID > 0 {
			uc.AddName = true
		}
	}
	if err := a.Err(); err != nil {
		return item.UseCondition{}, false, err
	}
	uc.Root = root
	return uc, false, nil
}

// buildCondition converts one decoded condition node in role into an
// item.Condition, recursively converting its children. Values are kept as
// written; one the condition reader would take as a table reference fails.
func buildCondition(n condNode, role condRole) (item.Condition, error) {
	attrs, err := conditionAttrs(n, role, nil)
	if err != nil {
		return item.Condition{}, fmt.Errorf("<%s>: %w", n.XMLName.Local, err)
	}
	var children []item.Condition
	for _, c := range conditionChildren(n, role) {
		child, err := buildCondition(c.node, c.role)
		if err != nil {
			return item.Condition{}, err
		}
		children = append(children, child)
	}
	return item.Condition{
		Kind:     strings.ToLower(n.XMLName.Local),
		Attrs:    attrs,
		Children: children,
	}, nil
}
