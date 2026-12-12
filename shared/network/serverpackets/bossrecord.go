package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// BossRecordEntry is one boss in a player's raid point record.
type BossRecordEntry struct {
	BossID, Points int32
}

// bossRecordEntrySize is the wire size of a row.
const bossRecordEntrySize = 12

// ExGetBossRecord is a player's raid point record: its rank, its total
// points and its points per boss. A player with no record (HasRecord false)
// is written as an empty list padded with three zeros, and Entries is not
// written.
type ExGetBossRecord struct {
	Rank      int32
	Total     int32
	HasRecord bool
	Entries   []BossRecordEntry
}

// EncodeExGetBossRecord writes an ExGetBossRecord payload.
func EncodeExGetBossRecord(w *wire.Writer, p ExGetBossRecord) {
	writeExtended(w, opcode.GameServerExGetBossRecord)
	w.WriteInt32(p.Rank)
	w.WriteInt32(p.Total)
	if !p.HasRecord {
		w.WriteInt32(0)
		w.WriteInt32(0)
		w.WriteInt32(0)
		w.WriteInt32(0)
		return
	}
	w.WriteInt32(int32(len(p.Entries)))
	for _, e := range p.Entries {
		w.WriteInt32(e.BossID)
		w.WriteInt32(e.Points)
		w.WriteInt32(0)
	}
}

// DecodeExGetBossRecord parses an ExGetBossRecord payload. An empty list
// followed by nothing is a record with no rows; followed by the padding it
// is no record.
func DecodeExGetBossRecord(payload []byte) (ExGetBossRecord, error) {
	r := newExtendedReader("ExGetBossRecord", opcode.GameServerExGetBossRecord, payload)
	p := ExGetBossRecord{Rank: r.ReadInt32(), Total: r.ReadInt32(), HasRecord: true}
	p.Entries = rows(&r, bossRecordEntrySize, func() BossRecordEntry {
		e := BossRecordEntry{BossID: r.ReadInt32(), Points: r.ReadInt32()}
		r.fixed(0)
		return e
	})
	if len(p.Entries) == 0 && r.Err() == nil && r.Remaining() > 0 {
		p.HasRecord = false
		r.fixed(0)
		r.fixed(0)
		r.fixed(0)
	}
	return decoded(&r, p)
}
