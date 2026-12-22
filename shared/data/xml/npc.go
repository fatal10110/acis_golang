package xml

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/shared/commons/textfmt"
	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/npc"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// maxClassID is the highest valid profession id: there are 119 class ids
// (0-118), including 30 reserved "dummy" slots at 58-87 that resolve but
// name no real profession.
const maxClassID = 118

// npcFile is the root <list> element of one NPC template XML file.
type npcFile struct {
	Npcs []npcElement `xml:"npc"`
}

// npcElement is one <npc> element. Its own attributes (id, idTemplate,
// name, title, alias) fold in directly; everything else is a distinctly
// shaped child block handled by its own type. Repeated <ai>, <drops>,
// <privates> or <skills> blocks merge rather than the last one replacing
// the others (issue #4781; no shipped NPC repeats a block).
type npcElement struct {
	Attrs    []xml.Attr        `xml:",any,attr"`
	Sets     []spawnSetElement `xml:"set"`
	AI       []spawnSetElement `xml:"ai>set"`
	Drops    []categoryElement `xml:"drops>category"`
	Privates []xmlread.Element `xml:"privates>private"`
	PetData  *petDataElement   `xml:"petdata"`
	Skills   []xmlread.Element `xml:"skills>skill"`
	TeachTo  *xmlread.Element  `xml:"teachTo"`
}

// categoryElement is one <category> element under <drops>: its own
// type/chance attributes plus a flat list of <drop> children.
type categoryElement struct {
	Attrs []xml.Attr        `xml:",any,attr"`
	Drops []xmlread.Element `xml:"drop"`
}

// petDataElement is the <petdata> element: its own food/feed-limit
// attributes plus one <stat> child per pet level.
type petDataElement struct {
	Attrs []xml.Attr        `xml:",any,attr"`
	Stats []xmlread.Element `xml:"stat"`
}

// npcShape is what LoadNPCTemplates reads. An attribute of <npc> and a <set>
// child of the same name fill one value, so <npc> may carry any name the
// template reads.
var npcShape = shape{children: map[string]shape{
	"npc": {
		attrs: []string{
			"id", "idTemplate", "name", "title", "alias", "usingServerSideName", "usingServerSideTitle",
			"type", "level", "hitTimeFactor", "rHand", "lHand", "exp", "sp",
			"baseAttackRange", "baseDamageRange", "baseRandomDamage",
			"str", "con", "dex", "int", "wit", "men", "hp", "mp", "hpRegen", "mpRegen",
			"pAtk", "mAtk", "pDef", "mDef", "atkSpd", "crit", "walkSpd", "runSpd", "radius", "height",
			"ssCount", "spsCount", "undying", "canBeAttacked", "corpseTime", "noSleepMode", "aggroRange",
			"canMove", "seedable", "canSeeThrough", "clan", "clanRange", "ignoredIds",
		},
		children: map[string]shape{
			"set": setShape,
			"ai":  {children: map[string]shape{"set": setShape}},
			"drops": {children: map[string]shape{
				"category": {attrs: []string{"type", "chance"}, children: map[string]shape{
					"drop": {attrs: []string{"itemid", "min", "max", "chance"}},
				}},
			}},
			"privates": {children: map[string]shape{
				"private": {attrs: []string{"id", "weight", "respawn"}},
			}},
			"petdata": {attrs: []string{"food1", "food2", "autoFeedLimit", "hungryLimit", "unsummonLimit"}, children: map[string]shape{
				"stat": {attrs: []string{
					"level", "exp", "maxMeal", "expType", "mealInBattle", "mealInNormal",
					"pAtk", "pDef", "mAtk", "mDef", "hp", "mp", "hpRegen", "mpRegen", "ssCount", "spsCount",
					"mealInBattleOnRide", "mealInNormalOnRide", "atkSpdOnRide", "pAtkOnRide", "mAtkOnRide", "speedOnRide",
				}},
			}},
			"skills": {children: map[string]shape{
				"skill": {attrs: []string{"id", "level", "type"}},
			}},
			"teachTo": {attrs: []string{"classes"}},
		},
	},
}}

