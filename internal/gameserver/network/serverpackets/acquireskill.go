package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeAcquireSkillList is the wire opcode for AcquireSkillList.
	OpcodeAcquireSkillList = opcode.GameServerAcquireSkillList
	// OpcodeAcquireSkillInfo is the wire opcode for AcquireSkillInfo.
	OpcodeAcquireSkillInfo = opcode.GameServerAcquireSkillInfo
	// OpcodeAcquireSkillDone is the wire opcode for AcquireSkillDone.
	OpcodeAcquireSkillDone = opcode.GameServerAcquireSkillDone
)

// AcquireSkillType is the trainer list mode sent in AcquireSkillList.
type AcquireSkillType = wireconst.AcquireSkillType

const (
	// AcquireSkillTypeUsual is the ordinary class trainer skill list.
	AcquireSkillTypeUsual = wireconst.AcquireSkillTypeUsual
	// AcquireSkillTypeFishing is the common/fishing skill list.
	AcquireSkillTypeFishing = wireconst.AcquireSkillTypeFishing
	// AcquireSkillTypeClan is the clan skill list.
	AcquireSkillTypeClan = wireconst.AcquireSkillTypeClan
)

// AcquireSkillListEntry is one row in an AcquireSkillList packet.
type AcquireSkillListEntry = layout.AcquireSkillListEntry

// SkillRequirement is one AcquireSkillInfo material requirement.
type SkillRequirement = layout.SkillRequirement

// FrameAcquireSkillList builds an AcquireSkillList packet.
func FrameAcquireSkillList(skillType AcquireSkillType, skills []AcquireSkillListEntry) wire.Frame {
	w := newWriter()
	layout.EncodeAcquireSkillList(w, layout.AcquireSkillList{Type: skillType, Skills: skills})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameAcquireSkillInfo builds an AcquireSkillInfo packet.
func FrameAcquireSkillInfo(id, level, spCost, mode int32, reqs []SkillRequirement) wire.Frame {
	w := newWriter()
	layout.EncodeAcquireSkillInfo(w, layout.AcquireSkillInfo{ID: id, Level: level, SPCost: spCost, Mode: mode, Requirements: reqs})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameAcquireSkillDone builds an AcquireSkillDone packet.
func FrameAcquireSkillDone() wire.Frame {
	w := newWriter()
	layout.EncodeAcquireSkillDone(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
