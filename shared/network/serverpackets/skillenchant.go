package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EnchantSkillEntry is one row in the enchantable skill list.
type EnchantSkillEntry struct {
	ID     int32
	Level  int32
	SPCost int32
	XPCost int64
}

// enchantSkillEntrySize is the wire size of a row.
const enchantSkillEntrySize = 20

// ExEnchantSkillList lists the skills the player can enchant.
type ExEnchantSkillList struct {
	Skills []EnchantSkillEntry
}

// EncodeExEnchantSkillList writes an ExEnchantSkillList payload.
func EncodeExEnchantSkillList(w *wire.Writer, p ExEnchantSkillList) {
	writeExtended(w, opcode.GameServerExEnchantSkillList)
	w.WriteInt32(int32(len(p.Skills)))
	for _, s := range p.Skills {
		w.WriteInt32(s.ID)
		w.WriteInt32(s.Level)
		w.WriteInt32(s.SPCost)
		w.WriteInt64(s.XPCost)
	}
}

// DecodeExEnchantSkillList parses an ExEnchantSkillList payload.
func DecodeExEnchantSkillList(payload []byte) (ExEnchantSkillList, error) {
	r := newExtendedReader("ExEnchantSkillList", opcode.GameServerExEnchantSkillList, payload)
	return decoded(&r, ExEnchantSkillList{Skills: rows(&r, enchantSkillEntrySize, func() EnchantSkillEntry {
		return EnchantSkillEntry{ID: r.ReadInt32(), Level: r.ReadInt32(), SPCost: r.ReadInt32(), XPCost: r.ReadInt64()}
	})})
}

// EnchantSkillRequirement is one material requirement for a skill enchant
// attempt.
type EnchantSkillRequirement struct {
	Type    int32
	ItemID  int32
	Count   int32
	Unknown int32
}

// enchantSkillRequirementSize is the wire size of a row.
const enchantSkillRequirementSize = 16

// ExEnchantSkillInfo is the cost, chance and materials of one skill enchant
// level.
type ExEnchantSkillInfo struct {
	ID           int32
	Level        int32
	SPCost       int32
	XPCost       int64
	Rate         int32
	Requirements []EnchantSkillRequirement
}

// EncodeExEnchantSkillInfo writes an ExEnchantSkillInfo payload.
func EncodeExEnchantSkillInfo(w *wire.Writer, p ExEnchantSkillInfo) {
	writeExtended(w, opcode.GameServerExEnchantSkillInfo)
	w.WriteInt32(p.ID)
	w.WriteInt32(p.Level)
	w.WriteInt32(p.SPCost)
	w.WriteInt64(p.XPCost)
	w.WriteInt32(p.Rate)
	w.WriteInt32(int32(len(p.Requirements)))
	for _, req := range p.Requirements {
		w.WriteInt32(req.Type)
		w.WriteInt32(req.ItemID)
		w.WriteInt32(req.Count)
		w.WriteInt32(req.Unknown)
	}
}

// DecodeExEnchantSkillInfo parses an ExEnchantSkillInfo payload.
func DecodeExEnchantSkillInfo(payload []byte) (ExEnchantSkillInfo, error) {
	r := newExtendedReader("ExEnchantSkillInfo", opcode.GameServerExEnchantSkillInfo, payload)
	p := ExEnchantSkillInfo{ID: r.ReadInt32(), Level: r.ReadInt32(), SPCost: r.ReadInt32(), XPCost: r.ReadInt64(), Rate: r.ReadInt32()}
	p.Requirements = rows(&r, enchantSkillRequirementSize, func() EnchantSkillRequirement {
		return EnchantSkillRequirement{Type: r.ReadInt32(), ItemID: r.ReadInt32(), Count: r.ReadInt32(), Unknown: r.ReadInt32()}
	})
	return decoded(&r, p)
}
