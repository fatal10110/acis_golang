package network

import (
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
)

// wireSummonAI installs actor's runtime and starts its ticks without
// publishing it, and returns its cast controller for the test to drive.
func (l *GameClientLink) wireSummonAI(actor *summon.Actor) *actorcast.AIController {
	rt, castAI, start := l.summonRuntime(actor)
	actor.Attach(rt)
	start()
	return castAI
}