// LoadNPCTemplates parses every ".xml" NPC template file directly under dir
// and returns a lookup table of the resulting templates keyed by npc id.
// items is consulted to validate each drop entry's item id, exactly as much
// of it as has been loaded by the time this runs, and skills the same way for
// each <skill> id/level pair.
//
// A drop of an item items doesn't have is left out of its category and
// reported as a RejectedRow with an UndefinedDropItemError; a skill skills
// doesn't have is left out of its template and reported as a RejectedRow
// with an UndefinedNPCSkillError. Neither fails the load, matching how a
// shipped file can reference a template that hasn't shipped in this data set.
//
// A directory that can't be listed, a file whose XML is not well-formed, or
// an <npc> element missing or mangling a required attribute fails the whole
// load: the caller gets an error rather than a partially populated table.
func LoadNPCTemplates(dir string, items *item.Table, skills *skill.Table, opts ...Option) (*npc.Table, error) {
	if skills == nil {
		return nil, fmt.Errorf("xml: npc templates: missing skill table")
	}

	o := newOptions(opts)
	docs, err := xmlread.ReadDir[npcFile](dir, "npc template", func(path string, dst any) error {
		return o.read(path, dst, npcShape)
	})
	if err != nil {
		return nil, err
	}
	var templates []*npc.Template
	for _, doc := range docs {
		reject := func(element string, err error) {
			o.problem(Problem{Kind: RejectedRow, File: doc.Path, Element: element, Err: err})
		}
		for _, el := range doc.Data.Npcs {
			tpl, err := buildNPCTemplate(el, items, skills, reject)
			if err != nil {
				return nil, fmt.Errorf("xml: %s: %w", doc.Path, err)
			}
			templates = append(templates, tpl)
		}
	}

	return npc.NewTable(templates), nil
}

