package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCameraMode is the wire opcode for CameraMode, which switches the
// client's camera.
const OpcodeCameraMode = opcode.GameServerCameraMode

// CameraModeThirdPerson and CameraModeFirstPerson are the camera modes
// CameraMode carries: the ordinary camera, and the free camera a game
// master's //camera turns on.
const (
	CameraModeThirdPerson = wireconst.CameraModeThirdPerson
	CameraModeFirstPerson = wireconst.CameraModeFirstPerson
)

// FrameCameraMode builds the CameraMode packet as an owned frame.
func FrameCameraMode(mode int32) wire.Frame {
	w := newFrameWriter(OpcodeCameraMode)
	w.WriteInt32(mode)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
