package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// CameraMode switches the client's camera. Mode is one of
// wireconst.CameraMode*.
type CameraMode struct {
	Mode int32
}

// EncodeCameraMode writes a CameraMode payload.
func EncodeCameraMode(w *wire.Writer, p CameraMode) {
	w.WriteUint8(opcode.GameServerCameraMode)
	w.WriteInt32(p.Mode)
}

// DecodeCameraMode parses a CameraMode payload.
func DecodeCameraMode(payload []byte) (CameraMode, error) {
	r := newReader("CameraMode", opcode.GameServerCameraMode, payload)
	return decoded(&r, CameraMode{Mode: r.ReadInt32()})
}
