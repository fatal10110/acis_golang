package xml

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

var healSpsShape = shape{children: map[string]shape{
	"healSps": {attrs: []string{"correction", "neededMatk", "skillId", "skillLevel", "magicLevel"}},
}}

// healSpsElement is one <healSps> element. correction and neededMatk are
// required; skillId/skillLevel and magicLevel are each optional (skillLevel
// is required when skillId is present), but at least one selector must be
// set.
type healSpsElement struct {
	Correction *xmlread.Float   `xml:"correction,attr"`
	NeededMAtk *xmlread.Coord   `xml:"neededMatk,attr"`
	SkillID    *xmlread.Coord32 `xml:"skillId,attr"`
	SkillLevel *xmlread.Coord   `xml:"skillLevel,attr"`
	MagicLevel *xmlread.Coord   `xml:"magicLevel,attr"`
}

func (e healSpsElement) build() (skill.HealSps, error) {
	if e.Correction == nil {
		return skill.HealSps{}, fmt.Errorf("heal sps: correction is required")
	}
	if e.NeededMAtk == nil {
		return skill.HealSps{}, fmt.Errorf("heal sps: neededMatk is required")
	}
	var skillID *int32
	if e.SkillID != nil {
		v := int32(*e.SkillID)
		skillID = &v
	}
	var skillLevel *int
	if e.SkillLevel != nil {
		v := int(*e.SkillLevel)
		skillLevel = &v
	}
	var magicLevel *int
	if e.MagicLevel != nil {
		v := int(*e.MagicLevel)
		magicLevel = &v
	}
	return skill.NewHealSps(float64(*e.Correction), int(*e.NeededMAtk), skillID, skillLevel, magicLevel)
}

type healSpsFile struct {
	Entries []healSpsElement `xml:"healSps"`
}

// LoadHealSps parses healSps.xml. An entry with a missing or mangled
// attribute fails the whole load.
func LoadHealSps(path string, opts ...Option) (*skill.HealSpsTable, error) {
	var doc healSpsFile
	if err := newOptions(opts).read(path, &doc, healSpsShape); err != nil {
		return nil, fmt.Errorf("heal sps: %w", err)
	}

	entries := make([]skill.HealSps, 0, len(doc.Entries))
	for _, el := range doc.Entries {
		entry, err := el.build()
		if err != nil {
			return nil, fmt.Errorf("xml: %s: %w", path, err)
		}
		entries = append(entries, entry)
	}
	return skill.NewHealSpsTable(entries)
}
