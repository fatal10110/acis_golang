package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/henna"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Opcodes of the equipped-dye summaries.
const (
	OpcodeHennaInfo   = opcode.GameServerHennaInfo
	OpcodeGMHennaInfo = opcode.GameServerGMHennaInfo
)

// FrameHennaInfo builds the equipped-dye summary for HennaInfo (0xe4).
func FrameHennaInfo(snap henna.Snapshot) wire.Frame {
	w := newWriter()
	layout.EncodeHennaInfoHead(w, hennaSummary(snap), len(snap.Equipped))
	writeHennaSlots(w, snap.Equipped)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameGMHennaInfo builds a game master's view of a character's equipped
// dyes: HennaInfo's summary under its own opcode.
func FrameGMHennaInfo(snap henna.Snapshot) wire.Frame {
	w := newWriter()
	layout.EncodeGMHennaInfoHead(w, hennaSummary(snap), len(snap.Equipped))
	writeHennaSlots(w, snap.Equipped)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// hennaSummary is snap without its worn symbols.
func hennaSummary(snap henna.Snapshot) layout.HennaSummary {
	return layout.HennaSummary{
		INT: uint8(snap.INT), STR: uint8(snap.STR), CON: uint8(snap.CON),
		MEN: uint8(snap.MEN), DEX: uint8(snap.DEX), WIT: uint8(snap.WIT),
		MaxSlots: int32(snap.MaxSlots),
	}
}

func writeHennaSlots(w *wire.Writer, equipped []henna.Equipped) {
	for _, e := range equipped {
		layout.EncodeHennaSlot(w, layout.HennaSlot{SymbolID: int32(e.SymbolID), ActiveSymbolID: int32(e.ActiveSymbolID)})
	}
}
