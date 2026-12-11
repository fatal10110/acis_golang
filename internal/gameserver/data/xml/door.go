package xml

import (
	"errors"

	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
	"github.com/fatal10110/acis_golang/shared/model/door"
	"github.com/rs/zerolog"
)

// LoadDoors is sharedxml.LoadDoors reporting to log: a door left out of the
// table is logged and skipped.
func LoadDoors(path string, log zerolog.Logger) (*door.Table, error) {
	return sharedxml.LoadDoors(path, sharedxml.OnProblem(func(p sharedxml.Problem) {
		var outOfWorld *sharedxml.OutOfWorldDoorError
		if errors.As(p.Err, &outOfWorld) {
			log.Error().Int("door_id", outOfWorld.ID).Str("file", p.File).Msg("data/xml: skipping out-of-world door")
		}
	}))
}
