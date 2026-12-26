package main

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	"github.com/fatal10110/acis_golang/internal/gameserver/killreward"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/raidpoint"
)

// TestNpcKillRewardsReadTheSharedServices pins that the spawned NPCs' kill
// rewards share exp and award loot rights through the graph's one party
// registry, which the client link is given too, and credit boss kills and
// drop cursed weapons through the graph's services, none of them through the
// link (#4663). Boot runs its own NPC host, so no scenario reaches this
// wiring.
func TestNpcKillRewardsReadTheSharedServices(t *testing.T) {
	parties := network.NewParties(nil)
	raidKills := &raidpoint.Kills{}
	cursedDrops := &cursedweapon.MonsterDrops{}
	host := app.NewNpcHost(&network.GameClientLink{}, parties, raidKills, cursedDrops, nil, nil, nil, nil, nil, nil, killreward.Config{})
	if host.Rewards.Parties != killreward.Parties(parties) {
		t.Errorf("Rewards.Parties = %T, want the graph's parties", host.Rewards.Parties)
	}
	if host.Rewards.Channels != killreward.LootChannels(parties) {
		t.Errorf("Rewards.Channels = %T, want the graph's parties", host.Rewards.Channels)
	}
	if host.Rewards.RaidKills != killreward.RaidKillRecorder(raidKills) {
		t.Errorf("Rewards.RaidKills = %T, want the graph's raid kills", host.Rewards.RaidKills)
	}
	if host.Rewards.CursedWeapons != killreward.CursedWeaponDrops(cursedDrops) {
		t.Errorf("Rewards.CursedWeapons = %T, want the graph's cursed weapon drops", host.Rewards.CursedWeapons)
	}
}
