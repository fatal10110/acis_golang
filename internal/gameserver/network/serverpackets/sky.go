package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Sky packets switch every receiving client's sky rendering between day and
// night. SunRise and SunSet carry only their opcode. The server sends them
// only on an explicit operator request; the game clock's own day/night
// crossings do not send them.
const (
	// OpcodeSunRise is the wire opcode for SunRise, which turns the
	// client's sky to day.
	OpcodeSunRise = opcode.GameServerSunRise
	// OpcodeSunSet is the wire opcode for SunSet, which turns the client's
	// sky to night.
	OpcodeSunSet = opcode.GameServerSunSet
)

// OpcodeExRedSky is the extended sub-opcode for ExRedSky, which tints the
// client's sky red for a number of seconds.
const OpcodeExRedSky = opcode.GameServerExRedSky

// FrameSunRise builds the SunRise packet as an owned frame.
func FrameSunRise() wire.Frame {
	w := newWriter()
	layout.EncodeSunRise(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSunSet builds the SunSet packet as an owned frame.
func FrameSunSet() wire.Frame {
	w := newWriter()
	layout.EncodeSunSet(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExRedSky builds the ExRedSky packet, a red sky lasting duration
// seconds, as an owned frame.
func FrameExRedSky(duration int32) wire.Frame {
	w := newWriter()
	layout.EncodeExRedSky(w, layout.ExRedSky{Duration: duration})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
