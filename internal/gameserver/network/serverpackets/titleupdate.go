package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeTitleUpdate is the wire opcode for TitleUpdate.
const OpcodeTitleUpdate = opcode.GameServerTitleUpdate

// FrameTitleUpdate builds the packet that redraws objectID's title as
// title.
func FrameTitleUpdate(objectID int32, title string) wire.Frame {
	w := newWriter()
	layout.EncodeTitleUpdate(w, layout.TitleUpdate{ObjectID: objectID, Title: title})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
