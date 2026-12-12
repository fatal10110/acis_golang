package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeExPledgeSkillListAdd is the extended sub-opcode of the clan skill
// list's single-skill addition.
const OpcodeExPledgeSkillListAdd = opcode.GameServerExPledgeSkillListAdd

// FramePledgeSkillList builds a clan skill list packet.
func FramePledgeSkillList(skills []SkillListEntry) wire.Frame {
	// A clan has a few dozen skills at most; a longer list spills to the
	// heap.
	var buf [64]layout.PledgeSkill
	rows := buf[:0]
	for _, skill := range skills {
		rows = append(rows, layout.PledgeSkill{ID: skill.ID, Level: skill.Level})
	}
	w := newWriter()
	layout.EncodePledgeSkillList(w, layout.PledgeSkillList{Skills: rows})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePledgeSkillListAdd builds the clan skill list's addition of one
// skill at its new level.
func FramePledgeSkillListAdd(id, level int32) wire.Frame {
	w := newWriter()
	layout.EncodePledgeSkillListAdd(w, layout.PledgeSkillListAdd{ID: id, Level: level})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
