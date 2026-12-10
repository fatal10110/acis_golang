package gameservertest

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
)

// derbyOptions are the race track WithDerbyTrack wires.
type derbyOptions struct {
	runners []derby.Template
	rnd     derby.Rand
}

// WithDerbyTrack wires a monster race track running runners, drawn with
// rnd, its records and stakes in the test database's mdt_history and
// mdt_bets (default: no track). Its countdown is not started; a test drives
// it through Server.Derby.Tick. It announces to the players inside the
// derby track zones of WithZones.
func WithDerbyTrack(runners []derby.Template, rnd derby.Rand) Option {
	return func(o *options) { o.derby = &derbyOptions{runners: runners, rnd: rnd} }
}
