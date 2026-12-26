package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
)

// sendBossRecord answers RequestGetBossRecord with the player's rank,
// total and points per boss.
func (l *GameClientLink) sendBossRecord(live *livePlayer) {
	var rec raidpoint.Record
	if l.raidPoints != nil {
		rec = l.raidPoints.Record(live.ObjectID())
	}
	entries := make([]serverpackets.BossRecordEntry, len(rec.Entries))
	for i, e := range rec.Entries {
		entries[i] = serverpackets.BossRecordEntry{BossID: e.BossID, Points: e.Points}
	}
	live.SendFrame(serverpackets.FrameExGetBossRecord(rec.Rank, rec.Total, entries, rec.Found))
}
