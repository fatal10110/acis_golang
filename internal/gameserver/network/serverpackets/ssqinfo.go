package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeSSQInfo is the wire opcode for SSQInfo, the seven-signs sky state
// sent right after a character slot is chosen and on every period change.
const OpcodeSSQInfo = opcode.GameServerSSQInfo

// regularSkyState is the sky state shown outside seal validation, or when
// the competition was tied.
const regularSkyState = SSQSkyRegular

// Seven-signs sky states SSQInfo carries.
const (
	SSQSkyRegular = wireconst.SSQSkyRegular
	SSQSkyDusk    = wireconst.SSQSkyDusk
	SSQSkyDawn    = wireconst.SSQSkyDawn
	SSQSkyRed     = wireconst.SSQSkyRed
)

// FrameSSQInfo builds the SSQInfo packet showing the regular sky as an owned
// frame.
func FrameSSQInfo() wire.Frame {
	return FrameSSQInfoSky(regularSkyState)
}

// FrameSSQInfoSky builds the SSQInfo packet showing sky state as an owned
// frame.
func FrameSSQInfoSky(state uint16) wire.Frame {
	w := newWriter()
	layout.EncodeSSQInfo(w, layout.SSQInfo{Sky: state})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// SSQSky is the sky state showing cabal's sky: the regular one for no
// cabal.
func SSQSky(c sevensigns.Cabal) uint16 {
	switch c {
	case sevensigns.Dawn:
		return SSQSkyDawn
	case sevensigns.Dusk:
		return SSQSkyDusk
	default:
		return SSQSkyRegular
	}
}