// buildNPCTemplate builds one parsed <npc> element: its own attributes and
// <set> children merged flat (a <set> overrides an attribute of the same
// name), plus the AI parameters, drops, privates, race, teachTo and pet data
// built from its other child blocks, and its <skills> block resolved into a
// typed npc.TemplateSkills. The blocks are built in that order, so the first
// error returned and the rows rejected before it follow the element's
// section order.
func buildNPCTemplate(el npcElement, items *item.Table, skillsTable *skill.Table, reject func(element string, err error)) (*npc.Template, error) {
	vals, npcID, err := mergeNPCAttrs(el)
	if err != nil {
		return nil, err
	}
	aiParams, aiParamKeys := buildNPCAIParams(el.AI)
	categories, err := buildNPCDrops(npcID, el.Drops, items, reject)
	if err != nil {
		return nil, err
	}
	privates, err := buildNPCPrivates(npcID, el.Privates)
	if err != nil {
		return nil, err
	}
	pet, err := buildNPCPetData(npcID, el.PetData)
	if err != nil {
		return nil, err
	}
	skills, race, err := buildNPCSkills(npcID, el.Skills, skillsTable, reject)
	if err != nil {
		return nil, err
	}
	teachTo, err := buildNPCTeachTo(npcID, el.TeachTo)
	if err != nil {
		return nil, err
	}

	a := xmlread.NewValues(vals, "npc template")
	id := a.Int("id")
	if err := a.Err(); err != nil {
		return nil, err
	}
	a.Prefix = fmt.Sprintf("npc template %d", id)
	t := npc.Template{
		ID:         id,
		TemplateID: a.IntDefault("idTemplate", id),
		Name:       xmlread.Intern(a.Str("name")),

		Title: xmlread.Intern(a.StrDefault("title", "")),
		Alias: xmlread.Intern(a.StrDefault("alias", "")),

		UsingServerSideName:  a.BoolDefault("usingServerSideName", false),
		UsingServerSideTitle: a.BoolDefault("usingServerSideTitle", false),

		Type:          xmlread.Intern(a.Str("type")),
		Level:         a.IntDefault("level", 1),
		HitTimeFactor: a.Float64Default("hitTimeFactor", 0),
		RightHand:     a.IntDefault("rHand", 0),
		LeftHand:      a.IntDefault("lHand", 0),
		RewardExp:     a.Float64Default("exp", 0),
		RewardSp:      a.Float64Default("sp", 0),

		BaseAttackRange:  a.IntDefault("baseAttackRange", 0),
		BaseDamageRange:  a.IntArray("baseDamageRange"),
		BaseRandomDamage: a.IntDefault("baseRandomDamage", 0),

		Race: race,

		STR: a.IntDefault("str", 40),
		CON: a.IntDefault("con", 21),
		DEX: a.IntDefault("dex", 30),
		INT: a.IntDefault("int", 20),
		WIT: a.IntDefault("wit", 43),
		MEN: a.IntDefault("men", 20),

		HPMax:   a.Float64Default("hp", 0),
		MPMax:   a.Float64Default("mp", 0),
		HPRegen: a.Float64Default("hpRegen", 1.5),
		MPRegen: a.Float64Default("mpRegen", 0.9),
		PAtk:    a.Float64("pAtk"),
		MAtk:    a.Float64("mAtk"),
		PDef:    a.Float64("pDef"),
		MDef:    a.Float64("mDef"),

		AtkSpd:    a.Float64Default("atkSpd", 300),
		CritRate:  a.Float64Default("crit", 4),
		WalkSpeed: a.Float64Default("walkSpd", 0),
		RunSpeed:  a.Float64Default("runSpd", 1),

		CollisionRadius: a.Float64("radius"),
		CollisionHeight: a.Float64("height"),

		SSCount:  a.IntDefault("ssCount", 0),
		SPSCount: a.IntDefault("spsCount", 0),

		Undying:       a.BoolDefault("undying", false),
		CanBeAttacked: a.BoolDefault("canBeAttacked", true),
		CorpseTime:    a.IntDefault("corpseTime", 7),
		NoSleepMode:   a.BoolDefault("noSleepMode", false),
		AggroRange:    a.IntDefault("aggroRange", 0),
		CanMove:       a.BoolDefault("canMove", true),
		Seedable:      a.BoolDefault("seedable", false),
		CanSeeThrough: a.BoolDefault("canSeeThrough", false),

		AIParams:    aiParams,
		AIParamKeys: aiParamKeys,
		Drops:       categories,
		Privates:    privates,
		TeachTo:     teachTo,
		Pet:         pet,
	}
	if a.Has("clan") {
		t.Clans = internAll(a.StrArray("clan"))
		t.ClanRange = a.Int("clanRange")
		if a.Has("ignoredIds") {
			t.IgnoredIDs = a.IntArray("ignoredIds")
		}
	}
	if err := a.Err(); err != nil {
		return nil, err
	}
	return npc.NewTemplate(t, skills), nil
}

// mergeNPCAttrs folds an <npc> element's attributes and then its <set>
// children into one name-keyed map, id and idTemplate decoded as integer
// literals first. npcID is the decimal id when it parses, else 0; it only
// labels the diagnostics of the child blocks.
func mergeNPCAttrs(el npcElement) (vals map[string]string, npcID int, err error) {
	vals = xmlread.Fold(el.Attrs)
	if err := xmlread.CanonicalizeLiteral(vals, "id", "idTemplate"); err != nil {
		return nil, 0, fmt.Errorf("npc %s: %w", xmlread.NewValues(vals, "").StrDefault("id", "?"), err)
	}
	for _, s := range el.Sets {
		vals[s.Name] = s.Val
	}
	if n, err := strconv.Atoi(vals["id"]); err == nil {
		npcID = n
	}
	return vals, npcID, nil
}

