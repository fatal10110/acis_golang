package raidpoint

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// Parties finds the party a boss's killer is in.
type Parties interface {
	// PartyMembers returns the members of the player's own party, never its
	// command channel; ok is false for a player in none.
	PartyMembers(playerID int32) (members []*player.Character, ok bool)
}

// Kills credits raid and grand boss kills to the players who earned them:
// their raid points, and the hero diaries of the nobles among them. It is
// safe for concurrent use.
type Kills struct {
	points  *Points
	parties Parties
	heroes  *hero.Manager
}

// NewKills returns the credit of boss kills to points and to heroes'
// diaries, shared by the killer's party in parties.
func NewKills(points *Points, parties Parties, heroes *hero.Manager) *Kills {
	return &Kills{points: points, parties: parties, heroes: heroes}
}

// RecordRaidKill credits killer's kill of the boss, of npc id bossID and
// level bossLevel: every member of the killer's party, wherever it stands,
// or the partyless killer alone, earns its own roll of the boss's raid
// points, and each noble among them gets the kill in its hero diary.
func (k *Kills) RecordRaidKill(killer *player.Character, bossID int32, bossLevel int) {
	credited, ok := k.parties.PartyMembers(killer.ObjectID())
	if !ok {
		credited = []*player.Character{killer}
	}
	ids := make([]int32, len(credited))
	var nobles []int32
	for i, c := range credited {
		ids[i] = c.ObjectID()
		if c.IsNoble() {
			nobles = append(nobles, ids[i])
		}
	}
	k.points.CreditKill(ids, bossID, bossLevel)
	for _, id := range nobles {
		k.heroes.AddDiaryEntry(id, hero.DiaryRaidKilled, int(bossID))
	}
}
