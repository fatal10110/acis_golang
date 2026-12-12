package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// PledgeSkill is one clan skill at its level.
type PledgeSkill struct {
	ID    int32
	Level int32
}

// pledgeSkillSize is the bytes of one PledgeSkill row.
const pledgeSkillSize = 8

// PledgeSkillList is the clan skill list.
type PledgeSkillList struct {
	Skills []PledgeSkill
}

// EncodePledgeSkillList writes a PledgeSkillList payload.
func EncodePledgeSkillList(w *wire.Writer, p PledgeSkillList) {
	writeExtended(w, opcode.GameServerExPledgeSkillList)
	w.WriteInt32(int32(len(p.Skills)))
	for _, s := range p.Skills {
		w.WriteInt32(s.ID)
		w.WriteInt32(s.Level)
	}
}

// DecodePledgeSkillList parses a PledgeSkillList payload.
func DecodePledgeSkillList(payload []byte) (PledgeSkillList, error) {
	r := newExtendedReader("PledgeSkillList", opcode.GameServerExPledgeSkillList, payload)
	var p PledgeSkillList
	p.Skills = rows(&r, pledgeSkillSize, func() PledgeSkill {
		return PledgeSkill{ID: r.ReadInt32(), Level: r.ReadInt32()}
	})
	return decoded(&r, p)
}

// PledgeSkillListAdd adds one skill at its new level to the clan skill list.
type PledgeSkillListAdd struct {
	ID    int32
	Level int32
}

// EncodePledgeSkillListAdd writes a PledgeSkillListAdd payload.
func EncodePledgeSkillListAdd(w *wire.Writer, p PledgeSkillListAdd) {
	writeExtended(w, opcode.GameServerExPledgeSkillListAdd)
	w.WriteInt32(p.ID)
	w.WriteInt32(p.Level)
}

// DecodePledgeSkillListAdd parses a PledgeSkillListAdd payload.
func DecodePledgeSkillListAdd(payload []byte) (PledgeSkillListAdd, error) {
	r := newExtendedReader("PledgeSkillListAdd", opcode.GameServerExPledgeSkillListAdd, payload)
	return decoded(&r, PledgeSkillListAdd{ID: r.ReadInt32(), Level: r.ReadInt32()})
}
