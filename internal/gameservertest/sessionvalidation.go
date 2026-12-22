package gameservertest

import (
	"time"

	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/network"
)

// WithSessionValidationTimeout sets how long the booted server waits for the
// login server's answer to a session check (default
// network.DefaultValidationTimeout). A test that holds those answers
// (Server.HoldLoginAnswers) passes a long one, so a slow run cannot expire a
// check it holds.
func WithSessionValidationTimeout(d time.Duration) Option {
	return func(o *options) { o.sessionValidationTimeout = d }
}

// sessionSeams decorates the shared graph's session validator with
// WithSessionValidationTimeout's wait.
func sessionSeams(o *options) fx.Option {
	return fx.Decorate(func(v *network.SessionValidator) *network.SessionValidator {
		if o.sessionValidationTimeout == 0 {
			return v
		}
		return network.NewSessionValidatorWithTimeout(o.sessionValidationTimeout)
	})
}
