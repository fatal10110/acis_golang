package player

import sharedplayer "github.com/fatal10110/acis_golang/shared/model/actor/player"

// The class template and level table types live in shared/model/actor/player;
// these are them under the server's import path.
type (
	// Template is sharedplayer.Template.
	Template = sharedplayer.Template
	// TemplateTable is sharedplayer.TemplateTable.
	TemplateTable = sharedplayer.TemplateTable
	// StarterItem is sharedplayer.StarterItem.
	StarterItem = sharedplayer.StarterItem
	// SkillGrant is sharedplayer.SkillGrant.
	SkillGrant = sharedplayer.SkillGrant
	// SkillLevels is sharedplayer.SkillLevels.
	SkillLevels = sharedplayer.SkillLevels
	// LearnStatus is sharedplayer.LearnStatus.
	LearnStatus = sharedplayer.LearnStatus
	// Level is sharedplayer.Level.
	Level = sharedplayer.Level
	// LevelTable is sharedplayer.LevelTable.
	LevelTable = sharedplayer.LevelTable
)

// The outcomes of a skill-learning check.
const (
	LearnAllowed     = sharedplayer.LearnAllowed
	LearnUnavailable = sharedplayer.LearnUnavailable
	LearnNeedsSP     = sharedplayer.LearnNeedsSP
)

// NewTemplateTable is sharedplayer.NewTemplateTable.
func NewTemplateTable(templates map[int]*Template) (*TemplateTable, error) {
	return sharedplayer.NewTemplateTable(templates)
}

// NewLevelTable is sharedplayer.NewLevelTable.
func NewLevelTable(levels map[int]Level) (*LevelTable, error) {
	return sharedplayer.NewLevelTable(levels)
}
