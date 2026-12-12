package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const regenMaxScale = 0.66

// FrameExRegenMax updates the client's heal-over-time regen gauge.
func FrameExRegenMax(count, period int32, hpRegen float64) wire.Frame {
	w := newWriter()
	layout.EncodeExRegenMax(w, layout.ExRegenMax{Count: count, Period: period, HPRegen: hpRegen * regenMaxScale})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
