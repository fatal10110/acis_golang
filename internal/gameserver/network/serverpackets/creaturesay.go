package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCreatureSay is a chat line shown in the chat window and, when it
// names a speaker in view, over the speaker's head.
const OpcodeCreatureSay = opcode.GameServerCreatureSay

// FrameCreatureSay builds a chat line said by objectID (0 for none) on chat
// channel sayType, shown after name.
func FrameCreatureSay(objectID, sayType int32, name, text string) wire.Frame {
	w := newWriter()
	layout.EncodeCreatureSay(w, layout.CreatureSay{ObjectID: objectID, SayType: sayType, Name: name, Text: text})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
