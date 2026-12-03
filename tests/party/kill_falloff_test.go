package party

import (
	"fmt"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// The kill falloff expectations below are the stock arithmetic of
// TestPartyKillSharesExpAcrossMembers with the victim's level lowered: the
// pool is the 5000 exp and 250 SP reward times factor^(diff - gap) past the
// gap, truncated; the party pool then takes the two-member 1.30 bonus,
// truncated, and Leader (40) and Member (30) split it 1600:900, exp rounded
// half up, SP truncated. Novice is out of the cutoff and Outsider is not in
// the party.

// falloffKill is one kill at a level difference and what it pays.
type falloffKill struct {
	diff int
	// solo is Outsider's gain killing alone; leader and member are the
	// party's gains when Leader kills.
	solo, leader, member gain
}

// killFalloff, for each kill, boots the reward party with opts and has
// Outsider (40) and then Leader (40) each kill a fresh monster kill.diff
// levels under them, checking each one's gains. Each character kills once:
// the suite's level table recomputes a character's level from its exp on
// the first gain.
func killFalloff(t *testing.T, kills []falloffKill, opts ...gameservertest.Option) {
	t.Helper()
	for _, k := range kills {
		t.Run(fmt.Sprintf("diff %d", k.diff), func(t *testing.T) { killFalloffAt(t, k, opts...) })
	}
}

// killFalloffAt is one kill of killFalloff, on its own server.
func killFalloffAt(t *testing.T, k falloffKill, opts ...gameservertest.Option) {
	g := bootGroup(t, []seat{{"Leader", 40}, {"Member", 30}, {"Novice", 19}, {"Outsider", 40}}, opts...)
	g.invite(t, 0, 1, 0)
	g.invite(t, 0, 2, 0)
	g.quiet(t)
	kill := func(killer, id int) []gain {
		t.Helper()
		tmpl := partyRewardMonster()
		tmpl.ID, tmpl.TemplateID, tmpl.Level = id, id, 40-k.diff
		x, y, z := g.srv.PlayerPosition(t, g.players[0].id)
		monster := g.srv.SpawnHostileNPCTemplateAt(t, tmpl, location.Location{X: x + 60, Y: y + 20, Z: z})
		g.quiet(t)
		if !monster.TakeDamage(1000, g.combatant(t, killer)) {
			t.Fatalf("diff %d: %s's hit did not kill the monster", k.diff, g.players[killer].name)
		}
		return g.earned(t)
	}
	if got, want := kill(3, 101), []gain{{}, {}, {}, k.solo}; !equalGains(got, want) {
		t.Errorf("diff %d solo gains = %+v, want %+v", k.diff, got, want)
	}
	if got, want := kill(0, 102), []gain{k.leader, k.member, {0, 0, true}, {}}; !equalGains(got, want) {
		t.Errorf("diff %d party gains = %+v, want %+v", k.diff, got, want)
	}
}

// TestKillFalloffDefaultsKeepStockRewards: with the falloff keys unset, a
// solo kill and a party kill pay the stock rewards at level differences 0,
// 5, 6 and 20.
func TestKillFalloffDefaultsKeepStockRewards(t *testing.T) {
	t.Parallel()
	killFalloff(t, []falloffKill{
		{0, gain{5000, 250, true}, gain{4160, 208, true}, gain{2340, 117, true}},
		{5, gain{5000, 250, true}, gain{4160, 208, true}, gain{2340, 117, true}},
		// 5000*5/6 = 4166 and 250*5/6 = 208; pool 5415/270.
		{6, gain{4166, 208, true}, gain{3466, 172, true}, gain{1949, 97, true}},
		// 5000*(5/6)^15 = 324 and 250*(5/6)^15 = 16; pool 421/20.
		{20, gain{324, 16, true}, gain{269, 12, true}, gain{152, 7, true}},
	})
}

// TestKillFalloffFactorOnePaysFullRewards: a factor of 1 pays a solo kill
// and a party kill their full reward at any level difference.
func TestKillFalloffFactorOnePaysFullRewards(t *testing.T) {
	t.Parallel()
	killFalloff(t, []falloffKill{
		{6, gain{5000, 250, true}, gain{4160, 208, true}, gain{2340, 117, true}},
		{20, gain{5000, 250, true}, gain{4160, 208, true}, gain{2340, 117, true}},
	}, gameservertest.WithKillLevelFalloff(5, 1))
}

// TestKillFalloffCustomGapAndFactor: a gap of 2 and a factor of 0.5 pay in
// full up to 2 levels and halve the reward for each level past them, for a
// solo kill and a party's pool alike.
func TestKillFalloffCustomGapAndFactor(t *testing.T) {
	t.Parallel()
	killFalloff(t, []falloffKill{
		{2, gain{5000, 250, true}, gain{4160, 208, true}, gain{2340, 117, true}},
		// 2500/125; pool 3250/162.
		{3, gain{2500, 125, true}, gain{2080, 103, true}, gain{1170, 58, true}},
		// 1250/62; pool 1625/80.
		{4, gain{1250, 62, true}, gain{1040, 51, true}, gain{585, 28, true}},
	}, gameservertest.WithKillLevelFalloff(2, 0.5))
}
