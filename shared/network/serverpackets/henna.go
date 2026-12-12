package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The wire sizes of one row of the draw and deletion windows and of the dye
// summary.
const (
	hennaOfferSize = 20
	hennaSlotSize  = 8
)

// HennaOffer is one symbol of the draw or deletion window: its id, its dye,
// the dyes a draw takes or a deletion hands back, and the price.
type HennaOffer struct {
	SymbolID  int32
	DyeID     int32
	DyeAmount int32
	Price     int32
}

// EncodeHennaOffer writes one row of the draw or deletion window.
func EncodeHennaOffer(w *wire.Writer, h HennaOffer) {
	w.WriteInt32(h.SymbolID)
	w.WriteInt32(h.DyeID)
	w.WriteInt32(h.DyeAmount)
	w.WriteInt32(h.Price)
	w.WriteInt32(1)
}

func (r *reader) hennaOffer() HennaOffer {
	h := HennaOffer{SymbolID: r.ReadInt32(), DyeID: r.ReadInt32(), DyeAmount: r.ReadInt32(), Price: r.ReadInt32()}
	r.fixed(1)
	return h
}

// HennaEquipList is the draw window: the player's adena, how many symbols the
// class may wear and the symbols on offer.
type HennaEquipList struct {
	Adena    int32
	MaxSlots int32
	Hennas   []HennaOffer
}

// EncodeHennaEquipList writes a HennaEquipList payload.
func EncodeHennaEquipList(w *wire.Writer, p HennaEquipList) {
	EncodeHennaEquipListHead(w, p.Adena, p.MaxSlots, len(p.Hennas))
	for _, h := range p.Hennas {
		EncodeHennaOffer(w, h)
	}
}

// EncodeHennaEquipListHead writes a HennaEquipList up to its rows, which the
// sender then writes with EncodeHennaOffer.
func EncodeHennaEquipListHead(w *wire.Writer, adena, maxSlots int32, rows int) {
	writeHennaListHead(w, opcode.GameServerHennaEquipList, adena, maxSlots, rows)
}

// DecodeHennaEquipList parses a HennaEquipList payload.
func DecodeHennaEquipList(payload []byte) (HennaEquipList, error) {
	r := newReader("HennaEquipList", opcode.GameServerHennaEquipList, payload)
	p := HennaEquipList{Adena: r.ReadInt32(), MaxSlots: r.ReadInt32()}
	p.Hennas = rows(&r, hennaOfferSize, r.hennaOffer)
	return decoded(&r, p)
}

// HennaUnequipList is the deletion window: the player's adena, its free
// symbol slots and the symbols it wears.
type HennaUnequipList struct {
	Adena      int32
	EmptySlots int32
	Hennas     []HennaOffer
}

// EncodeHennaUnequipList writes a HennaUnequipList payload.
func EncodeHennaUnequipList(w *wire.Writer, p HennaUnequipList) {
	EncodeHennaUnequipListHead(w, p.Adena, p.EmptySlots, len(p.Hennas))
	for _, h := range p.Hennas {
		EncodeHennaOffer(w, h)
	}
}

// EncodeHennaUnequipListHead writes a HennaUnequipList up to its rows, which
// the sender then writes with EncodeHennaOffer.
func EncodeHennaUnequipListHead(w *wire.Writer, adena, emptySlots int32, rows int) {
	writeHennaListHead(w, opcode.GameServerHennaUnequipList, adena, emptySlots, rows)
}

// DecodeHennaUnequipList parses a HennaUnequipList payload.
func DecodeHennaUnequipList(payload []byte) (HennaUnequipList, error) {
	r := newReader("HennaUnequipList", opcode.GameServerHennaUnequipList, payload)
	p := HennaUnequipList{Adena: r.ReadInt32(), EmptySlots: r.ReadInt32()}
	p.Hennas = rows(&r, hennaOfferSize, r.hennaOffer)
	return decoded(&r, p)
}

func writeHennaListHead(w *wire.Writer, op byte, adena, slots int32, rows int) {
	w.WriteUint8(op)
	w.WriteInt32(adena)
	w.WriteInt32(slots)
	w.WriteInt32(int32(rows))
}

// HennaStat is one attribute as it is and, in one byte, as it will be.
type HennaStat struct {
	Now   int32
	After uint8
}

// HennaDetails is one symbol's draw or deletion details: the symbol, the
// player's adena and how its attributes change.
type HennaDetails struct {
	HennaOffer
	Adena                        int32
	INT, STR, CON, MEN, DEX, WIT HennaStat
}

// HennaItemInfo is one symbol's draw details.
type HennaItemInfo struct {
	HennaDetails
}

// EncodeHennaItemInfo writes a HennaItemInfo payload.
func EncodeHennaItemInfo(w *wire.Writer, p HennaItemInfo) {
	writeHennaDetails(w, opcode.GameServerHennaItemInfo, p.HennaDetails)
}

// DecodeHennaItemInfo parses a HennaItemInfo payload.
func DecodeHennaItemInfo(payload []byte) (HennaItemInfo, error) {
	r := newReader("HennaItemInfo", opcode.GameServerHennaItemInfo, payload)
	return decoded(&r, HennaItemInfo{HennaDetails: r.hennaDetails()})
}

// HennaItemUnequipInfo is one worn symbol's deletion details.
type HennaItemUnequipInfo struct {
	HennaDetails
}

