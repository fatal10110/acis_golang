package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeDeleteObject is the wire opcode for DeleteObject, which removes an
// object from the receiving client's screen.
const OpcodeDeleteObject = opcode.GameServerDeleteObject

// FrameDeleteObject builds the DeleteObject packet as an owned frame. It
// tells the client to stop rendering the object with objectID; seated
// selects the removal mode for a sitting character (0 = stand up before
// deleting, 1 = delete outright).
func FrameDeleteObject(objectID int32, seated bool) wire.Frame {
	w := newWriter()
	layout.EncodeDeleteObject(w, layout.DeleteObject{ObjectID: objectID, Seated: seated})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
