package move

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
)

// deckGeo is every cell a seabed under a deck: a height reads the layer
// nearest the height asked, and a ground line is open only between points
// nearest the same layer.
type deckGeo struct{ recordingGeo }

const (
	deckGeoSeabed = -3904
	deckGeoDeck   = -3568
)

func (deckGeo) layer(z int) int {
	if z-deckGeoSeabed <= deckGeoDeck-z {
		return deckGeoSeabed
	}
	return deckGeoDeck
}

func (g *deckGeo) Height(_, _, z int) int16 { return int16(g.layer(z)) }

func (g *deckGeo) CanMove(_, _, oz, _, _, tz int) bool { return g.layer(oz) == g.layer(tz) }

// A player left off both layers (a swimmer risen above its water's top
// under a deck) walking to a pawn on the deck a step away: the step reaching
// the pawn snaps to the deck, which the line from the seabed cannot reach, so
// it lands on the seabed, and the walk's end keeps it there instead of
// snapping it onto the deck.
func TestOffLayerReachedStepEndsOnTheFloor(t *testing.T) {
	clock := newMoveClock()
	mover, err := NewCreatureMove(location.Location{Z: -3751}, 100, &deckGeo{}, WithQueue(clock.q))
	if err != nil {
		t.Fatal(err)
	}
	mover.SetSpeeds(100, 100)
	controller, err := NewController(mover, &knowingFollowSelf{}, &eventLog{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !controller.MoveToPawn(&followTarget{x: 5, z: deckGeoDeck}, 0) {
		t.Fatal("MoveToPawn refused the walk")
	}
	mover.UpdatePosition(PositionUpdateInterval)
	if mover.Moving() {
		t.Fatalf("walk still under way at %+v after the step reaching the pawn", mover.Position())
	}
	if got, want := mover.Position(), (location.Location{X: 5, Z: deckGeoSeabed}); got != want {
		t.Fatalf("walk ended at %+v, want %+v on the seabed", got, want)
	}
}
