package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// FrameExAutoSoulShot builds the auto-shot toggle acknowledgement.
func FrameExAutoSoulShot(itemID int32, enabled bool) wire.Frame {
	w := newWriter()
	layout.EncodeExAutoSoulShot(w, layout.ExAutoSoulShot{ItemID: itemID, Enabled: enabled})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExUseSharedGroupItem builds the shared item reuse cooldown packet.
func FrameExUseSharedGroupItem(itemID, groupID int32, remainingMillis, totalMillis int) wire.Frame {
	w := newWriter()
	layout.EncodeExUseSharedGroupItem(w, layout.ExUseSharedGroupItem{
		ItemID:           itemID,
		GroupID:          groupID,
		RemainingSeconds: int32(remainingMillis / 1000),
		TotalSeconds:     int32(totalMillis / 1000),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
