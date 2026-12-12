package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeExColosseumFenceInfo is the extended sub-opcode for
// ExColosseumFenceInfo, which shows a fence.
const OpcodeExColosseumFenceInfo = opcode.GameServerExColosseumFenceInfo

// FenceInfo is what ExColosseumFenceInfo shows of a fence: the object id it
// is shown under, its type (1 corner columns only, 2 columns joined by
// fences), position and size.
type FenceInfo = layout.ExColosseumFenceInfo

// FrameExColosseumFenceInfo builds the ExColosseumFenceInfo packet as an
// owned frame.
func FrameExColosseumFenceInfo(info FenceInfo) wire.Frame {
	w := newWriter()
	layout.EncodeExColosseumFenceInfo(w, info)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
