package player

import "testing"

// A member on its way out of a dispersed clan is still of its alliance,
// whichever side of the attack it is on, though the clan is no longer found.
func TestLeavingMemberKeepsItsAlliance(t *testing.T) {
	t.Parallel()
	const alliance = 7
	ally, leaver := policyPair(t, policyGraph{ally: map[int32]int32{10: alliance}},
		policySide{clan: 10, karma: 1}, policySide{clan: 20, karma: 1})

	if !ally.AttackableWithoutForceBy(leaver) || !leaver.AttackableWithoutForceBy(ally) {
		t.Fatal("a karma player of another clan needs force, want none")
	}
	leaver.SetLeavingAlly(alliance)
	if ally.AttackableWithoutForceBy(leaver) || leaver.AttackableWithoutForceBy(ally) {
		t.Fatal("an ally on its way out is attackable without force, want force needed")
	}
	leaver.SetLeavingAlly(0)
	if !ally.AttackableWithoutForceBy(leaver) || !leaver.AttackableWithoutForceBy(ally) {
		t.Fatal("a player that left needs force, want none")
	}
}