// buildNPCAIParams reads the <ai> parameters: a repeated name keeps its last
// value and its first position in keys. No <ai> block is a nil map.
func buildNPCAIParams(sets []spawnSetElement) (params npc.AIParams, keys []string) {
	if len(sets) == 0 {
		return nil, nil
	}
	params = make(npc.AIParams, len(sets))
	for _, s := range sets {
		name := xmlread.Intern(s.Name)
		if _, seen := params[name]; !seen {
			keys = append(keys, name)
		}
		params[name] = xmlread.Intern(s.Val)
	}
	return params, keys
}

// buildNPCDrops builds the <drops> categories in order. A drop of an item
// the item table lacks is rejected and left out of its category.
func buildNPCDrops(npcID int, cats []categoryElement, items *item.Table, reject func(element string, err error)) ([]item.DropCategory, error) {
	if len(cats) == 0 {
		return nil, nil
	}
	categories := make([]item.DropCategory, 0, len(cats))
	for _, catEl := range cats {
		drops := make([]item.Drop, 0, len(catEl.Drops))
		for _, dropEl := range catEl.Drops {
			drop, err := buildDrop(dropEl.Attrs)
			if err != nil {
				return nil, fmt.Errorf("npc %d: %w", npcID, err)
			}
			if _, ok := items.Get(drop.ItemID); !ok {
				reject("list/npc/drops/category/drop", &UndefinedDropItemError{NPC: npcID, Item: drop.ItemID})
				continue
			}
			drops = append(drops, drop)
		}
		category, err := buildDropCategory(catEl.Attrs, drops)
		if err != nil {
			return nil, fmt.Errorf("npc %d: %w", npcID, err)
		}
		categories = append(categories, category)
	}
	return categories, nil
}

// buildNPCPrivates builds the <privates> escort entries in order.
func buildNPCPrivates(npcID int, els []xmlread.Element) ([]npc.PrivateEntry, error) {
	if len(els) == 0 {
		return nil, nil
	}
	privates := make([]npc.PrivateEntry, 0, len(els))
	for _, p := range els {
		entry, err := buildNPCPrivate(xmlread.NewValues(xmlread.Fold(p.Attrs), ""))
		if err != nil {
			return nil, fmt.Errorf("npc %d: %w", npcID, err)
		}
		privates = append(privates, entry)
	}
	return privates, nil
}

// buildNPCPetData builds the <petdata> block: its per-level <stat> rows
// first, then its own attributes. No block is nil pet data.
func buildNPCPetData(npcID int, el *petDataElement) (*npc.PetData, error) {
	if el == nil {
		return nil, nil
	}
	levels := make(map[int]npc.PetLevelStats, len(el.Stats))
	for _, s := range el.Stats {
		a := xmlread.NewValues(xmlread.Fold(s.Attrs), fmt.Sprintf("npc %d: pet level", npcID))
		level := a.Int("level")
		if err := a.Err(); err != nil {
			return nil, err
		}
		stats, err := buildPetLevelStats(a)
		if err != nil {
			return nil, fmt.Errorf("npc %d: %w", npcID, err)
		}
		levels[level] = stats
	}
	return buildPetData(xmlread.NewValues(xmlread.Fold(el.Attrs), fmt.Sprintf("npc %d: petdata", npcID)), levels)
}

