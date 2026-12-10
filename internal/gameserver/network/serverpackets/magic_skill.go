package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeMagicSkillUse is the wire opcode for MagicSkillUse.
	OpcodeMagicSkillUse = opcode.GameServerMagicSkillUse
	// OpcodeSetupGauge is the wire opcode for SetupGauge.
	OpcodeSetupGauge = opcode.GameServerSetupGauge
	// OpcodeMagicSkillLaunched is the wire opcode for MagicSkillLaunched.
	OpcodeMagicSkillLaunched = opcode.GameServerMagicSkillLaunched
	// OpcodeMagicSkillCanceled is the wire opcode for MagicSkillCanceled.
	OpcodeMagicSkillCanceled = opcode.GameServerMagicSkillCanceled
)

// GaugeColor is the client gauge color ordinal.
type GaugeColor = wireconst.GaugeColor

const (
	GaugeBlue  = wireconst.GaugeBlue
	GaugeRed   = wireconst.GaugeRed
	GaugeCyan  = wireconst.GaugeCyan
	GaugeGreen = wireconst.GaugeGreen
)

// SkillCastObject is one caster or target endpoint in a skill animation
// packet.
type SkillCastObject = layout.SkillCastObject

// FrameMagicSkillUse builds the cast-start animation packet.
func FrameMagicSkillUse(caster, target SkillCastObject, skillID, level int32, hitTime, reuseDelay int, success bool) wire.Frame {
	w := newWriter()
	layout.EncodeMagicSkillUse(w, layout.MagicSkillUse{
		Caster:     caster,
		Target:     target,
		SkillID:    skillID,
		Level:      level,
		HitTime:    int32(hitTime),
		ReuseDelay: int32(reuseDelay),
		Success:    success,
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameMagicSkillLaunched builds the cast-launch target packet.
func FrameMagicSkillLaunched(objectID, skillID, level int32, targetIDs []int32) wire.Frame {
	w := newWriter()
	layout.EncodeMagicSkillLaunched(w, layout.MagicSkillLaunched{ObjectID: objectID, SkillID: skillID, Level: level, TargetIDs: targetIDs})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameMagicSkillCanceled builds the cast-cancel animation packet.
func FrameMagicSkillCanceled(objectID int32) wire.Frame {
	w := newWriter()
	layout.EncodeMagicSkillCanceled(w, layout.MagicSkillCanceled{ObjectID: objectID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSetupGauge builds a cast/progress gauge packet.
func FrameSetupGauge(color GaugeColor, currentTime, maxTime int) wire.Frame {
	w := newWriter()
	layout.EncodeSetupGauge(w, layout.SetupGauge{Color: color, CurrentTime: int32(currentTime), MaxTime: int32(maxTime)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
