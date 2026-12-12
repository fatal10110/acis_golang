package xml

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/armorset"
)

type armorSetFile struct {
	Sets []xmlread.Element `xml:"armorset"`
}

var armorSetShape = shape{children: map[string]shape{
	"armorset": {attrs: []string{"name", "chest", "legs", "head", "gloves", "feet", "skillId", "shield", "shieldSkillId", "enchant6Skill"}},
}}

// LoadArmorSets parses armorSets.xml and returns armor sets keyed by chest
// item id. A set that does not build fails the load.
func LoadArmorSets(path string, opts ...Option) (*armorset.Table, error) {
	var file armorSetFile
	if err := newOptions(opts).read(path, &file, armorSetShape); err != nil {
		return nil, fmt.Errorf("armor sets: %w", err)
	}
	sets, err := xmlread.BuildAll(path, file.Sets, buildArmorSet)
	if err != nil {
		return nil, err
	}
	return armorset.NewTable(sets), nil
}

// buildArmorSet builds one <armorset>. Every attribute is required; every
// one but name is an int32 item or skill id.
func buildArmorSet(a *xmlread.Values) (armorset.Set, error) {
	a.Prefix = "armorset"
	name := a.Str("name")
	if err := a.Err(); err != nil {
		return armorset.Set{}, err
	}
	a.Prefix = fmt.Sprintf("armorset %q", name)
	s := armorset.Set{
		Name:          name,
		Chest:         a.Int32("chest"),
		Legs:          a.Int32("legs"),
		Head:          a.Int32("head"),
		Gloves:        a.Int32("gloves"),
		Feet:          a.Int32("feet"),
		SkillID:       a.Int32("skillId"),
		Shield:        a.Int32("shield"),
		ShieldSkillID: a.Int32("shieldSkillId"),
		Enchant6Skill: a.Int32("enchant6Skill"),
	}
	if err := a.Err(); err != nil {
		return armorset.Set{}, err
	}
	return s, nil
}
