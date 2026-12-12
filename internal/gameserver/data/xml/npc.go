package xml

import (
	"errors"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// LoadNPCTemplates is sharedxml.LoadNPCTemplates reporting to log: a drop of
// an undefined item and a skill with an undefined id/level are logged and
// skipped. log's zero value disables logging.
func LoadNPCTemplates(dir string, items *item.Table, skills *skill.Table, log zerolog.Logger) (*npc.Table, error) {
	return sharedxml.LoadNPCTemplates(dir, items, skills, sharedxml.WithoutUnknownNames(), sharedxml.OnProblem(func(p sharedxml.Problem) {
		var drop *sharedxml.UndefinedDropItemError
		var missing *sharedxml.UndefinedNPCSkillError
		switch {
		case errors.As(p.Err, &drop):
			log.Warn().Int("npc_id", drop.NPC).Int32("item_id", drop.Item).Msg("data/xml: skipping drop with undefined item")
		case errors.As(p.Err, &missing):
			log.Warn().Int("npc_id", missing.NPC).Int("skill_id", missing.Skill).Int("level", missing.Level).Msg("data/xml: skipping skill with undefined id/level")
		}
	}))
}
