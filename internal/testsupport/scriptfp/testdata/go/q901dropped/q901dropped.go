// Package q901dropped is a check fixture: q901 with 20006 dropped from the drop
// table. The id is still registered and spawned, so only its count tells. It is
// parsed, never built.
package q901dropped

import "github.com/fatal10110/acis_golang/internal/gameserver/script"

const keeper = 30001

func guards() []int32 { return []int32{20003, 20004} }

func chances() map[int32]int32 {
	return map[int32]int32{20005: 500000, 0: 400000}
}

func New() script.Script {
	return script.Script{QuestID: 901, Bind: script.Bindings{
		script.EventQuestStart: {keeper},
		script.EventTalked:     {keeper},
		script.EventAttacked:   {20002},
		script.EventMyDying:    append(guards(), 20005, 20006),
	}}
}

func Walker() script.Script {
	return script.Script{Behavior: true, NPCs: []int32{20005}}
}

func kill(s *script.Script, npcID int32) {
	if npcID == 20005 {
		spawn(s, 20006)
	}
}
