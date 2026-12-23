package npcs

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// gridWatcher stands on the grid and calls seen while an object leaves its
// surroundings or enters them.
type gridWatcher struct {
	world.Presence
	id   int32
	seen func(o world.Tracked, entered bool)
}

func (w *gridWatcher) ObjectID() int32          { return w.id }
func (w *gridWatcher) Kind() actor.Kind         { return actor.KindNPC }
func (w *gridWatcher) Discover(o world.Tracked) { w.seen(o, true) }
func (w *gridWatcher) Forget(o world.Tracked)   { w.seen(o, false) }

// TestAskedTeleportKnownWhileTheJumpRuns pins what the NPC that teleported a
// player next to it knows while the player's queue makes the jump, off the
// grid in between: a lingering player, which lands inside the jump, is known
// all along, so the NPC drops nothing it added after the teleport. A
// connected one, which lands once its client answers, is known at no point.
func TestAskedTeleportKnownWhileTheJumpRuns(t *testing.T) {
	t.Parallel()
	for name, lingers := range map[string]bool{"connected": false, "lingering": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv, jumper, _, _ := bootAsked(t)
			x, y, z := jumper.Position()
			far := srv.SpawnHostileNPCAt(t, location.Location{X: x + 20_200, Y: y, Z: z})
			if lingers {
				srv.DropInCombat(t, jumper.ObjectID(), jumper.client)
			}

			// Each written on the player's queue, which Settle waits for.
			var left, entered []bool
			watch := func(id int32, by *npc.Hostile, at location.Location) {
				w := &gridWatcher{id: id, seen: func(o world.Tracked, in bool) {
					if o.ObjectID() != jumper.ObjectID() {
						return
					}
					if in {
						entered = append(entered, by.Knows(jumper.target))
					} else {
						left = append(left, by.Knows(jumper.target))
					}
				}}
				srv.State.Spawn(w, at.X, at.Y, at.Z, 0)
				t.Cleanup(func() { srv.State.Despawn(w) })
			}
			watch(0x7f000001, far, location.Location{X: x + 50, Y: y, Z: z})
			watch(0x7f000002, far, location.Location{X: x + 20_100, Y: y, Z: z})
			left, entered = nil, nil

			var asked bool
			onNPCQueue(t, srv, far, func() {
				jumper.TeleportTo(x+20_000, y, z, 0)
				asked = far.Knows(jumper.target)
			})
			if len(left) != 1 || left[0] != lingers || asked != lingers {
				t.Errorf("known in the call %v and while leaving the grid %v, want %v and once %v", asked, left, lingers, lingers)
			}
			if lingers && (len(entered) != 1 || !entered[0]) || !lingers && len(entered) != 0 {
				t.Errorf("known while entering the grid again: %v", entered)
			}
			if got := far.Knows(jumper.target); got != lingers {
				t.Errorf("known after the jump %v, want %v", got, lingers)
			}
		})
	}
}
