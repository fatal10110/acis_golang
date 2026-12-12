package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SpecialCamera plays one cutscene camera shot around an object.
type SpecialCamera struct {
	ObjectID int32
	// Distance is how far the camera stands from the object.
	Distance int32
	// Yaw and Pitch aim the camera at the object.
	Yaw, Pitch int32
	// Time is how long the camera takes to reach the shot; Duration is how
	// long the shot lasts.
	Time, Duration int32
	// Turn and Rise move the camera around and above the object over the
	// shot.
	Turn, Rise int32
	Widescreen int32
	Unknown    int32
}

// EncodeSpecialCamera writes a SpecialCamera payload.
func EncodeSpecialCamera(w *wire.Writer, p SpecialCamera) {
	w.WriteUint8(opcode.GameServerSpecialCamera)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.Distance)
	w.WriteInt32(p.Yaw)
	w.WriteInt32(p.Pitch)
	w.WriteInt32(p.Time)
	w.WriteInt32(p.Duration)
	w.WriteInt32(p.Turn)
	w.WriteInt32(p.Rise)
	w.WriteInt32(p.Widescreen)
	w.WriteInt32(p.Unknown)
}

// DecodeSpecialCamera parses a SpecialCamera payload.
func DecodeSpecialCamera(payload []byte) (SpecialCamera, error) {
	r := newReader("SpecialCamera", opcode.GameServerSpecialCamera, payload)
	return decoded(&r, SpecialCamera{
		ObjectID: r.ReadInt32(),
		Distance: r.ReadInt32(),
		Yaw:      r.ReadInt32(), Pitch: r.ReadInt32(),
		Time: r.ReadInt32(), Duration: r.ReadInt32(),
		Turn: r.ReadInt32(), Rise: r.ReadInt32(),
		Widescreen: r.ReadInt32(),
		Unknown:    r.ReadInt32(),
	})
}

// EncodeExPlayScene writes the ExPlayScene payload, which plays the client's
// built-in scene and has no body.
func EncodeExPlayScene(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExPlayScene)
}

// DecodeExPlayScene parses an ExPlayScene payload.
func DecodeExPlayScene(payload []byte) error {
	return decodeBareExtended("ExPlayScene", opcode.GameServerExPlayScene, payload)
}
