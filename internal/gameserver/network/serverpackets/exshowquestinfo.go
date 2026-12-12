package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// FrameExShowQuestInfo opens the client's own quest information window.
func FrameExShowQuestInfo() wire.Frame {
	w := newWriter()
	layout.EncodeExShowQuestInfo(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
