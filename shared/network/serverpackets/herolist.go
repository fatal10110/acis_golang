package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// HeroListEntry is one hero in ExHeroList.
type HeroListEntry struct {
	Name      string
	ClassID   int32
	ClanName  string
	ClanCrest int32
	AllyName  string
	AllyCrest int32
	Count     int32
}

// heroListEntryMinSize is the wire size of a row with empty names.
const heroListEntryMinSize = 22

// ExHeroList lists the heroes of the running era.
type ExHeroList struct {
	Heroes []HeroListEntry
}

// EncodeExHeroList writes an ExHeroList payload.
func EncodeExHeroList(w *wire.Writer, p ExHeroList) {
	writeExtended(w, opcode.GameServerExHeroList)
	w.WriteInt32(int32(len(p.Heroes)))
	for _, h := range p.Heroes {
		w.WriteString(h.Name)
		w.WriteInt32(h.ClassID)
		w.WriteString(h.ClanName)
		w.WriteInt32(h.ClanCrest)
		w.WriteString(h.AllyName)
		w.WriteInt32(h.AllyCrest)
		w.WriteInt32(h.Count)
	}
}

// DecodeExHeroList parses an ExHeroList payload.
func DecodeExHeroList(payload []byte) (ExHeroList, error) {
	r := newExtendedReader("ExHeroList", opcode.GameServerExHeroList, payload)
	return decoded(&r, ExHeroList{Heroes: rows(&r, heroListEntryMinSize, func() HeroListEntry {
		return HeroListEntry{
			Name:      r.ReadString(),
			ClassID:   r.ReadInt32(),
			ClanName:  r.ReadString(),
			ClanCrest: r.ReadInt32(),
			AllyName:  r.ReadString(),
			AllyCrest: r.ReadInt32(),
			Count:     r.ReadInt32(),
		}
	})})
}
