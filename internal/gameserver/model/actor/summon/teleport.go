package summon

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TeleportJump moves the summon in an ordinary teleport to where j lands,
// on its queue; the network layer runs the jump. Those whose surroundings do
// not hold the landing stop knowing the summon inside the call
// (world.State.DepartTo).
func (a *Actor) TeleportJump(j location.Jump) {
	a.emit(event.SummonTeleportRequested{Jump: j})
}