// EncodeHennaItemUnequipInfo writes a HennaItemUnequipInfo payload.
func EncodeHennaItemUnequipInfo(w *wire.Writer, p HennaItemUnequipInfo) {
	writeHennaDetails(w, opcode.GameServerHennaItemUnequipInfo, p.HennaDetails)
}

// DecodeHennaItemUnequipInfo parses a HennaItemUnequipInfo payload.
func DecodeHennaItemUnequipInfo(payload []byte) (HennaItemUnequipInfo, error) {
	r := newReader("HennaItemUnequipInfo", opcode.GameServerHennaItemUnequipInfo, payload)
	return decoded(&r, HennaItemUnequipInfo{HennaDetails: r.hennaDetails()})
}

func writeHennaDetails(w *wire.Writer, op byte, d HennaDetails) {
	w.WriteUint8(op)
	EncodeHennaOffer(w, d.HennaOffer)
	w.WriteInt32(d.Adena)
	for _, s := range [...]HennaStat{d.INT, d.STR, d.CON, d.MEN, d.DEX, d.WIT} {
		w.WriteInt32(s.Now)
		w.WriteUint8(s.After)
	}
}

func (r *reader) hennaDetails() HennaDetails {
	d := HennaDetails{HennaOffer: r.hennaOffer(), Adena: r.ReadInt32()}
	for _, s := range [...]*HennaStat{&d.INT, &d.STR, &d.CON, &d.MEN, &d.DEX, &d.WIT} {
		s.Now, s.After = r.ReadInt32(), r.ReadUint8()
	}
	return d
}

// HennaSlot is one worn symbol; ActiveSymbolID is 0 when the dye is not
// usable by the current class.
type HennaSlot struct {
	SymbolID       int32
	ActiveSymbolID int32
}

// EncodeHennaSlot writes one row of the dye summary.
func EncodeHennaSlot(w *wire.Writer, s HennaSlot) {
	w.WriteInt32(s.SymbolID)
	w.WriteInt32(s.ActiveSymbolID)
}

// HennaSummary is a character's equipped dyes: the attribute bonuses, the
// symbol slots and the worn symbols.
type HennaSummary struct {
	INT, STR, CON, MEN, DEX, WIT uint8
	MaxSlots                     int32
	Equipped                     []HennaSlot
}

// HennaInfo is the player's own dye summary.
type HennaInfo struct {
	HennaSummary
}

// EncodeHennaInfo writes a HennaInfo payload.
func EncodeHennaInfo(w *wire.Writer, p HennaInfo) {
	encodeHennaSummary(w, p.HennaSummary, EncodeHennaInfoHead)
}

// EncodeHennaInfoHead writes a HennaInfo up to its rows, which the sender
// then writes with EncodeHennaSlot; s.Equipped is not read.
func EncodeHennaInfoHead(w *wire.Writer, s HennaSummary, rows int) {
	writeHennaSummaryHead(w, opcode.GameServerHennaInfo, s, rows)
}

// DecodeHennaInfo parses a HennaInfo payload.
func DecodeHennaInfo(payload []byte) (HennaInfo, error) {
	r := newReader("HennaInfo", opcode.GameServerHennaInfo, payload)
	return decoded(&r, HennaInfo{HennaSummary: r.hennaSummary()})
}

// GMHennaInfo is a game master's view of a character's dye summary.
type GMHennaInfo struct {
	HennaSummary
}

// EncodeGMHennaInfo writes a GMHennaInfo payload.
func EncodeGMHennaInfo(w *wire.Writer, p GMHennaInfo) {
	encodeHennaSummary(w, p.HennaSummary, EncodeGMHennaInfoHead)
}

// EncodeGMHennaInfoHead writes a GMHennaInfo up to its rows, which the sender
// then writes with EncodeHennaSlot; s.Equipped is not read.
func EncodeGMHennaInfoHead(w *wire.Writer, s HennaSummary, rows int) {
	writeHennaSummaryHead(w, opcode.GameServerGMHennaInfo, s, rows)
}

// DecodeGMHennaInfo parses a GMHennaInfo payload.
func DecodeGMHennaInfo(payload []byte) (GMHennaInfo, error) {
	r := newReader("GMHennaInfo", opcode.GameServerGMHennaInfo, payload)
	return decoded(&r, GMHennaInfo{HennaSummary: r.hennaSummary()})
}

func encodeHennaSummary(w *wire.Writer, s HennaSummary, head func(*wire.Writer, HennaSummary, int)) {
	head(w, s, len(s.Equipped))
	for _, e := range s.Equipped {
		EncodeHennaSlot(w, e)
	}
}

func writeHennaSummaryHead(w *wire.Writer, op byte, s HennaSummary, rows int) {
	w.WriteUint8(op)
	w.WriteUint8(s.INT)
	w.WriteUint8(s.STR)
	w.WriteUint8(s.CON)
	w.WriteUint8(s.MEN)
	w.WriteUint8(s.DEX)
	w.WriteUint8(s.WIT)
	w.WriteInt32(s.MaxSlots)
	w.WriteInt32(int32(rows))
}

func (r *reader) hennaSummary() HennaSummary {
	s := HennaSummary{
		INT: r.ReadUint8(), STR: r.ReadUint8(), CON: r.ReadUint8(), MEN: r.ReadUint8(), DEX: r.ReadUint8(), WIT: r.ReadUint8(),
		MaxSlots: r.ReadInt32(),
	}
	s.Equipped = rows(r, hennaSlotSize, func() HennaSlot {
		return HennaSlot{SymbolID: r.ReadInt32(), ActiveSymbolID: r.ReadInt32()}
	})
	return s
}
