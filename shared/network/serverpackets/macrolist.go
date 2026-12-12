package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// macroCommandMinSize is the wire size of a macro line with an empty text.
const macroCommandMinSize = 9

// MacroCommand is one line of a macro: its type, the skill id or shortcut
// page, the shortcut slot and the command text.
type MacroCommand struct {
	Type uint8
	D1   int32
	D2   uint8
	Text string
}

// Macro is one client macro. The wire numbers its lines from 1 in order.
type Macro struct {
	ID          int32
	Name        string
	Description string
	Acronym     string
	Icon        uint8
	Commands    []MacroCommand
}

// SendMacroList is one packet of the macro list: the list's revision, how
// many macros it holds and, when HasMacro is set, one of them. A list of n
// macros is sent as n packets sharing one revision; an empty list is one
// packet without a macro.
type SendMacroList struct {
	Revision int32
	Count    uint8
	HasMacro bool
	Macro    Macro
}

// EncodeSendMacroList writes a SendMacroList payload.
func EncodeSendMacroList(w *wire.Writer, p SendMacroList) {
	w.WriteUint8(opcode.GameServerSendMacroList)
	w.WriteInt32(p.Revision)
	w.WriteUint8(0) // unknown
	w.WriteUint8(p.Count)
	writeByteFlag(w, p.HasMacro)
	if !p.HasMacro {
		return
	}
	m := p.Macro
	w.WriteInt32(m.ID)
	w.WriteString(m.Name)
	w.WriteString(m.Description)
	w.WriteString(m.Acronym)
	w.WriteUint8(m.Icon)
	w.WriteUint8(uint8(len(m.Commands)))
	for i, c := range m.Commands {
		w.WriteUint8(uint8(i + 1))
		w.WriteUint8(c.Type)
		w.WriteInt32(c.D1)
		w.WriteUint8(c.D2)
		w.WriteString(c.Text)
	}
}

// DecodeSendMacroList parses a SendMacroList payload.
func DecodeSendMacroList(payload []byte) (SendMacroList, error) {
	r := newReader("SendMacroList", opcode.GameServerSendMacroList, payload)
	p := SendMacroList{Revision: r.ReadInt32()}
	r.fixedByte(0)
	p.Count = r.ReadUint8()
	p.HasMacro = r.byteFlag()
	if p.HasMacro {
		p.Macro = r.macro()
	}
	return decoded(&r, p)
}

func (r *reader) macro() Macro {
	m := Macro{ID: r.ReadInt32(), Name: r.ReadString(), Description: r.ReadString(), Acronym: r.ReadString(), Icon: r.ReadUint8()}
	n := r.count8(macroCommandMinSize)
	if n == 0 {
		return m
	}
	m.Commands = make([]MacroCommand, n)
	for i := range m.Commands {
		r.fixedByte(uint8(i + 1))
		m.Commands[i] = MacroCommand{Type: r.ReadUint8(), D1: r.ReadInt32(), D2: r.ReadUint8(), Text: r.ReadString()}
	}
	return m
}
