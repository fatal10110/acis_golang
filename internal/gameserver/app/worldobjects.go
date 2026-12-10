package app

import (
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/boat"
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// worldObjects provides the doors and static objects standing in the world,
// and the boats.
var worldObjects = fx.Provide(
	NewWorldObjects,
	NewCastleDoors,
	NewBoats,
)

// NewWorldObjects spawns every door and static object template into state,
// applying closed doors to geodata immediately, and wires the door-timer
// task's late-bound hook to them: manager.WorldObjects needs *task.Door to
// schedule timers with, so that task's own effects can only point back at
// WorldObjects after it exists. The doors' defences read the Seal of Strife
// from sevenSigns.
func NewWorldObjects(data *Data, ids ObjectIDs, state *world.State, doorTimers *task.Door, doorHooks *DoorTimerEffects, doorRegen *task.DoorRegen, sevenSigns *sevensigns.State, log zerolog.Logger) (*manager.WorldObjects, error) {
	objs, err := manager.NewWorldObjects(data.Doors, data.Statics, ids, data.Geo, state, doorTimers, doorRegen, network.DoorSinks(state), log)
	if err != nil {
		return nil, err
	}
	objs.SetStrife(sevenSigns)
	doorHooks.SetHook(objs.SetDoorOpen)
	return objs, nil
}

// NewCastleDoors hands the castles the doors standing in the world, which
// their gate upgrades reach.
func NewCastleDoors(doors *manager.WorldObjects) castle.Doors { return doors }

// BoatRoutes are the itineraries the boats sail from boot; none with boats
// turned off.
type BoatRoutes []route.BoatItinerary

// NewBoats spawns one scheduled boat per itinerary of routes. Whoever runs
// the fleet starts it.
func NewBoats(routes BoatRoutes, ids ObjectIDs, state *world.State) (*boat.Fleet, error) {
	return boat.New(routes, ids, state, network.BoatSinks(state))
}
