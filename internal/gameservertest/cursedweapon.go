package gameservertest

import "time"

// cursedTicker is the game client link's part that runs the cursed weapons'
// timers.
type cursedTicker interface {
	TickCursedWeapons(now time.Time)
}

// TickCursedWeapons runs the cursed weapons' timers due by now, the way
// the production ticker does.
func (s *Server) TickCursedWeapons(now time.Time) {
	s.cursedTicker.TickCursedWeapons(now)
}
