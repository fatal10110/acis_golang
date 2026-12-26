package party

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// raidKillSteps lists, in the order frames carry them, the frames a raid
// boss's kill shows a player.
func raidKillSteps(frames [][]byte) []string {
	var steps []string
	for _, f := range frames {
		r := wire.NewReader(f[1:])
		switch f[0] {
		case serverpackets.OpcodeDie:
			steps = append(steps, "die")
		case serverpackets.OpcodeSystemMessage:
			switch int(r.ReadInt32()) {
			case serverpackets.SystemMessageRaidWasSuccessful:
				steps = append(steps, "raid was successful")
			case serverpackets.SystemMessageYouEarnedS1ExpAndS2SP:
				steps = append(steps, "exp")
			}
		case serverpackets.OpcodePlaySound:
			if r.ReadInt32(); r.ReadString() == serverpackets.SoundRaidWasSuccessful {
				steps = append(steps, "raid sound")
			}
		}
	}
	return steps
}

// TestRaidBossPartyKillOrder pins what a party's raid kill shows, each once
// and in this order: each member's reward, the boss dying, the raid success
// message, its sound (Creature.doDie, then RaidBoss.doDie). Someone outside
// the party sees all but the reward. The raid points and the noble's diary
// entry the members are credited with are not told.
func TestRaidBossPartyKillOrder(t *testing.T) {
	t.Parallel()
	g := bootGroup(t, []seat{{"Leader", 40}, {"Noble", 40}, {"Outsider", 40}})
	g.invite(t, 0, 1, 0)
	g.makeNoble(t, 1)
	tmpl := raidBoss(raidBossID)
	tmpl.RewardExp, tmpl.RewardSp = 5000, 250
	boss := g.spawnBesideLeader(t, tmpl)

	if !boss.TakeDamage(5000, g.combatant(t, 0)) {
		t.Fatal("the leader's hit did not kill the boss")
	}
	for i, want := range [][]string{
		{"exp", "die", "raid was successful", "raid sound"},
		{"exp", "die", "raid was successful", "raid sound"},
		{"die", "raid was successful", "raid sound"},
	} {
		if got := raidKillSteps(drainFrames(t, g.players[i].c)); !slices.Equal(got, want) {
			t.Errorf("%s was shown %v, want %v", g.players[i].name, got, want)
		}
	}

	g.srv.FlushPersistence(t)
	for i, credited := range []bool{true, true, false} {
		if rec := g.srv.RaidPoints.Record(g.players[i].id); rec.Found != credited {
			t.Errorf("%s has raid points: %v, want %v", g.players[i].name, rec.Found, credited)
		}
	}
	if got := diaryEntries(t, g, g.players[1].id); len(got) != 1 || got[0] != [2]int{1, raidBossID} {
		t.Errorf("noble member's diary = %v, want one raid entry for %d", got, raidBossID)
	}
}
