package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/henna"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Symbol maker window opcodes.
const (
	OpcodeHennaEquipList       = opcode.GameServerHennaEquipList
	OpcodeHennaItemInfo        = opcode.GameServerHennaItemInfo
	OpcodeHennaUnequipList     = opcode.GameServerHennaUnequipList
	OpcodeHennaItemUnequipInfo = opcode.GameServerHennaItemUnequipInfo
)

// Symbol maker system messages (no parameter).
const (
	SystemMessageSymbolAdded    = wireconst.SystemMessageSymbolAdded
	SystemMessageSymbolDeleted  = wireconst.SystemMessageSymbolDeleted
	SystemMessageCantDrawSymbol = wireconst.SystemMessageCantDrawSymbol
	SystemMessageSymbolsFull    = wireconst.SystemMessageSymbolsFull
	SystemMessageSymbolNotFound = wireconst.SystemMessageSymbolNotFound
)

// HennaStats are the six base attributes a symbol window compares a
// symbol's change against, as the player has them now.
type HennaStats struct {
	INT, STR, CON, MEN, DEX, WIT int
}

// FrameHennaEquipList builds HennaEquipList (0xe2), the draw window: the
// player's adena, how many symbols the class may wear, then per symbol its
// id, dye, the dyes a draw takes, the draw price and a constant 1.
func FrameHennaEquipList(adena, maxSlots int, hennas []henna.Henna) wire.Frame {
	w := newWriter()
	layout.EncodeHennaEquipListHead(w, int32(adena), int32(maxSlots), len(hennas))
	for _, h := range hennas {
		layout.EncodeHennaOffer(w, hennaOffer(h, henna.DrawAmount, h.DrawPrice))
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameHennaUnequipList builds HennaUnequipList (0xe5), the deletion
// window: the player's adena, its free symbol slots, then per worn symbol
// its id, dye, the dyes a deletion hands back, the deletion price and a
// constant 1.
func FrameHennaUnequipList(adena, emptySlots int, hennas []henna.Henna) wire.Frame {
	w := newWriter()
	layout.EncodeHennaUnequipListHead(w, int32(adena), int32(emptySlots), len(hennas))
	for _, h := range hennas {
		layout.EncodeHennaOffer(w, hennaOffer(h, henna.RemoveAmount, h.RemovePrice()))
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameHennaItemInfo builds HennaItemInfo (0xe3), one symbol's draw
// details: its id, dye, dyes taken, price, a constant 1, the player's
// adena, then INT, STR, CON, MEN, DEX and WIT each as the current value
// and, in one byte, the value once drawn.
func FrameHennaItemInfo(h henna.Henna, adena int, now HennaStats) wire.Frame {
	w := newWriter()
	details := hennaDetails(hennaOffer(h, henna.DrawAmount, h.DrawPrice), adena, now,
		HennaStats{INT: now.INT + h.INT, STR: now.STR + h.STR, CON: now.CON + h.CON, MEN: now.MEN + h.MEN, DEX: now.DEX + h.DEX, WIT: now.WIT + h.WIT})
	layout.EncodeHennaItemInfo(w, layout.HennaItemInfo{HennaDetails: details})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameHennaItemUnequipInfo builds HennaItemUnequipInfo (0xe6), one worn
// symbol's deletion details: its id, dye, dyes handed back, price, a
// constant 1, the player's adena, then INT, STR, CON, MEN, DEX and WIT each
// as the current value and, in one byte, the value once deleted.
func FrameHennaItemUnequipInfo(h henna.Henna, adena int, now HennaStats) wire.Frame {
	w := newWriter()
	details := hennaDetails(hennaOffer(h, henna.RemoveAmount, h.RemovePrice()), adena, now,
		HennaStats{INT: now.INT - h.INT, STR: now.STR - h.STR, CON: now.CON - h.CON, MEN: now.MEN - h.MEN, DEX: now.DEX - h.DEX, WIT: now.WIT - h.WIT})
	layout.EncodeHennaItemUnequipInfo(w, layout.HennaItemUnequipInfo{HennaDetails: details})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func hennaOffer(h henna.Henna, dyes, price int) layout.HennaOffer {
	return layout.HennaOffer{SymbolID: int32(h.SymbolID), DyeID: h.DyeID, DyeAmount: int32(dyes), Price: int32(price)}
}

// hennaDetails pairs each attribute's current value with the low byte of its
// changed value.
func hennaDetails(offer layout.HennaOffer, adena int, now, after HennaStats) layout.HennaDetails {
	stat := func(now, after int) layout.HennaStat {
		return layout.HennaStat{Now: int32(now), After: uint8(after)}
	}
	return layout.HennaDetails{
		HennaOffer: offer,
		Adena:      int32(adena),
		INT:        stat(now.INT, after.INT),
		STR:        stat(now.STR, after.STR),
		CON:        stat(now.CON, after.CON),
		MEN:        stat(now.MEN, after.MEN),
		DEX:        stat(now.DEX, after.DEX),
		WIT:        stat(now.WIT, after.WIT),
	}
}
