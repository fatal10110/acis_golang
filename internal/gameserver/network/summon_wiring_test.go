package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
)

// wireSummonAI installs actor's runtime and starts its ticks without
// publishing it, and returns the sink the actor's events reach.
func (l *GameClientLink) wireSummonAI(actor *summon.Actor) event.Sink {
	rt, start := l.summonRuntime(actor)
	actor.Attach(rt)
	start()
	return rt.Sink
}

// landSkill reports messages to sink as a skill landing with them does.
func landSkill(sink event.Sink, messages ...handlerskill.Message) {
	for _, message := range messages {
		sink.Emit(event.SkillMessage{Message: message})
	}
	sink.Emit(event.SkillLanded{})
}
