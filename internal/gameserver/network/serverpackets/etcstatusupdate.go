package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeEtcStatusUpdate is the wire opcode for EtcStatusUpdate.
const OpcodeEtcStatusUpdate = opcode.GameServerEtcStatusUpdate

// EtcStatus is the compact set of miscellaneous status flags shown in the
// client status window.
type EtcStatus = layout.EtcStatusUpdate

// FrameEtcStatusUpdate builds the miscellaneous status update packet.
func FrameEtcStatusUpdate(s EtcStatus) wire.Frame {
	w := newWriter()
	layout.EncodeEtcStatusUpdate(w, s)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
