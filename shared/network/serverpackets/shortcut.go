package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Shortcut is one shortcut bar entry as the client receives it. Which fields
// the wire carries depends on Type: an item carries CharacterType,
// SharedReuseGroup, RemainingSeconds, ReuseSeconds and AugmentationID; a
// skill carries Level and CharacterType; any other type carries
// CharacterType alone.
type Shortcut struct {
	Type wireconst.ShortcutType
	// Index is the bar position: slot plus 12 times the page.
	Index            int32
	ID               int32
	CharacterType    int32
	Level            int32
	SharedReuseGroup int32
	RemainingSeconds int32
	ReuseSeconds     int32
	AugmentationID   int32
}

// shortcutMinSize is the wire size of the shortest row.
const shortcutMinSize = 16

// EncodeShortcut writes one shortcut row.
func EncodeShortcut(w *wire.Writer, s Shortcut) {
	w.WriteInt32(int32(s.Type))
	w.WriteInt32(s.Index)
	w.WriteInt32(s.ID)
	switch s.Type {
	case wireconst.ShortcutItem:
		w.WriteInt32(s.CharacterType)
		w.WriteInt32(s.SharedReuseGroup)
		w.WriteInt32(s.RemainingSeconds)
		w.WriteInt32(s.ReuseSeconds)
		w.WriteInt32(s.AugmentationID)
	case wireconst.ShortcutSkill:
		w.WriteInt32(s.Level)
		w.WriteUint8(0)
		w.WriteInt32(s.CharacterType)
	default:
		w.WriteInt32(s.CharacterType)
	}
}

// shortcut reads one shortcut row.
func (r *reader) shortcut() Shortcut {
	s := Shortcut{Type: wireconst.ShortcutType(r.ReadInt32()), Index: r.ReadInt32(), ID: r.ReadInt32()}
	switch s.Type {
	case wireconst.ShortcutItem:
		s.CharacterType = r.ReadInt32()
		s.SharedReuseGroup = r.ReadInt32()
		s.RemainingSeconds = r.ReadInt32()
		s.ReuseSeconds = r.ReadInt32()
		s.AugmentationID = r.ReadInt32()
	case wireconst.ShortcutSkill:
		s.Level = r.ReadInt32()
		r.fixedByte(0)
		s.CharacterType = r.ReadInt32()
	default:
		s.CharacterType = r.ReadInt32()
	}
	return s
}

// ShortCutInit fills the shortcut bar.
type ShortCutInit struct {
	Shortcuts []Shortcut
}

// EncodeShortCutInit writes a ShortCutInit payload.
func EncodeShortCutInit(w *wire.Writer, p ShortCutInit) {
	EncodeShortCutInitHead(w, len(p.Shortcuts))
	for _, s := range p.Shortcuts {
		EncodeShortcut(w, s)
	}
}

// EncodeShortCutInitHead writes what precedes the rows of a ShortCutInit
// payload of the given row count.
func EncodeShortCutInitHead(w *wire.Writer, rows int) {
	w.WriteUint8(opcode.GameServerShortCutInit)
	w.WriteInt32(int32(rows))
}

// DecodeShortCutInit parses a ShortCutInit payload.
func DecodeShortCutInit(payload []byte) (ShortCutInit, error) {
	r := newReader("ShortCutInit", opcode.GameServerShortCutInit, payload)
	return decoded(&r, ShortCutInit{Shortcuts: rows(&r, shortcutMinSize, r.shortcut)})
}

// ShortCutRegister puts one shortcut on the bar.
type ShortCutRegister struct {
	Shortcut Shortcut
}

// EncodeShortCutRegister writes a ShortCutRegister payload.
func EncodeShortCutRegister(w *wire.Writer, p ShortCutRegister) {
	w.WriteUint8(opcode.GameServerShortCutRegister)
	EncodeShortcut(w, p.Shortcut)
}

// DecodeShortCutRegister parses a ShortCutRegister payload.
func DecodeShortCutRegister(payload []byte) (ShortCutRegister, error) {
	r := newReader("ShortCutRegister", opcode.GameServerShortCutRegister, payload)
	return decoded(&r, ShortCutRegister{Shortcut: r.shortcut()})
}

// ShortCutDelete takes a shortcut off the bar.
type ShortCutDelete struct {
	// Index is the bar position: slot plus 12 times the page.
	Index int32
}

// EncodeShortCutDelete writes a ShortCutDelete payload.
func EncodeShortCutDelete(w *wire.Writer, p ShortCutDelete) {
	w.WriteUint8(opcode.GameServerShortCutDelete)
	w.WriteInt32(p.Index)
	w.WriteInt32(0)
}

// DecodeShortCutDelete parses a ShortCutDelete payload.
func DecodeShortCutDelete(payload []byte) (ShortCutDelete, error) {
	r := newReader("ShortCutDelete", opcode.GameServerShortCutDelete, payload)
	p := ShortCutDelete{Index: r.ReadInt32()}
	r.fixed(0)
	return decoded(&r, p)
}
