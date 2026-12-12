package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExOlympiadMode switches the client into an Olympiad mode.
type ExOlympiadMode struct {
	Mode uint8
}

// EncodeExOlympiadMode writes an ExOlympiadMode payload.
func EncodeExOlympiadMode(w *wire.Writer, p ExOlympiadMode) {
	writeExtended(w, opcode.GameServerExOlympiadMode)
	w.WriteUint8(p.Mode)
}

// DecodeExOlympiadMode parses an ExOlympiadMode payload.
func DecodeExOlympiadMode(payload []byte) (ExOlympiadMode, error) {
	r := newExtendedReader("ExOlympiadMode", opcode.GameServerExOlympiadMode, payload)
	return decoded(&r, ExOlympiadMode{Mode: r.ReadUint8()})
}

// EncodeExOlympiadMatchEnd writes an ExOlympiadMatchEnd payload, which
// closes the match window.
func EncodeExOlympiadMatchEnd(w *wire.Writer) {
	writeExtended(w, opcode.GameServerExOlympiadMatchEnd)
}

// DecodeExOlympiadMatchEnd parses an ExOlympiadMatchEnd payload.
func DecodeExOlympiadMatchEnd(payload []byte) error {
	return decodeBareExtended("ExOlympiadMatchEnd", opcode.GameServerExOlympiadMatchEnd, payload)
}

// ExOlympiadUserInfo is a competitor's gauges in the match window.
type ExOlympiadUserInfo struct {
	Side      uint8
	ObjectID  int32
	Name      string
	ClassID   int32
	HP, MaxHP int32
	CP, MaxCP int32
}

// EncodeExOlympiadUserInfo writes an ExOlympiadUserInfo payload.
func EncodeExOlympiadUserInfo(w *wire.Writer, p ExOlympiadUserInfo) {
	writeExtended(w, opcode.GameServerExOlympiadUserInfo)
	w.WriteUint8(p.Side)
	w.WriteInt32(p.ObjectID)
	w.WriteString(p.Name)
	w.WriteInt32(p.ClassID)
	w.WriteInt32(p.HP)
	w.WriteInt32(p.MaxHP)
	w.WriteInt32(p.CP)
	w.WriteInt32(p.MaxCP)
}

// DecodeExOlympiadUserInfo parses an ExOlympiadUserInfo payload.
func DecodeExOlympiadUserInfo(payload []byte) (ExOlympiadUserInfo, error) {
	r := newExtendedReader("ExOlympiadUserInfo", opcode.GameServerExOlympiadUserInfo, payload)
	p := ExOlympiadUserInfo{
		Side: r.ReadUint8(), ObjectID: r.ReadInt32(), Name: r.ReadString(), ClassID: r.ReadInt32(),
		HP: r.ReadInt32(), MaxHP: r.ReadInt32(), CP: r.ReadInt32(), MaxCP: r.ReadInt32(),
	}
	return decoded(&r, p)
}

// ExOlympiadSpelledInfo is the effect icons a stadium's spectators see of
// one competitor.
type ExOlympiadSpelledInfo struct {
	ObjectID int32
	Effects  []EffectIcon
}

// EncodeExOlympiadSpelledInfo writes an ExOlympiadSpelledInfo payload.
func EncodeExOlympiadSpelledInfo(w *wire.Writer, p ExOlympiadSpelledInfo) {
	EncodeExOlympiadSpelledInfoHead(w, p.ObjectID, len(p.Effects))
	for _, e := range p.Effects {
		writeEffectIcon(w, e)
	}
}

// EncodeExOlympiadSpelledInfoHead writes an ExOlympiadSpelledInfo payload up
// to its icons. The caller writes rows icons after it with EncodeEffectIcon.
func EncodeExOlympiadSpelledInfoHead(w *wire.Writer, objectID int32, rows int) {
	writeExtended(w, opcode.GameServerExOlympiadSpelledInfo)
	w.WriteInt32(objectID)
	w.WriteInt32(int32(rows))
}

// EncodeEffectIcon writes one icon of an ExOlympiadSpelledInfo payload.
func EncodeEffectIcon(w *wire.Writer, e EffectIcon) {
	writeEffectIcon(w, e)
}

// DecodeExOlympiadSpelledInfo parses an ExOlympiadSpelledInfo payload.
func DecodeExOlympiadSpelledInfo(payload []byte) (ExOlympiadSpelledInfo, error) {
	r := newExtendedReader("ExOlympiadSpelledInfo", opcode.GameServerExOlympiadSpelledInfo, payload)
	p := ExOlympiadSpelledInfo{ObjectID: r.ReadInt32()}
	p.Effects = rows(&r, effectIconSize, r.effectIcon)
	return decoded(&r, p)
}
