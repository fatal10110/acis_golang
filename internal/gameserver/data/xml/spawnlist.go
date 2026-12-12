package xml

import (
	"errors"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/rs/zerolog"
)

// LoadSpawnlist is sharedxml.LoadSpawnlist reporting to log: a territory that
// cannot be built is logged and skipped, and a maker's reference to a
// territory that does not exist is logged. Unknown names are not looked for.
func LoadSpawnlist(dir string, log zerolog.Logger, spawnMultiplier float64) (*spawn.Table, error) {
	return sharedxml.LoadSpawnlist(dir, spawnMultiplier, sharedxml.WithoutUnknownNames(), sharedxml.OnProblem(func(p sharedxml.Problem) {
		var unknown *sharedxml.UnknownTerritoryError
		switch {
		case p.Kind == sharedxml.RejectedRow:
			log.Warn().Err(p.Err).Str("file", p.File).Msg("data/xml: skipping unbuildable territory")
		case errors.As(p.Err, &unknown):
			log.Warn().Str("maker", unknown.Maker).Str("territory", unknown.Territory).Msg("data/xml: territory does not exist")
		}
	}))
}
