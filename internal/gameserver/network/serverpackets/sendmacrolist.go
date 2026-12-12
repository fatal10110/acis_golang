package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/macro"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeSendMacroList is the wire opcode for SendMacroList.
const OpcodeSendMacroList = opcode.GameServerSendMacroList

// FrameSendMacroList builds one SendMacroList packet: the list's revision,
// its macro count, and one macro, or none for the empty list's single
// packet. A list of n macros is sent as n packets sharing one revision.
func FrameSendMacroList(revision int32, count int, m *macro.Macro) wire.Frame {
	p := layout.SendMacroList{Revision: revision, Count: uint8(count)}
	// A macro has at most a dozen lines; a longer one spills to the heap.
	var buf [16]layout.MacroCommand
	if m != nil {
		lines := buf[:0]
		for _, c := range m.Commands {
			lines = append(lines, layout.MacroCommand{Type: uint8(c.Type), D1: c.D1, D2: uint8(c.D2), Text: c.Text})
		}
		p.HasMacro = true
		p.Macro = layout.Macro{ID: m.ID, Name: m.Name, Description: m.Description, Acronym: m.Acronym, Icon: uint8(m.Icon), Commands: lines}
	}
	w := newWriter()
	layout.EncodeSendMacroList(w, p)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
