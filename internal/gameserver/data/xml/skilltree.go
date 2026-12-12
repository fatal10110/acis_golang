package xml

import (
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// LoadSkillTrees is sharedxml.LoadSkillTrees.
func LoadSkillTrees(dir string) (*skill.Trees, error) {
	return sharedxml.LoadSkillTrees(dir)
}
