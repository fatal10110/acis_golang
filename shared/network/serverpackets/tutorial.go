package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TutorialShowHTML opens the tutorial window on a page.
type TutorialShowHTML struct {
	HTML string
}

// EncodeTutorialShowHTML writes a TutorialShowHTML payload.
func EncodeTutorialShowHTML(w *wire.Writer, p TutorialShowHTML) {
	w.WriteUint8(opcode.GameServerTutorialShowHTML)
	w.WriteString(p.HTML)
}

// DecodeTutorialShowHTML parses a TutorialShowHTML payload.
func DecodeTutorialShowHTML(payload []byte) (TutorialShowHTML, error) {
	r := newReader("TutorialShowHTML", opcode.GameServerTutorialShowHTML, payload)
	return decoded(&r, TutorialShowHTML{HTML: r.ReadString()})
}

// TutorialShowQuestionMark shows a tutorial question mark.
type TutorialShowQuestionMark struct {
	ID int32
}

// EncodeTutorialShowQuestionMark writes a TutorialShowQuestionMark payload.
func EncodeTutorialShowQuestionMark(w *wire.Writer, p TutorialShowQuestionMark) {
	w.WriteUint8(opcode.GameServerTutorialShowQuestionMark)
	w.WriteInt32(p.ID)
}

// DecodeTutorialShowQuestionMark parses a TutorialShowQuestionMark payload.
func DecodeTutorialShowQuestionMark(payload []byte) (TutorialShowQuestionMark, error) {
	r := newReader("TutorialShowQuestionMark", opcode.GameServerTutorialShowQuestionMark, payload)
	return decoded(&r, TutorialShowQuestionMark{ID: r.ReadInt32()})
}

// TutorialEnableClientEvent makes the client report a tutorial client event.
type TutorialEnableClientEvent struct {
	ID int32
}

// EncodeTutorialEnableClientEvent writes a TutorialEnableClientEvent
// payload.
func EncodeTutorialEnableClientEvent(w *wire.Writer, p TutorialEnableClientEvent) {
	w.WriteUint8(opcode.GameServerTutorialEnableClientEvent)
	w.WriteInt32(p.ID)
}

// DecodeTutorialEnableClientEvent parses a TutorialEnableClientEvent
// payload.
func DecodeTutorialEnableClientEvent(payload []byte) (TutorialEnableClientEvent, error) {
	r := newReader("TutorialEnableClientEvent", opcode.GameServerTutorialEnableClientEvent, payload)
	return decoded(&r, TutorialEnableClientEvent{ID: r.ReadInt32()})
}

// EncodeTutorialCloseHTML writes a TutorialCloseHTML payload, which closes
// the tutorial window.
func EncodeTutorialCloseHTML(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerTutorialCloseHTML)
}

// DecodeTutorialCloseHTML parses a TutorialCloseHTML payload.
func DecodeTutorialCloseHTML(payload []byte) error {
	return decodeBare("TutorialCloseHTML", opcode.GameServerTutorialCloseHTML, payload)
}

// RadarControl shows, removes or clears map markers.
type RadarControl struct {
	// Show is 0 to show a marker, 1 to remove it and 2 to clear the
	// markers, and Type the marker's kind.
	Show, Type int32
	X, Y, Z    int32
}

// EncodeRadarControl writes a RadarControl payload.
func EncodeRadarControl(w *wire.Writer, p RadarControl) {
	w.WriteUint8(opcode.GameServerRadarControl)
	w.WriteInt32(p.Show)
	w.WriteInt32(p.Type)
	w.WriteInt32(p.X)
	w.WriteInt32(p.Y)
	w.WriteInt32(p.Z)
}

// DecodeRadarControl parses a RadarControl payload.
func DecodeRadarControl(payload []byte) (RadarControl, error) {
	r := newReader("RadarControl", opcode.GameServerRadarControl, payload)
	return decoded(&r, RadarControl{Show: r.ReadInt32(), Type: r.ReadInt32(), X: r.ReadInt32(), Y: r.ReadInt32(), Z: r.ReadInt32()})
}
