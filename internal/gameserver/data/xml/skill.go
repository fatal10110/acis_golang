package xml

import (
	"errors"

	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/rs/zerolog"
)

// LoadSkillDefinitions is sharedxml.LoadSkillDefinitions reporting to log:
// skills and levels left out of the table and table values read as empty
// are logged, and a skill condition that does not compile is logged and
// kept.
func LoadSkillDefinitions(dir string, log zerolog.Logger) (*skill.Table, error) {
	table, err := sharedxml.LoadSkillDefinitions(dir, sharedxml.OnProblem(func(p sharedxml.Problem) {
		var notLoaded *sharedxml.SkillsNotLoadedError
		var level *sharedxml.SkillLevelNotLoadedError
		var unresolved *sharedxml.UnresolvedSkillValueError
		switch {
		case errors.As(p.Err, &level):
			log.Error().Err(level.Err).Str("file", p.File).Int("skill", level.Skill).Int("level", level.Level).Int("levels_not_loaded", level.NotLoaded).
				Msg("data/xml: malformed skill level; it and every later level of its route are not loaded")
		case errors.As(p.Err, &notLoaded):
			log.Error().Err(notLoaded.Err).Str("file", p.File).Int("skills_not_loaded", notLoaded.NotLoaded).
				Msg("data/xml: malformed skill definition stops its file; it and every later skill in the file are not loaded")
		case errors.As(p.Err, &unresolved):
			log.Error().Err(unresolved.Err).Str("file", p.File).Int("skill", unresolved.Skill).Msg("data/xml: skill table value unresolved, using empty string")
		}
	}))
	if err != nil {
		return nil, err
	}
	compileSkillConditions(table.All(), log)
	return table, nil
}
