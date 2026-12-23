package summon

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"

// AI returns the brain Attach installed, nil before Attach or when none was
// given. It is set once before the summon is published, so any goroutine may
// read it.
func (a *Actor) AI() AI { return a.brain }

// MoveControl returns the movement controller Attach installed, nil without
// geodata.
func (a *Actor) MoveControl() *move.Controller { return a.moveControl }
