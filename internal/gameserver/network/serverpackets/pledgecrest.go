package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodePledgeCrest is the wire opcode for PledgeCrest.
	OpcodePledgeCrest = opcode.GameServerPledgeCrest
	// OpcodeAllyCrest is the wire opcode for AllyCrest.
	OpcodeAllyCrest = opcode.GameServerAllyCrest
)

// FramePledgeCrest builds a pledge crest data response. Missing crest data is
// represented by a zero byte count.
func FramePledgeCrest(crestID int32, data []byte) wire.Frame {
	w := newWriter()
	layout.EncodePledgeCrest(w, layout.PledgeCrest{CrestID: crestID, Data: data})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameAllyCrest builds an alliance crest data response.
func FrameAllyCrest(crestID int32, data []byte) wire.Frame {
	w := newWriter()
	layout.EncodeAllyCrest(w, layout.AllyCrest{CrestID: crestID, Data: data})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExPledgeCrestLarge builds a large pledge crest data response.
func FrameExPledgeCrestLarge(crestID int32, data []byte) wire.Frame {
	w := newWriter()
	layout.EncodeExPledgeCrestLarge(w, layout.ExPledgeCrestLarge{CrestID: crestID, Data: data})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
