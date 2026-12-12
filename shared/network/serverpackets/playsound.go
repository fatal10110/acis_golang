package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// PlaySound asks the client to play a sound.
type PlaySound struct {
	// Type is 0 for a plain sound, else one of wireconst.PlaySoundType*.
	Type         int32
	File         string
	BindToObject bool
	ObjectID     int32
	Location     location.Location
	Delay        int32
}

// EncodePlaySound writes a PlaySound payload.
func EncodePlaySound(w *wire.Writer, p PlaySound) {
	w.WriteUint8(opcode.GameServerPlaySound)
	w.WriteInt32(p.Type)
	w.WriteString(p.File)
	w.WriteInt32(wire.BoolInt32(p.BindToObject))
	w.WriteInt32(p.ObjectID)
	writeLocation(w, p.Location)
	w.WriteInt32(p.Delay)
}

// DecodePlaySound parses a PlaySound payload.
func DecodePlaySound(payload []byte) (PlaySound, error) {
	r := newReader("PlaySound", opcode.GameServerPlaySound, payload)
	return decoded(&r, PlaySound{
		Type:         r.ReadInt32(),
		File:         r.ReadString(),
		BindToObject: r.flag(),
		ObjectID:     r.ReadInt32(),
		Location:     r.location(),
		Delay:        r.ReadInt32(),
	})
}
