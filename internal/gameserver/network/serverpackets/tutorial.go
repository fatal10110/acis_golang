package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The tutorial window's opcodes.
const (
	OpcodeTutorialShowHTML          = opcode.GameServerTutorialShowHTML
	OpcodeTutorialShowQuestionMark  = opcode.GameServerTutorialShowQuestionMark
	OpcodeTutorialEnableClientEvent = opcode.GameServerTutorialEnableClientEvent
	OpcodeTutorialCloseHTML         = opcode.GameServerTutorialCloseHTML
)

// FrameTutorialShowHTML opens the tutorial window on page.
func FrameTutorialShowHTML(page string) wire.Frame {
	w := newWriter()
	layout.EncodeTutorialShowHTML(w, layout.TutorialShowHTML{HTML: page})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTutorialShowQuestionMark shows the tutorial question mark id, which
// the client answers with RequestTutorialQuestionMark once clicked.
func FrameTutorialShowQuestionMark(id int32) wire.Frame {
	w := newWriter()
	layout.EncodeTutorialShowQuestionMark(w, layout.TutorialShowQuestionMark{ID: id})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTutorialEnableClientEvent makes the client report the tutorial
// client event id with RequestTutorialClientEvent when it happens.
func FrameTutorialEnableClientEvent(id int32) wire.Frame {
	w := newWriter()
	layout.EncodeTutorialEnableClientEvent(w, layout.TutorialEnableClientEvent{ID: id})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameTutorialCloseHTML closes the tutorial window.
func FrameTutorialCloseHTML() wire.Frame {
	w := newWriter()
	layout.EncodeTutorialCloseHTML(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// OpcodeRadarControl is the wire opcode of RadarControl.
const OpcodeRadarControl = opcode.GameServerRadarControl

// Radar describes one RadarControl.
type Radar = layout.RadarControl

// FrameRadarControl builds the RadarControl r.
func FrameRadarControl(r Radar) wire.Frame {
	w := newWriter()
	layout.EncodeRadarControl(w, r)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
