package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeNpcSay is the wire opcode for NpcSay.
const OpcodeNpcSay = opcode.GameServerNpcSay

// The chat types an NPC line is sent as.
const (
	SayTypeAll   = wireconst.SayTypeAll
	SayTypeShout = wireconst.SayTypeShout
)

// FrameNpcSay builds a chat line spoken by a live NPC or summon.
func FrameNpcSay(objectID int32, npcID int, sayType int32, text string) wire.Frame {
	w := newWriter()
	layout.EncodeNpcSay(w, layout.NpcSay{ObjectID: objectID, SayType: sayType, TemplateID: int32(1_000_000 + npcID), Text: text})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
