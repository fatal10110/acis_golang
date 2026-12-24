package pets

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// wantsToAttack reports whether h holds an attack desire on object id.
func wantsToAttack(h *npc.Hostile, id int32) bool {
	return slices.ContainsFunc(h.AI().Desires().Snapshot(), func(d ai.Desire) bool {
		return d.Kind() == ai.IntentionAttack && d.FinalTarget() != nil && d.FinalTarget().ObjectID() == id
	})
}

// TestAskedTeleportKeepsTheHateAddedAfterIt pins a summon an NPC's hook
// pulls next to that NPC and then wants to attack (Orfen's attacked hook):
// the hate held before the teleport is gone, what the hook adds after it is
// still there once the summon has landed. An NPC too far away to know the
// summon knows it from the pull on.
func TestAskedTeleportKeepsTheHateAddedAfterIt(t *testing.T) {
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
			near := h.srv.SpawnHostileNPCAt(t, location.Location{X: x + 200, Y: y, Z: z})
			far := h.srv.SpawnHostileNPCAt(t, location.Location{X: x + 20_200, Y: y, Z: z})
			h.srv.Settle(t)
			if !near.Knows(pet) || far.Knows(pet) {
				t.Fatal("the pet is not known beside it alone")
			}

			// pull has by teleport the pet next to it from its own queue,
			// then hate it by 50.
			near.AddDamageHate(pet, 0, 1000)
			pull := func(by *npc.Hostile) (known bool) {
				t.Helper()
				px, py, pz := by.Position()
				done := make(chan struct{})
				if !by.Queue().Post(func() {
					defer close(done)
					pet.TeleportJump(location.Jump{To: location.Location{X: px - 100, Y: py, Z: pz}})
					by.AddAttackDesire(pet, 50)
					known = by.Knows(pet)
				}) {
					t.Fatal("the NPC's queue is closed")
				}
				h.srv.Settle(t)
				<-done
				return known
			}
			for _, tc := range []struct {
				name string
				by   *npc.Hostile
			}{{"an NPC beside the pet", near}, {"an NPC far from the pet", far}} {
				if !pull(tc.by) {
					t.Errorf("%s does not know it inside the call that pulled it", tc.name)
				}
				if got := tc.by.AggroHate(pet); got != 50 {
					t.Errorf("%s hates it by %v once it landed, want the 50 added after the teleport", tc.name, got)
				}
				if tc.by == near && !wantsToAttack(near, pet.ObjectID()) {
					t.Errorf("%s lost the attack desire added after the teleport", tc.name)
				}
			}
			if near.AggroHate(pet) != 0 || near.Knows(pet) {
				t.Errorf("the NPC left behind hates the pet by %v and knows it: %v; want neither", near.AggroHate(pet), near.Knows(pet))
			}
		})
	}
}
