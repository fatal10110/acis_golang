package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExCursedWeaponList lists the cursed weapons' item ids.
type ExCursedWeaponList struct {
	ItemIDs []int32
}

// EncodeExCursedWeaponList writes an ExCursedWeaponList payload.
func EncodeExCursedWeaponList(w *wire.Writer, p ExCursedWeaponList) {
	writeExtended(w, opcode.GameServerExCursedWeaponList)
	w.WriteInt32(int32(len(p.ItemIDs)))
	for _, id := range p.ItemIDs {
		w.WriteInt32(id)
	}
}

// DecodeExCursedWeaponList parses an ExCursedWeaponList payload.
func DecodeExCursedWeaponList(payload []byte) (ExCursedWeaponList, error) {
	r := newExtendedReader("ExCursedWeaponList", opcode.GameServerExCursedWeaponList, payload)
	return decoded(&r, ExCursedWeaponList{ItemIDs: rows(&r, 4, r.ReadInt32)})
}

// CursedWeaponLocation is where one active cursed weapon is.
type CursedWeaponLocation struct {
	ItemID   int32
	Active   bool
	Location location.Location
}

// cursedWeaponLocationSize is the wire size of a row.
const cursedWeaponLocationSize = 20

// ExCursedWeaponLocation lists where the active cursed weapons are. With
// none, the wire carries a second zero after the count.
type ExCursedWeaponLocation struct {
	Weapons []CursedWeaponLocation
}

// EncodeExCursedWeaponLocation writes an ExCursedWeaponLocation payload.
func EncodeExCursedWeaponLocation(w *wire.Writer, p ExCursedWeaponLocation) {
	writeExtended(w, opcode.GameServerExCursedWeaponLocation)
	w.WriteInt32(int32(len(p.Weapons)))
	if len(p.Weapons) == 0 {
		w.WriteInt32(0)
		return
	}
	for _, c := range p.Weapons {
		w.WriteInt32(c.ItemID)
		w.WriteInt32(wire.BoolInt32(c.Active))
		writeLocation(w, c.Location)
	}
}

// DecodeExCursedWeaponLocation parses an ExCursedWeaponLocation payload.
func DecodeExCursedWeaponLocation(payload []byte) (ExCursedWeaponLocation, error) {
	r := newExtendedReader("ExCursedWeaponLocation", opcode.GameServerExCursedWeaponLocation, payload)
	p := ExCursedWeaponLocation{Weapons: rows(&r, cursedWeaponLocationSize, func() CursedWeaponLocation {
		return CursedWeaponLocation{ItemID: r.ReadInt32(), Active: r.flag(), Location: r.location()}
	})}
	if len(p.Weapons) == 0 {
		r.fixed(0)
	}
	return decoded(&r, p)
}

// Earthquake shakes the screen of every client near a point.
type Earthquake struct {
	At        location.Location
	Intensity int32
	// Duration is in seconds.
	Duration int32
	// NPC marks a shake an NPC causes.
	NPC bool
}

// EncodeEarthquake writes an Earthquake payload.
func EncodeEarthquake(w *wire.Writer, p Earthquake) {
	w.WriteUint8(opcode.GameServerEarthquake)
	writeLocation(w, p.At)
	w.WriteInt32(p.Intensity)
	w.WriteInt32(p.Duration)
	w.WriteInt32(wire.BoolInt32(p.NPC))
}

// DecodeEarthquake parses an Earthquake payload.
func DecodeEarthquake(payload []byte) (Earthquake, error) {
	r := newReader("Earthquake", opcode.GameServerEarthquake, payload)
	return decoded(&r, Earthquake{At: r.location(), Intensity: r.ReadInt32(), Duration: r.ReadInt32(), NPC: r.flag()})
}
