package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeSkillList is the wire opcode for SkillList, the character's known
// skills sent on world entry and after any change to that set.
const OpcodeSkillList = opcode.GameServerSkillList

// SkillListEntry is one known skill as the client's skill window shows it.
//
// Disabled marks a skill greyed out in the client (worn formal wear, or a
// clan skill while the clan's reputation is negative).
type SkillListEntry = layout.SkillListEntry

// FrameSkillList builds the SkillList packet for skills as an owned frame. A
// character with no skill data loaded yet (the skill system isn't modeled)
// encodes as an empty list, which is a valid, client-accepted skill window.
func FrameSkillList(skills []SkillListEntry) wire.Frame {
	w := newWriter()
	layout.EncodeSkillList(w, layout.SkillList{Skills: skills})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
