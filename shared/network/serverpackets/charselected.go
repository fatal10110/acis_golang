package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// charSelectedReservedStats is how many zero int32 follow the attributes of
// a CharSelected.
const charSelectedReservedStats = 30

// CharSelected echoes the character chosen to enter the world.
type CharSelected struct {
	Name     string
	ObjectID int32
	Title    string
	// SessionID is the session-key half the client presents back unchanged
	// once it sends EnterWorld.
	SessionID    int32
	ClanID       int32
	Sex          int32
	Race         int32
	ClassID      int32
	At           location.Location
	CurHP, CurMP float64
	SP           int32
	Exp          int64
	Level        int32
	Karma        int32
	PKKills      int32

	INT, STR, CON, MEN, DEX, WIT int32

	// GameTime is the current in-game minute of day, 0-1439.
	GameTime int32
}

// EncodeCharSelected writes a CharSelected payload.
func EncodeCharSelected(w *wire.Writer, p CharSelected) {
	w.WriteUint8(opcode.GameServerCharSelected)
	w.WriteString(p.Name)
	w.WriteInt32(p.ObjectID)
	w.WriteString(p.Title)
	w.WriteInt32(p.SessionID)
	w.WriteInt32(p.ClanID)
	w.WriteInt32(0) // unknown
	w.WriteInt32(p.Sex)
	w.WriteInt32(p.Race)
	w.WriteInt32(p.ClassID)
	w.WriteInt32(1)
	writeLocation(w, p.At)
	w.WriteFloat64(p.CurHP)
	w.WriteFloat64(p.CurMP)
	w.WriteInt32(p.SP)
	w.WriteInt64(p.Exp)
	w.WriteInt32(p.Level)
	w.WriteInt32(p.Karma)
	w.WriteInt32(p.PKKills)
	w.WriteInt32(p.INT)
	w.WriteInt32(p.STR)
	w.WriteInt32(p.CON)
	w.WriteInt32(p.MEN)
	w.WriteInt32(p.DEX)
	w.WriteInt32(p.WIT)
	for range charSelectedReservedStats {
		w.WriteInt32(0)
	}
	w.WriteInt32(0) // reserved
	w.WriteInt32(0) // reserved
	w.WriteInt32(p.GameTime)
	w.WriteInt32(0) // reserved
	w.WriteInt32(p.ClassID)
	for range 4 {
		w.WriteInt32(0) // reserved
	}
}

// DecodeCharSelected parses a CharSelected payload.
func DecodeCharSelected(payload []byte) (CharSelected, error) {
	r := newReader("CharSelected", opcode.GameServerCharSelected, payload)
	p := CharSelected{Name: r.ReadString(), ObjectID: r.ReadInt32(), Title: r.ReadString(), SessionID: r.ReadInt32(), ClanID: r.ReadInt32()}
	r.fixed(0)
	p.Sex, p.Race, p.ClassID = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	r.fixed(1)
	p.At = r.location()
	p.CurHP, p.CurMP = r.ReadFloat64(), r.ReadFloat64()
	p.SP = r.ReadInt32()
	p.Exp = r.ReadInt64()
	p.Level, p.Karma, p.PKKills = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	p.INT, p.STR, p.CON = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	p.MEN, p.DEX, p.WIT = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	for range charSelectedReservedStats + 2 {
		r.fixed(0)
	}
	p.GameTime = r.ReadInt32()
	r.fixed(0)
	r.fixed(p.ClassID)
	for range 4 {
		r.fixed(0)
	}
	return decoded(&r, p)
}
