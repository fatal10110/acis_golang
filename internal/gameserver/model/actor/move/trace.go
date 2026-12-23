package move

import "github.com/rs/zerolog"

// TraceError records, at debug level, a movement error that goes no further:
// the actor that asked to move, the step that asked and the cause. It is the
// one place such errors are logged: think loops run for every actor on the
// server, so a movement error there is never a warning. A nil log or err
// records nothing, and nothing is allocated while debug is off.
func TraceError(log *zerolog.Logger, actorID int32, step string, err error) {
	if log == nil || err == nil {
		return
	}
	log.Debug().Err(err).Int32("object_id", actorID).Str("step", step).Msg("move: movement error")
}
