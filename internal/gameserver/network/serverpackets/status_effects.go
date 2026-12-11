package serverpackets

import (
	"sort"

	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeAbnormalStatusUpdate is the wire opcode for AbnormalStatusUpdate.
	OpcodeAbnormalStatusUpdate = opcode.GameServerAbnormalStatusUpdate
	// OpcodeShortBuffStatusUpdate is the wire opcode for ShortBuffStatusUpdate.
	OpcodeShortBuffStatusUpdate = opcode.GameServerShortBuffStatusUpdate
)

// AbnormalStatusEffect is one effect entry in AbnormalStatusUpdate.
type AbnormalStatusEffect struct {
	SkillID        int32
	Level          int32
	DurationMillis int
	Toggle         bool
}

// FrameAbnormalStatusUpdate builds the active abnormal effect list packet.
func FrameAbnormalStatusUpdate(effects []AbnormalStatusEffect) wire.Frame {
	icons := abnormalIcons(effects)
	if _, err := wire.Uint16Count(len(icons)); err != nil {
		return wire.InvalidFrame(err)
	}

	w := newWriter()
	layout.EncodeAbnormalStatusUpdate(w, layout.AbnormalStatusUpdate{Effects: icons})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameShortBuffStatusUpdate builds the compact short-buff status packet.
func FrameShortBuffStatusUpdate(skillID, level, duration int32) wire.Frame {
	w := newWriter()
	layout.EncodeShortBuffStatusUpdate(w, layout.ShortBuffStatusUpdate{SkillID: skillID, Level: level, Duration: duration})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// abnormalIcons lists the icons of effects: the ordinary ones in order, then
// each toggle once, by skill id.
func abnormalIcons(effects []AbnormalStatusEffect) []layout.EffectIcon {
	icons := make([]layout.EffectIcon, 0, len(effects))
	toggles := make([]AbnormalStatusEffect, 0)
	seenToggle := make(map[int32]bool)
	for _, e := range effects {
		if !e.Toggle {
			seconds := int32(e.DurationMillis / 1000)
			if e.DurationMillis == -1 {
				seconds = -1
			}
			icons = append(icons, layout.EffectIcon{SkillID: e.SkillID, Level: uint16(e.Level), Seconds: seconds})
			continue
		}
		if seenToggle[e.SkillID] {
			continue
		}
		seenToggle[e.SkillID] = true
		toggles = append(toggles, e)
	}
	sort.Slice(toggles, func(i, j int) bool {
		return toggles[i].SkillID < toggles[j].SkillID
	})
	for _, e := range toggles {
		icons = append(icons, layout.EffectIcon{SkillID: e.SkillID, Level: uint16(e.Level), Seconds: -1})
	}
	return icons
}

// OpcodePartySpelled is the wire opcode for PartySpelled, the effect icon
// list a party sees of one member or of a member's summon.
const OpcodePartySpelled = opcode.GameServerPartySpelled

// PartySpelled owner kinds.
const (
	PartySpelledPlayer   = wireconst.PartySpelledPlayer
	PartySpelledPet      = wireconst.PartySpelledPet
	PartySpelledServitor = wireconst.PartySpelledServitor
)

// FramePartySpelled builds the icon list of objectID, a kind owner, as its
// party sees it. Every entry reports its whole seconds left; a permanent
// one's -1 ms reads as 0, and toggles get no special encoding.
func FramePartySpelled(kind, objectID int32, effects []AbnormalStatusEffect) wire.Frame {
	// A party rarely shows more than a screenful of icons; a longer list
	// spills to the heap.
	var buf [32]layout.EffectIcon
	icons := buf[:0]
	for _, e := range effects {
		icons = append(icons, layout.EffectIcon{SkillID: e.SkillID, Level: uint16(e.Level), Seconds: int32(e.DurationMillis / 1000)})
	}
	w := newWriter()
	layout.EncodePartySpelled(w, layout.PartySpelled{Kind: kind, ObjectID: objectID, Effects: icons})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
