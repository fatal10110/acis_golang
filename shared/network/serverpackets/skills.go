package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SkillListEntry is one known skill as the client's skill window shows it.
type SkillListEntry struct {
	ID      int32
	Level   int32
	Passive bool
	// Disabled marks a skill greyed out in the client.
	Disabled bool
}

// skillListRowSize is the wire size of one SkillListEntry.
const skillListRowSize = 13

// SkillList is the character's known skills.
type SkillList struct {
	Skills []SkillListEntry
}

// EncodeSkillList writes a SkillList payload.
func EncodeSkillList(w *wire.Writer, p SkillList) {
	w.WriteUint8(opcode.GameServerSkillList)
	w.WriteInt32(int32(len(p.Skills)))
	for _, s := range p.Skills {
		w.WriteInt32(wire.BoolInt32(s.Passive))
		w.WriteInt32(s.Level)
		w.WriteInt32(s.ID)
		w.WriteUint8(wire.BoolByte(s.Disabled))
	}
}

// DecodeSkillList parses a SkillList payload.
func DecodeSkillList(payload []byte) (SkillList, error) {
	r := newReader("SkillList", opcode.GameServerSkillList, payload)
	var p SkillList
	if n := r.count(skillListRowSize); n > 0 {
		p.Skills = make([]SkillListEntry, n)
		for i := range p.Skills {
			s := &p.Skills[i]
			s.Passive = r.flag()
			s.Level = r.ReadInt32()
			s.ID = r.ReadInt32()
			s.Disabled = r.byteFlag()
		}
	}
	return decoded(&r, p)
}

// SkillCoolTimeEntry is one pending skill reuse timer.
type SkillCoolTimeEntry struct {
	SkillID          int32
	Level            int32
	ReuseSeconds     int32
	RemainingSeconds int32
}

// SkillCoolTime is the pending skill reuse timers.
type SkillCoolTime struct {
	Entries []SkillCoolTimeEntry
}

// EncodeSkillCoolTime writes a SkillCoolTime payload.
func EncodeSkillCoolTime(w *wire.Writer, p SkillCoolTime) {
	w.WriteUint8(opcode.GameServerSkillCoolTime)
	w.WriteInt32(int32(len(p.Entries)))
	for _, e := range p.Entries {
		w.WriteInt32(e.SkillID)
		w.WriteInt32(e.Level)
		w.WriteInt32(e.ReuseSeconds)
		w.WriteInt32(e.RemainingSeconds)
	}
}

// DecodeSkillCoolTime parses a SkillCoolTime payload.
func DecodeSkillCoolTime(payload []byte) (SkillCoolTime, error) {
	r := newReader("SkillCoolTime", opcode.GameServerSkillCoolTime, payload)
	var p SkillCoolTime
	if n := r.count(16); n > 0 {
		p.Entries = make([]SkillCoolTimeEntry, n)
		for i := range p.Entries {
			e := &p.Entries[i]
			e.SkillID = r.ReadInt32()
			e.Level = r.ReadInt32()
			e.ReuseSeconds = r.ReadInt32()
			e.RemainingSeconds = r.ReadInt32()
		}
	}
	return decoded(&r, p)
}

// AcquireSkillListEntry is one row of a trainer's skill list.
type AcquireSkillListEntry struct {
	ID      int32
	Level   int32
	Cost    int32
	Unknown int32
}

// AcquireSkillList is a trainer's list of learnable skills. The wire repeats
// each row's level, so a row holds it once.
type AcquireSkillList struct {
	Type   wireconst.AcquireSkillType
	Skills []AcquireSkillListEntry
}

// EncodeAcquireSkillList writes an AcquireSkillList payload.
func EncodeAcquireSkillList(w *wire.Writer, p AcquireSkillList) {
	w.WriteUint8(opcode.GameServerAcquireSkillList)
	w.WriteInt32(int32(p.Type))
	w.WriteInt32(int32(len(p.Skills)))
	for _, s := range p.Skills {
		w.WriteInt32(s.ID)
		w.WriteInt32(s.Level)
		w.WriteInt32(s.Level)
		w.WriteInt32(s.Cost)
		w.WriteInt32(s.Unknown)
	}
}

// DecodeAcquireSkillList parses an AcquireSkillList payload.
func DecodeAcquireSkillList(payload []byte) (AcquireSkillList, error) {
	r := newReader("AcquireSkillList", opcode.GameServerAcquireSkillList, payload)
	p := AcquireSkillList{Type: wireconst.AcquireSkillType(r.ReadInt32())}
	if n := r.count(20); n > 0 {
		p.Skills = make([]AcquireSkillListEntry, n)
		for i := range p.Skills {
			s := &p.Skills[i]
			s.ID = r.ReadInt32()
			s.Level = r.ReadInt32()
			r.fixed(s.Level)
			s.Cost = r.ReadInt32()
			s.Unknown = r.ReadInt32()
		}
	}
	return decoded(&r, p)
}

// SkillRequirement is one material a skill needs.
type SkillRequirement struct {
	Type    int32
	ItemID  int32
	Count   int32
	Unknown int32
}

// AcquireSkillInfo is what learning one skill costs.
type AcquireSkillInfo struct {
	ID           int32
	Level        int32
	SPCost       int32
	Mode         int32
	Requirements []SkillRequirement
}

// EncodeAcquireSkillInfo writes an AcquireSkillInfo payload.
func EncodeAcquireSkillInfo(w *wire.Writer, p AcquireSkillInfo) {
	w.WriteUint8(opcode.GameServerAcquireSkillInfo)
	w.WriteInt32(p.ID)
	w.WriteInt32(p.Level)
	w.WriteInt32(p.SPCost)
	w.WriteInt32(p.Mode)
	w.WriteInt32(int32(len(p.Requirements)))
	for _, req := range p.Requirements {
		w.WriteInt32(req.Type)
		w.WriteInt32(req.ItemID)
		w.WriteInt32(req.Count)
		w.WriteInt32(req.Unknown)
	}
}

// DecodeAcquireSkillInfo parses an AcquireSkillInfo payload.
func DecodeAcquireSkillInfo(payload []byte) (AcquireSkillInfo, error) {
	r := newReader("AcquireSkillInfo", opcode.GameServerAcquireSkillInfo, payload)
	p := AcquireSkillInfo{ID: r.ReadInt32(), Level: r.ReadInt32(), SPCost: r.ReadInt32(), Mode: r.ReadInt32()}
	if n := r.count(16); n > 0 {
		p.Requirements = make([]SkillRequirement, n)
		for i := range p.Requirements {
			req := &p.Requirements[i]
			req.Type = r.ReadInt32()
			req.ItemID = r.ReadInt32()
			req.Count = r.ReadInt32()
			req.Unknown = r.ReadInt32()
		}
	}
	return decoded(&r, p)
}

// EncodeAcquireSkillDone writes an AcquireSkillDone payload.
func EncodeAcquireSkillDone(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerAcquireSkillDone)
}

// DecodeAcquireSkillDone parses an AcquireSkillDone payload.
func DecodeAcquireSkillDone(payload []byte) error {
	return decodeBare("AcquireSkillDone", opcode.GameServerAcquireSkillDone, payload)
}
