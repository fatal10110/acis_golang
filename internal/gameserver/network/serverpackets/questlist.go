package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeQuestList is the wire opcode for QuestList.
const OpcodeQuestList = opcode.GameServerQuestList

// QuestListEntry is one quest row shown in the client's quest window.
type QuestListEntry = layout.QuestListEntry

// FrameQuestList builds the quest list packet.
func FrameQuestList(quests []QuestListEntry) wire.Frame {
	if _, err := wire.Uint16Count(len(quests)); err != nil {
		return wire.InvalidFrame(err)
	}
	w := newWriter()
	layout.EncodeQuestList(w, layout.QuestList{Quests: quests})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// OpcodeExShowQuestMark is the extended sub-opcode of ExShowQuestMark.
const OpcodeExShowQuestMark = opcode.GameServerExShowQuestMark

// FrameExShowQuestMark builds the packet that marks questID in the client's
// quest window as moved to a new step.
func FrameExShowQuestMark(questID int32) wire.Frame {
	w := newWriter()
	layout.EncodeExShowQuestMark(w, layout.ExShowQuestMark{QuestID: questID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
