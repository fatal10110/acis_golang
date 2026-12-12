package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodePlaySound is the wire opcode for PlaySound.
const OpcodePlaySound = opcode.GameServerPlaySound

// Sound describes a client-side sound playback request.
type Sound = layout.PlaySound

// FramePlaySound builds a static sound playback packet.
func FramePlaySound(file string) wire.Frame {
	return FramePlaySoundAt(Sound{File: file})
}

// FramePlaySoundAt builds a sound playback packet with all fields supplied.
func FramePlaySoundAt(sound Sound) wire.Frame {
	w := newWriter()
	layout.EncodePlaySound(w, sound)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameMusicAt builds the music playback packet bound to the object
// objectID standing at at, with no delay.
func FrameMusicAt(objectID int32, file string, at location.Location) wire.Frame {
	return FramePlaySoundAt(Sound{Type: wireconst.PlaySoundTypeMusic, File: file, BindToObject: true, ObjectID: objectID, Location: at})
}
