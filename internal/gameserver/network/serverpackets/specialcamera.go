package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeSpecialCamera is the wire opcode for SpecialCamera, which plays a
// cutscene camera shot around an object.
const OpcodeSpecialCamera = opcode.GameServerSpecialCamera

// FrameSpecialCamera builds the SpecialCamera packet for shot, centred on
// objectID, as an owned frame.
func FrameSpecialCamera(objectID int32, shot event.CameraShot) wire.Frame {
	w := newWriter()
	layout.EncodeSpecialCamera(w, layout.SpecialCamera{
		ObjectID:   objectID,
		Distance:   shot.Distance,
		Yaw:        shot.Yaw,
		Pitch:      shot.Pitch,
		Time:       shot.Time,
		Duration:   shot.Duration,
		Turn:       shot.Turn,
		Rise:       shot.Rise,
		Widescreen: shot.Widescreen,
		Unknown:    shot.Unknown,
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// OpcodeExPlayScene is the extended opcode of ExPlayScene, which plays the
// client's built-in scene. The packet has no body.
const OpcodeExPlayScene = opcode.GameServerExPlayScene

// FrameExPlayScene builds the ExPlayScene packet as an owned frame.
func FrameExPlayScene() wire.Frame {
	w := newWriter()
	layout.EncodeExPlayScene(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
