package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// QuestListEntry is one quest window row.
type QuestListEntry struct {
	QuestID int32
	Flags   int32
}

// questListEntrySize is the wire size of one QuestListEntry.
const questListEntrySize = 8

// QuestList is the quest window.
type QuestList struct {
	// Quests holds at most 65535 rows, the count the wire carries.
	Quests []QuestListEntry
}

// EncodeQuestList writes a QuestList payload.
func EncodeQuestList(w *wire.Writer, p QuestList) {
	w.WriteUint8(opcode.GameServerQuestList)
	w.WriteUint16(uint16(len(p.Quests)))
	for _, q := range p.Quests {
		w.WriteInt32(q.QuestID)
		w.WriteInt32(q.Flags)
	}
}

// DecodeQuestList parses a QuestList payload.
func DecodeQuestList(payload []byte) (QuestList, error) {
	r := newReader("QuestList", opcode.GameServerQuestList, payload)
	var p QuestList
	if n := r.count16(questListEntrySize); n > 0 {
		p.Quests = make([]QuestListEntry, n)
		for i := range p.Quests {
			p.Quests[i] = QuestListEntry{QuestID: r.ReadInt32(), Flags: r.ReadInt32()}
		}
	}
	return decoded(&r, p)
}

// ExShowQuestMark marks a quest of the quest window as moved to a new step.
type ExShowQuestMark struct {
	QuestID int32
}

// EncodeExShowQuestMark writes an ExShowQuestMark payload.
func EncodeExShowQuestMark(w *wire.Writer, p ExShowQuestMark) {
	writeExtended(w, opcode.GameServerExShowQuestMark)
	w.WriteInt32(p.QuestID)
}

// DecodeExShowQuestMark parses an ExShowQuestMark payload.
func DecodeExShowQuestMark(payload []byte) (ExShowQuestMark, error) {
	r := newExtendedReader("ExShowQuestMark", opcode.GameServerExShowQuestMark, payload)
	return decoded(&r, ExShowQuestMark{QuestID: r.ReadInt32()})
}
