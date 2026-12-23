package npcs

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TestScanMissesAnObjectThatDepartedMeanwhile pins a scan of the grid that
// collected two objects marked as departing before their moves were made: once
// one has moved off and its mark has ended, the scan does not return it as
// though it had stayed. Whichever comes first has the other one move.
func TestScanMissesAnObjectThatDepartedMeanwhile(t *testing.T) {
	t.Parallel()
	srv, jumper, _, witness := bootAsked(t)
	x, y, z := jumper.Position()
	a := srv.SpawnHostileNPCAt(t, location.Location{X: x + 50, Y: y, Z: z})
	b := srv.SpawnHostileNPCAt(t, location.Location{X: x + 60, Y: y, Z: z})
	srv.Settle(t)

	var seen []int32
	srv.State.ForEachKnownInRadius(witness, 1000, func(o world.Tracked) {
		var other world.Tracked
		switch o.ObjectID() {
		case a.ObjectID():
			other = b
		case b.ObjectID():
			other = a
		default:
			return
		}
		seen = append(seen, o.ObjectID())
		arrive := srv.State.Depart(other)
		srv.State.Leave(other)
		arrive()
	})
	if len(seen) != 1 {
		t.Errorf("the scan returned %d of the two NPCs, want only the one that stayed", len(seen))
	}
}
