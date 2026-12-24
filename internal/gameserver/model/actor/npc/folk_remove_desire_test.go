package npc

import "testing"

// TestFolkRemovingDesiresKeepsAttackersListed follows
// Npc.removeAllAttackDesire and Npc.removeAllDesire: every hate drops to zero
// while the attacker stays on the aggro list with its damage.
func TestFolkRemovingDesiresKeepsAttackersListed(t *testing.T) {
	for name, remove := range map[string]func(*Folk){
		"RemoveAllAttackDesire": (*Folk).RemoveAllAttackDesire,
		"RemoveAllDesire":       (*Folk).RemoveAllDesire,
	} {
		t.Run(name, func(t *testing.T) {
			r := newFolkFightRig(t)
			r.f.AddAttackDesireDamage(r.near, 30, 100)
			r.in.Run()
			if _, ok := r.f.MostHated(); !ok {
				t.Fatal("no hate before the removal")
			}

			remove(r.f)
			got, listed := r.f.fight.aggro.Get(r.near)
			if !listed || got.Hate != 0 || got.Damage != 30 {
				t.Fatalf("aggro entry = %+v (listed %v), want listed with no hate and damage 30", got, listed)
			}
		})
	}
}
