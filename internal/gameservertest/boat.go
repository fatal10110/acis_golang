package gameservertest

import "github.com/fatal10110/acis_golang/internal/gameserver/model/route"

// WithBoats spawns one boat per itinerary at boot through the production
// fleet, with the production boat sinks. Without it the fleet is empty, as
// with AllowBoat off, until //reload boat launches one. The fleet's ticker
// is never started: a suite drives the boats with Server.Boats.Tick, one
// position update (a tenth of a second) per call.
func WithBoats(itineraries ...route.BoatItinerary) Option {
	return func(o *options) { o.boats = append(o.boats, itineraries...) }
}
