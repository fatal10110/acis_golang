package network

import (
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// recallLivePlayer takes live where a recall skill sends it
// (restartpoint.Resolver.Recall). A residence with no spawn to land at moves
// no one. It runs on live's queue.
func (l *GameClientLink) recallLivePlayer(live *livePlayer, dest modelskill.RecallType) {
	at, ok := l.restartPoints().Recall(live.Character, dest)
	if !ok {
		l.log.Warn().Int32("object_id", live.ObjectID()).Uint8("recall_type", uint8(dest)).
			Msg("recall: no destination resolved")
		return
	}
	l.teleportLivePlayer(live, at, restartTeleportOffset)
}
