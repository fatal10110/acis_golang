// Package npc holds the static data of NPCs: one Template per npc id and the
// Table that looks them up.
package npc

import (
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/shared/commons"
	"github.com/fatal10110/acis_golang/shared/commons/hashorder"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// Template holds the static, load-once data for one NPC id: base stats,
// combat parameters, AI tuning, drop table, and (for pets) feeding and
// mount data. The game defines one Template per npc id across the shipped
// data files.
type Template struct {
	ID         int
	TemplateID int

	Name  string
	Title string
	Alias string

	UsingServerSideName  bool
	UsingServerSideTitle bool

	// Type is the instance type as the template spells it, kept even when it
	// names no InstanceKind: such a template loads, and the server refuses it
	// only when it builds an NPC of it.
	Type          string
	Level         int
	HitTimeFactor float64
	RightHand     int
	LeftHand      int
	RewardExp     float64
	RewardSp      float64

	BaseAttackRange  int
	BaseDamageRange  []int
	BaseRandomDamage int

	Race Race

	STR, CON, DEX, INT, WIT, MEN int

	HPMax, MPMax     float64
	HPRegen, MPRegen float64
	PAtk, MAtk       float64
	PDef, MDef       float64
	AtkSpd           float64
	CritRate         float64
	WalkSpeed        float64
	RunSpeed         float64

	CollisionRadius float64
	CollisionHeight float64

	SSCount, SPSCount int

	Undying       bool
	CanBeAttacked bool
	CorpseTime    int
	NoSleepMode   bool
	AggroRange    int
	CanMove       bool
	Seedable      bool
	CanSeeThrough bool
	// kind is Type as NewTemplate parsed it; read it through Kind.
	kind InstanceKind

	// AIParams carries the template's <ai> tuning values verbatim; nil
	// when the template defines no <ai> block. A spawn's own values shadow
	// them.
	AIParams AIParams
	// AIParamKeys are the names of AIParams in the order the <ai> block
	// first declares each.
	AIParamKeys []string

	Drops    []item.DropCategory
	Privates []PrivateEntry

	// Clans is the set of aggro-clan names this template belongs to, used
	// to pull in nearby clan-mates when one member is attacked. ClanRange
	// is the radius that search runs at; IgnoredIDs excludes specific npc
	// ids from a clan pull even though they share a clan name.
	Clans      []string
	ClanRange  int
	IgnoredIDs []int

	// TeachTo lists the profession ids this template can train, when it
	// acts as a class (skill) teacher.
	TeachTo []int

	// Pet is non-nil when this template also defines a <petdata> block,
	// i.e. the npc can be tamed/summoned as a pet or mount.
	Pet *PetData

	// SkillsByType maps each non-PASSIVE type of the template's <skills>
	// block to the skill it names; behaviors select the skill they cast
	// through it. A type holds one skill: a later entry with the same type
	// replaces an earlier one. Race-marker entries and unknown id/level
	// pairs never reach it.
	SkillsByType map[SkillType]skill.Ref

	// Skills maps skill id to the level this template grants it: every
	// skill in SkillsByType, at the level of its lowest type when one id is
	// granted under several types at different levels. A pet/servitor may
	// only cast a skill via its owner's commanded action-bar shortcut when
	// its own template grants that skill id.
	Skills map[int]int

	// Passives are the type="PASSIVE" <skill> entries that resolved in the
	// skill table. Race-marker ids never enter this list, and commanded-skill
	// lookups do not search it.
	Passives []skill.Ref

	// compiled keeps what a program compiles from the template, for every NPC
	// built from it to share; nil for a template NewTemplate did not build.
	// See Compiled.
	compiled *atomic.Pointer[any]
}

// Compiled returns what SetCompiled last stored on t, nil for nothing. A
// program compiling a template into its own form (its passives into stat
// modifiers) keeps the result here, so that it lives exactly as long as the
// template: a reloaded table's templates start empty.
func (t *Template) Compiled() any {
	if t.compiled == nil {
		return nil
	}
	if v := t.compiled.Load(); v != nil {
		return *v
	}
	return nil
}

// SetCompiled stores v for Compiled, replacing what was there. It does
// nothing for a template NewTemplate did not build. It is safe to call
// concurrently with itself and with Compiled; the last store stays.
func (t *Template) SetCompiled(v any) {
	if t.compiled != nil {
		t.compiled.Store(&v)
	}
}

// Kind returns the instance kind t's type names, or KindUnknown when it
// names none. A template NewTemplate built holds it already parsed; one built
// otherwise, or whose Type has changed since, is parsed here.
func (t *Template) Kind() InstanceKind {
	if t.kind != KindUnknown && t.kind.String() == t.Type {
		return t.kind
	}
	return ParseInstanceKind(t.Type)
}

// PrivateEntry describes one escort minion a template spawns alongside its
// owner: the minion's own template id, its selection weight among
// siblings, and the respawn delay override applied to its spawn.
type PrivateEntry struct {
	NpcID        int
	Weight       int
	RespawnDelay time.Duration
}

// PetData is the feeding and mount data carried by a template whose npc can
// be tamed or summoned as a pet.
type PetData struct {
	Food1, Food2                              int
	AutoFeedLimit, HungryLimit, UnsummonLimit float64
	Levels                                    map[int]PetLevelStats
}

// PetLevelStats is one level's row of a pet's growth table: its stats
// unmounted, and (when the pet can be ridden) its stats and speed while
// mounted.
type PetLevelStats struct {
	MaxExp                     int64
	MaxMeal                    int
	ExpType                    int
	MealInBattle, MealInNormal int
	PAtk, PDef, MAtk, MDef     float64
	MaxHP, MaxMP               float64
	HPRegen, MPRegen           float64
	SSCount, SPSCount          int

	MountMealInBattle, MountMealInNormal int
	MountAtkSpd, MountPAtk, MountMAtk    float64
	MountBaseSpeed                       int
	MountWaterSpeed                      int
	MountFlySpeed                        int
}

// TemplateSkills is the resolved <skills> block of one template: its
// typed skills and its passives. The zero value is a template with no
// <skills> block.
type TemplateSkills struct {
	ByType   map[SkillType]skill.Ref
	Passives []skill.Ref
}

// NewTemplate returns t with its Type parsed into its instance kind and its
// <skills> block applied: SkillsByType and Passives from skills, and Skills
// derived from them. The loader decodes every other field. A Type naming no
// kind is not an error here.
func NewTemplate(t Template, skills TemplateSkills) *Template {
	t.kind = ParseInstanceKind(t.Type)
	t.SkillsByType = skills.ByType
	t.Passives = skills.Passives
	t.compiled = new(atomic.Pointer[any])
	t.Skills = nil
	if skills.ByType != nil {
		t.Skills = make(map[int]int, len(skills.ByType))
		for typ := range skillTypeCount {
			ref, ok := skills.ByType[typ]
			if !ok {
				continue
			}
			if _, seen := t.Skills[int(ref.ID)]; !seen {
				t.Skills[int(ref.ID)] = ref.Level
			}
		}
	}
	return &t
}

// ErrNoTemplate reports an NPC id no template has.
var ErrNoTemplate = errors.New("npc: no template")

// Table is an in-memory lookup of NPC templates keyed by id, built at boot
// and replaced in place by //reload npc. The zero value is not usable;
// construct with NewTable.
type Table struct {
	*commons.Lookup[int, *Template]
}

// NewTable returns a Table backed by templates, keyed by each template's
// ID. A later entry silently overwrites an earlier one with the same ID.
func NewTable(templates []*Template) *Table {
	return &Table{commons.NewLookup(templates, func(tpl *Template) int { return tpl.ID })}
}

// Replace swaps t's templates for from's, at once for every holder of t, as
// an NPC reload does. A live NPC keeps the template it was built from; NPCs
// built afterwards use the new ones.
func (t *Table) Replace(from *Table) {
	t.Swap(from.Lookup)
}

// CollisionBody returns npcID's template collision radius and height, or
// false when no such template is loaded.
func (t *Table) CollisionBody(npcID int32) (radius, height float64, ok bool) {
	tpl, ok := t.Get(int(npcID))
	if !ok {
		return 0, 0, false
	}
	return tpl.CollisionRadius, tpl.CollisionHeight, true
}

// GetByName returns the first template, in listing order, whose name
// matches name case-insensitively, or false if none does.
func (t *Table) GetByName(name string) (*Template, bool) {
	for _, tpl := range t.Listed() {
		if strings.EqualFold(tpl.Name, name) {
			return tpl, true
		}
	}
	return nil, false
}

// Listed returns every template in the order the table lists them: by the
// bucket of their id in a hash table holding every template, then by id.
// The table keeps no load order, which a bucket lists its ids in; no two
// templates sharing a name share a bucket of the shipped data.
func (t *Table) Listed() []*Template {
	all := t.All() // ascending id
	hashorder.SortMap(all, func(tpl *Template) int32 { return int32(tpl.ID) })
	return all
}
