package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SSQFestivalBest is one cabal's best result in a festival this cycle: the
// score and the names of the party that set it.
type SSQFestivalBest = layout.SSQFestivalBest

// SSQFestival is one festival's line on the record's second page: what the
// festival is worth and each cabal's best result in it.
type SSQFestival = layout.SSQFestival

// FrameSSQStatusFestival builds SSQStatus page 2: the active period and each
// festival's worth and best results.
func FrameSSQStatusFestival(period byte, festivals []SSQFestival) wire.Frame {
	w := newWriter()
	layout.EncodeSSQStatusFestival(w, layout.SSQStatusFestival{Period: period, Festivals: festivals})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