// buildNPCSkills resolves the <skills> block. Race-marker skill ids
// (secondary, or the dedicated primary race skill while no race is set)
// resolve race from the XML id/level and grant nothing. Other entries are
// looked up in the skill table: unknown id/level pairs are rejected and
// skipped before their types are read. Each token of the ';'-separated type
// list files the skill under that type, or among the passives for PASSIVE.
func buildNPCSkills(npcID int, els []xmlread.Element, skillsTable *skill.Table, reject func(element string, err error)) (npc.TemplateSkills, npc.Race, error) {
	var (
		skills  npc.TemplateSkills
		race    npc.Race
		hasRace bool
	)
	if len(els) == 0 {
		return skills, race, nil
	}
	skills.ByType = make(map[npc.SkillType]skill.Ref, len(els))
	skills.Passives = make([]skill.Ref, 0)
	for _, s := range els {
		a := xmlread.NewValues(xmlread.Fold(s.Attrs), fmt.Sprintf("npc %d: skill", npcID))
		skillID32 := a.Int32Literal("id")
		level := int(a.Int32Literal("level"))
		if err := a.Err(); err != nil {
			return npc.TemplateSkills{}, race, err
		}
		skillID := int(skillID32)

		if r := npc.RaceBySecondarySkillID(skillID); r != npc.RaceDummy {
			race, hasRace = r, true
			continue
		}
		if skillID == npc.RaceSkillID && !hasRace {
			r, ok := npc.RaceByOrdinal(level)
			if !ok {
				return npc.TemplateSkills{}, race, fmt.Errorf("npc %d: race skill level %d out of range", npcID, level)
			}
			race, hasRace = r, true
			continue
		}

		typeList := a.Str("type")
		if err := a.Err(); err != nil {
			return npc.TemplateSkills{}, race, err
		}

		id := skill.ID(skillID32)
		if _, ok := skillsTable.Get(id, level); !ok {
			reject("list/npc/skills/skill", &UndefinedNPCSkillError{NPC: npcID, Skill: skillID, Level: level})
			continue
		}

		ref := skill.Ref{ID: id, Level: level}
		for _, token := range splitSkillTypeList(typeList) {
			typ, ok := npc.ParseSkillType(token)
			if !ok {
				return npc.TemplateSkills{}, race, fmt.Errorf("npc %d: skill %d: unknown type %q", npcID, skillID, token)
			}
			if typ == npc.SkillTypePassive {
				skills.Passives = append(skills.Passives, ref)
				continue
			}
			skills.ByType[typ] = ref
		}
	}
	return skills, race, nil
}

// buildNPCTeachTo reads the <teachTo> class id list, each id a valid
// profession. No block is a nil list.
func buildNPCTeachTo(npcID int, el *xmlread.Element) ([]int, error) {
	if el == nil {
		return nil, nil
	}
	a := xmlread.NewValues(xmlread.Fold(el.Attrs), fmt.Sprintf("npc %d: teachTo", npcID))
	teachTo := a.IntArray("classes")
	if err := a.Err(); err != nil {
		return nil, err
	}
	for _, classID := range teachTo {
		if classID < 0 || classID > maxClassID {
			return nil, fmt.Errorf("npc %d: teachTo: class id %d out of range", npcID, classID)
		}
	}
	return teachTo, nil
}

// buildNPCPrivate builds one template <private> escort entry. id, weight
// and respawn are all required.
func buildNPCPrivate(a *xmlread.Values) (npc.PrivateEntry, error) {
	a.Prefix = "npc: private entry"
	id := a.Int("id")
	if err := a.Err(); err != nil {
		return npc.PrivateEntry{}, err
	}
	a.Prefix = fmt.Sprintf("npc: private entry %d", id)
	weight := a.Int("weight")
	respawnStr := a.Str("respawn")
	if err := a.Err(); err != nil {
		return npc.PrivateEntry{}, err
	}
	respawn, err := textfmt.ParseGameDuration(respawnStr)
	if err != nil {
		return npc.PrivateEntry{}, fmt.Errorf("npc: private entry %d: respawn: %w", id, err)
	}
	return npc.PrivateEntry{NpcID: id, Weight: weight, RespawnDelay: respawn}, nil
}

