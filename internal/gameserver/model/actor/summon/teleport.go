package summon

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TeleportJump moves the summon in an ordinary teleport to where j lands,
// on its queue; the network layer runs the jump. Inside the call, those
// whose surroundings hold the landing know the summon and everyone else
// stops knowing it (world.State.DepartTo).
func (a *Actor) TeleportJump(j location.Jump) {
	a.emit(event.SummonTeleportRequested{Jump: j})
}
