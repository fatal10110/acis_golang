package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// FrameExMailArrived builds the mail-popup notification packet.
func FrameExMailArrived() wire.Frame {
	w := newWriter()
	layout.EncodeExMailArrived(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
