package serverpackets

import (
	"math"

	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// FlyToLocation is the animation of an actor's forced flight from Origin to
// Destination, along the trajectory Flight names (knockback, charge, ...).
type FlyToLocation struct {
	ObjectID    int32
	Destination location.Location
	Origin      location.Location
	Flight      skill.Flight
}

// EncodeFlyToLocation writes a FlyToLocation payload.
func EncodeFlyToLocation(w *wire.Writer, p FlyToLocation) {
	w.WriteUint8(opcode.GameServerFlyToLocation)
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.Destination)
	writeLocation(w, p.Origin)
	w.WriteInt32(int32(p.Flight))
}

// DecodeFlyToLocation parses a FlyToLocation payload.
func DecodeFlyToLocation(payload []byte) (FlyToLocation, error) {
	r := newReader("FlyToLocation", opcode.GameServerFlyToLocation, payload)
	p := FlyToLocation{ObjectID: r.ReadInt32(), Destination: r.location(), Origin: r.location()}
	flight := r.ReadInt32()
	if flight < 0 || flight > math.MaxUint8 {
		r.fail("flight kind holds %d", flight)
	}
	p.Flight = skill.Flight(flight)
	return decoded(&r, p)
}
