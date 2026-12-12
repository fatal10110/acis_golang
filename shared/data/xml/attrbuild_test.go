package xml

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
)

// attrSet is an element's attribute values for the builders below.
type attrSet map[string]string

func (s attrSet) with(key, value string) attrSet {
	out := make(attrSet, len(s)+1)
	for k, v := range s {
		out[k] = v
	}
	out[key] = value
	return out
}

func (s attrSet) without(key string) attrSet {
	out := make(attrSet, len(s))
	for k, v := range s {
		if k != key {
			out[k] = v
		}
	}
	return out
}

func (s attrSet) values() *xmlread.Values { return xmlread.NewValues(s, "") }

// attrBuilders covers every element builder of this package that reads an
// attribute bag: one valid attribute set each, plus the attributes that must
// be present and the integer ones that must parse.
var attrBuilders = []struct {
	name     string
	valid    attrSet
	required []string
	ints     []string
	build    func(*xmlread.Values) error
}{
	{
		name: "armor set",
		valid: attrSet{
			"name": "set", "chest": "1", "legs": "2", "head": "3", "gloves": "4", "feet": "5",
			"skillId": "6", "shield": "7", "shieldSkillId": "8", "enchant6Skill": "9",
		},
		required: []string{"name", "chest", "legs", "head", "gloves", "feet", "skillId", "shield", "shieldSkillId", "enchant6Skill"},
		ints:     []string{"chest", "legs", "head", "gloves", "feet", "skillId", "shield", "shieldSkillId", "enchant6Skill"},
		build:    func(a *xmlread.Values) error { _, err := buildArmorSet(a); return err },
	},
	{
		name:     "spawn private",
		valid:    attrSet{"id": "20001", "weight": "1"},
		required: []string{"id", "weight"},
		ints:     []string{"id", "weight"},
		build:    func(a *xmlread.Values) error { _, err := buildSpawnPrivate(a); return err },
	},
	{
		name:     "teleport",
		valid:    attrSet{"desc": "Gludio", "x": "1", "y": "2", "z": "3", "priceId": "57", "priceCount": "100"},
		required: []string{"desc", "x", "y", "z", "priceId", "priceCount"},
		ints:     []string{"x", "y", "z", "priceId", "priceCount", "castleId"},
		build:    func(a *xmlread.Values) error { _, err := buildTeleport(a); return err },
	},
	{
		name: "recipe",
		valid: attrSet{
			"id": "1", "material": "1864-1", "product": "1-1", "itemId": "1", "level": "1",
			"mpConsume": "1", "successRate": "100", "isDwarven": "true", "alias": "a",
		},
		required: []string{"id", "material", "product", "itemId", "level", "mpConsume", "successRate", "isDwarven", "alias"},
		ints:     []string{"id", "itemId", "level", "mpConsume", "successRate"},
		build:    func(a *xmlread.Values) error { _, err := buildRecipe(a); return err },
	},
	{
		name:     "buylist product",
		valid:    attrSet{"id": "57"},
		required: []string{"id"},
		ints:     []string{"id", "price", "restockDelay", "count"},
		build:    func(a *xmlread.Values) error { _, err := buildBuyListProduct(a, 1); return err },
	},
	{
		name:     "multisell ingredient",
		valid:    attrSet{"id": "57", "count": "1"},
		required: []string{"id", "count"},
		ints:     []string{"id", "count"},
		build:    func(a *xmlread.Values) error { _, err := buildMultiSellIngredient(a, nil); return err },
	},
}

// TestAttrBuildersRejectMalformedValues pins the accepted input set the
// element builders inherited from the StatSet constructors they replace
// (StatSet.getInteger and friends in the reference, Integer.parseInt based):
// a valid element builds, a missing required attribute fails, and an empty,
// space-padded or non-numeric integer fails instead of reading as 0.
func TestAttrBuildersRejectMalformedValues(t *testing.T) {
	t.Parallel()
	for _, b := range attrBuilders {
		if err := b.build(b.valid.values()); err != nil {
			t.Errorf("%s: valid %v: %v", b.name, b.valid, err)
		}
		for _, key := range b.required {
			if err := b.build(b.valid.without(key).values()); err == nil {
				t.Errorf("%s: missing %s built, want an error", b.name, key)
			}
		}
		for _, key := range b.ints {
			for _, bad := range []string{"", " 1", "1 ", "x"} {
				if err := b.build(b.valid.with(key, bad).values()); err == nil {
					t.Errorf("%s: %s=%q built, want an error", b.name, key, bad)
				}
			}
		}
	}
}

// TestAttrBuildersRejectInt32Overflow: the int32 ids still fail past int32,
// as StatSet.GetInt32 did, instead of wrapping.
func TestAttrBuildersRejectInt32Overflow(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		builder, key string
	}{
		{"armor set", "chest"},
		{"spawn private", "id"},
		{"recipe", "itemId"},
		{"buylist product", "id"},
		{"multisell ingredient", "id"},
	} {
		for _, b := range attrBuilders {
			if b.name != tc.builder {
				continue
			}
			if err := b.build(b.valid.with(tc.key, "2147483648").values()); err == nil {
				t.Errorf("%s: %s=2147483648 built, want an error", tc.builder, tc.key)
			}
		}
	}
}
