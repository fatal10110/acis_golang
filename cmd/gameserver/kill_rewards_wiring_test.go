package main

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
)

// TestNpcKillRewardsReadTheSharedParties pins that the spawned NPCs' kill
// rewards share exp and award loot rights through the graph's one party
// registry, which the client link is given too, and not through the link
// (#4663). Boot runs its own NPC host, so no scenario reaches this wiring.
func TestNpcKillRewardsReadTheSharedParties(t *testing.T) {
	parties := network.NewParties(nil)
	host := app.NewNpcHost(nil, parties, nil, nil, nil, nil, nil, nil, killreward.Config{})
	if host.Rewards.Parties != killreward.Parties(parties) {
		t.Errorf("Rewards.Parties = %T, want the graph's parties", host.Rewards.Parties)
	}
	if host.Rewards.Channels != killreward.LootChannels(parties) {
		t.Errorf("Rewards.Channels = %T, want the graph's parties", host.Rewards.Channels)
	}
}
