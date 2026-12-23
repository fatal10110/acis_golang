package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// RewardParty implements killreward.Parties: the members a player in a
// party shares a kill with, from a copy of its party or command channel.
func (l *GameClientLink) RewardParty(playerID int32) (killreward.Party, bool) {
	if l == nil || l.parties == nil {
		return killreward.Party{}, false
	}
	group, ok := l.parties.RewardGroup(playerID)
	if !ok {
		return killreward.Party{}, false
	}
	members := make([]*player.Character, len(group.Members))
	for i, m := range group.Members {
		members[i] = m.Character
	}
	return killreward.Party{Members: members, InChannel: group.InChannel, ChannelLevel: group.ChannelLevel}, true
}
