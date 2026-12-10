package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodePlaySound is the wire opcode for PlaySound.
const OpcodePlaySound = opcode.GameServerPlaySound

// Sound describes a client-side sound playback request.
type Sound struct {
	Type         int32
	File         string
	BindToObject bool
	ObjectID     int32
	Location     location.Location
	Delay        int32
}

// FramePlaySound builds a static sound playback packet.
func FramePlaySound(file string) wire.Frame {
	return FramePlaySoundAt(Sound{File: file})
}

// FramePlaySoundAt builds a sound playback packet with all fields supplied.
func FramePlaySoundAt(sound Sound) wire.Frame {
	w := newFrameWriter(OpcodePlaySound)
	w.WriteInt32(sound.Type)
	w.WriteString(sound.File)
	w.WriteInt32(boolInt32(sound.BindToObject))
	w.WriteInt32(sound.ObjectID)
	w.WriteInt32(int32(sound.Location.X))
	w.WriteInt32(int32(sound.Location.Y))
	w.WriteInt32(int32(sound.Location.Z))
	w.WriteInt32(sound.Delay)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameMusicAt builds the music playback packet bound to the object
// objectID standing at at: type 1, no delay.
func FrameMusicAt(objectID int32, file string, at location.Location) wire.Frame {
	return FramePlaySoundAt(Sound{Type: 1, File: file, BindToObject: true, ObjectID: objectID, Location: at})
}
