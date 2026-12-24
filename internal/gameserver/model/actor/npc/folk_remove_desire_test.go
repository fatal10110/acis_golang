package npc

import "testing"

// TestFolkRemoveAllAttackDesireKeepsAttackersListed follows
// Npc.removeAllAttackDesire: every hate drops to zero while the attacker
// stays on the aggro list with its damage.
func TestFolkRemoveAllAttackDesireKeepsAttackersListed(t *testing.T) {
	r := newFolkFightRig(t)
	r.f.AddAttackDesireDamage(r.near, 30, 100)
	r.in.Run()
	if _, ok := r.f.MostHated(); !ok {
		t.Fatal("no hate before RemoveAllAttackDesire")
	}

	r.f.RemoveAllAttackDesire()
	got, listed := r.f.fight.aggro.Get(r.near)
	if !listed || got.Hate != 0 || got.Damage != 30 {
		t.Fatalf("aggro entry = %+v (listed %v), want listed with no hate and damage 30", got, listed)
	}
}
