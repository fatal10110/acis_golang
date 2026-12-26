package network

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/party"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
)

// Parties holds the parties and command channels live players form. Only the
// client link changes them; the kill rewards read them. The registry guards
// its own state, so any goroutine may ask.
type Parties struct {
	registry *partyRegistry
}

// NewParties returns no party yet, timing invitations on now; nil means
// time.Now.
func NewParties(now func() time.Time) *Parties {
	return &Parties{registry: party.NewRegistry[*livePlayer](now)}
}

var (
	_ killreward.Parties      = (*Parties)(nil)
	_ killreward.LootChannels = (*Parties)(nil)
	_ raidpoint.Parties       = (*Parties)(nil)
)

// RewardParty implements killreward.Parties: the members a player in a
// party shares a kill with, from a copy of its party or command channel.
func (p *Parties) RewardParty(playerID int32) (killreward.Party, bool) {
	group, ok := p.registry.RewardGroup(playerID)
	if !ok {
		return killreward.Party{}, false
	}
	members := make([]*player.Character, len(group.Members))
	for i, m := range group.Members {
		members[i] = m.Character
	}
	return killreward.Party{Members: members, InChannel: group.InChannel, ChannelLevel: group.ChannelLevel}, true
}

// PartyMembers implements raidpoint.Parties: the members of a player's own
// party, in join order, from a copy of it.
func (p *Parties) PartyMembers(playerID int32) ([]*player.Character, bool) {
	view, ok := p.registry.View(playerID)
	if !ok {
		return nil, false
	}
	members := make([]*player.Character, len(view.Members))
	for i, m := range view.Members {
		members[i] = m.Character
	}
	return members, true
}