// buildPetData builds a <petdata> element from its attributes and its
// already-built per-level stat rows. food1 and food2 are integer literals;
// every attribute is required.
func buildPetData(a *xmlread.Values, levels map[int]npc.PetLevelStats) (*npc.PetData, error) {
	p := &npc.PetData{
		Food1:         int(a.Int32Literal("food1")),
		Food2:         int(a.Int32Literal("food2")),
		AutoFeedLimit: a.Float64("autoFeedLimit"),
		HungryLimit:   a.Float64("hungryLimit"),
		UnsummonLimit: a.Float64("unsummonLimit"),
		Levels:        levels,
	}
	if err := a.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

// buildPetLevelStats builds one <petdata> <stat> row. The mounted fields
// default to 0 when the row defines no "*OnRide"/"speedOnRide" attributes at
// all, matching a pet that cannot be ridden at this level.
func buildPetLevelStats(a *xmlread.Values) (npc.PetLevelStats, error) {
	a.Prefix = "npc: pet level stats"
	s := npc.PetLevelStats{
		MaxExp:       a.Int64("exp"),
		MaxMeal:      a.Int("maxMeal"),
		ExpType:      a.Int("expType"),
		MealInBattle: a.Int("mealInBattle"),
		MealInNormal: a.Int("mealInNormal"),
		PAtk:         a.Float64("pAtk"),
		PDef:         a.Float64("pDef"),
		MAtk:         a.Float64("mAtk"),
		MDef:         a.Float64("mDef"),
		MaxHP:        a.Float64("hp"),
		MaxMP:        a.Float64("mp"),
		HPRegen:      a.Float64("hpRegen"),
		MPRegen:      a.Float64("mpRegen"),
		SSCount:      a.Int("ssCount"),
		SPSCount:     a.Int("spsCount"),

		MountMealInBattle: a.IntDefault("mealInBattleOnRide", 0),
		MountMealInNormal: a.IntDefault("mealInNormalOnRide", 0),
		MountAtkSpd:       a.Float64Default("atkSpdOnRide", 0),
		MountPAtk:         a.Float64Default("pAtkOnRide", 0),
		MountMAtk:         a.Float64Default("mAtkOnRide", 0),
	}
	if a.Has("speedOnRide") {
		if speeds := a.IntArray("speedOnRide"); len(speeds) >= 5 {
			s.MountBaseSpeed, s.MountWaterSpeed, s.MountFlySpeed = speeds[0], speeds[2], speeds[4]
		} else {
			a.Fail(fmt.Errorf("attribute %q: want at least 5 values, got %d", "speedOnRide", len(speeds)))
		}
	}
	if err := a.Err(); err != nil {
		return npc.PetLevelStats{}, err
	}
	return s, nil
}

// splitSkillTypeList splits a <skill> type list on ';'. A list with no
// separator is its own single token, even when empty; otherwise trailing
// empty tokens are dropped, so "BUFF;" is one token and ";;" is none.
func splitSkillTypeList(list string) []string {
	tokens := strings.Split(list, ";")
	if len(tokens) == 1 {
		return tokens
	}
	for len(tokens) > 0 && tokens[len(tokens)-1] == "" {
		tokens = tokens[:len(tokens)-1]
	}
	return tokens
}

// buildDrop reads one <drop> element's attributes into a Drop. itemid, min,
// max and chance are all required.
func buildDrop(attrs []xml.Attr) (item.Drop, error) {
	a := xmlread.NewValues(xmlread.Fold(attrs), "drop")
	d := item.Drop{
		ItemID: a.Int32Literal("itemid"),
		Min:    a.Int32Literal("min"),
		Max:    a.Int32Literal("max"),
		Chance: a.Float64("chance"),
	}
	if err := a.Err(); err != nil {
		return item.Drop{}, err
	}
	return d, nil
}

// buildDropCategory reads one <category> element's attributes into a
// DropCategory over drops: type is required; chance defaults to 100 when
// absent.
func buildDropCategory(attrs []xml.Attr, drops []item.Drop) (item.DropCategory, error) {
	a := xmlread.NewValues(xmlread.Fold(attrs), "drop category")
	c := item.DropCategory{
		Kind:   xmlread.Enum(a, "type", item.ParseDropKind),
		Chance: a.Float64Default("chance", 100),
		Drops:  drops,
	}
	if err := a.Err(); err != nil {
		return item.DropCategory{}, err
	}
	return c, nil
}

// internAll interns every element of ss in place and returns ss.
func internAll(ss []string) []string {
	for i, s := range ss {
		ss[i] = xmlread.Intern(s)
	}
	return ss
}
