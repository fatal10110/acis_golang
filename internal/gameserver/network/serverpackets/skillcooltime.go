package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeSkillCoolTime is the wire opcode for SkillCoolTime.
const OpcodeSkillCoolTime = opcode.GameServerSkillCoolTime

// SkillCoolTimeEntry is one pending skill reuse timer.
type SkillCoolTimeEntry = layout.SkillCoolTimeEntry

// FrameSkillCoolTime builds the pending skill reuse packet.
func FrameSkillCoolTime(entries []SkillCoolTimeEntry) wire.Frame {
	w := newWriter()
	layout.EncodeSkillCoolTime(w, layout.SkillCoolTime{Entries: entries})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
