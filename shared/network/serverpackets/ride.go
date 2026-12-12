package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Ride moves a player on or off a mount.
type Ride struct {
	ObjectID int32
	// Mounted is true for a mount and false for a dismount.
	Mounted   bool
	MountType int32
	// TemplateID is the mount's template id as the client knows it, offset
	// by 1000000. A dismount carries the offset alone.
	TemplateID int32
}

// EncodeRide writes a Ride payload.
func EncodeRide(w *wire.Writer, p Ride) {
	w.WriteUint8(opcode.GameServerRide)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(wire.BoolInt32(p.Mounted))
	w.WriteInt32(p.MountType)
	w.WriteInt32(p.TemplateID)
}

// DecodeRide parses a Ride payload.
func DecodeRide(payload []byte) (Ride, error) {
	r := newReader("Ride", opcode.GameServerRide, payload)
	return decoded(&r, Ride{ObjectID: r.ReadInt32(), Mounted: r.flag(), MountType: r.ReadInt32(), TemplateID: r.ReadInt32()})
}
