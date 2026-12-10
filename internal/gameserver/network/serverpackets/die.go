package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeDie is the wire opcode for Die.
const OpcodeDie = opcode.GameServerDie

// DieOptions controls which death-window restart choices the client enables.
type DieOptions = layout.DieOptions

// FrameDie builds the death packet for a creature that is already dead.
func FrameDie(objectID int32, opts DieOptions) wire.Frame {
	w := newWriter()
	layout.EncodeDie(w, layout.Die{ObjectID: objectID, Options: opts})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
