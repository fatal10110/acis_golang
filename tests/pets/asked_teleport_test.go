package pets

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TestAskedTeleportOfASummon pins a summon an NPC's hook teleports
// (script.TeleportTo), which lands inside the teleport: an NPC that does not
// see the landing stops knowing it inside the call and has forgotten its
// hate, one that does goes on knowing it, and once landed the summon is known
// there.
func TestAskedTeleportOfASummon(t *testing.T) {
	t.Parallel()
	for name, opts := range map[string][]gameservertest.Option{
		"inline": nil,
		"pool":   {gameservertest.WithRealPool()},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := bootOwnerWithCollarOpts(t, opts)
			pet, _ := h.spawnWolf(t)
			drainUntilQuiet(t, h.client)
			x, y, z := h.srv.PlayerPosition(t, h.ownerID)
			witness := h.srv.SpawnHostileNPCAt(t, location.Location{X: x + 200, Y: y, Z: z})
			there := h.srv.SpawnHostileNPCAt(t, location.Location{X: x + 20_200, Y: y, Z: z})
			h.srv.Settle(t)

			// ask teleports the pet from the witness's queue and reports
			// whether the witness knows and hates it before that task ends.
			ask := func(to location.Location) (knows, hates bool) {
				t.Helper()
				done := make(chan struct{})
				if !witness.Queue().Post(func() {
					defer close(done)
					witness.AddDamageHate(pet, 0, 100)
					if witness.AggroHate(pet) <= 0 {
						t.Error("the NPC does not hate the pet before the teleport")
					}
					pet.TeleportJump(location.Jump{To: to})
					knows = witness.Knows(pet)
					hates = witness.AggroHate(pet) > 0
				}) {
					t.Fatal("the NPC's queue is closed")
				}
				h.srv.Settle(t)
				<-done
				return knows, hates
			}

			if knows, hates := ask(location.Location{X: x + 100, Y: y, Z: z}); !knows || hates {
				t.Errorf("pulled next to the NPC: known %v, hated %v; want known, not hated", knows, hates)
			}
			if !witness.Knows(pet) {
				t.Error("the NPC does not know the pet landed next to it")
			}
			if knows, hates := ask(location.Location{X: x + 20_000, Y: y, Z: z}); knows || hates {
				t.Errorf("sent far away: known %v, hated %v; want neither", knows, hates)
			}
			if witness.Knows(pet) || !there.Knows(pet) {
				t.Error("the landed pet is not known at its destination alone")
			}
		})
	}
}
