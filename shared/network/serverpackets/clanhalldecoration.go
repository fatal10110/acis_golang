package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ClanHallDecoration is the decoration level each rented function shows
// inside a clan hall; 0 shows none. The wire also has a slot for the
// statue, the crystal, the hangings and the flag, which no function fills
// and which stay 0.
type ClanHallDecoration struct {
	HallID       int32
	RestoreHP    uint8
	RestoreMP    uint8
	RestoreExp   uint8
	Teleport     uint8
	Curtains     uint8
	SupportMagic uint8
	Fixtures     uint8
	CreateItem   uint8
}

// EncodeClanHallDecoration writes a ClanHallDecoration payload.
func EncodeClanHallDecoration(w *wire.Writer, p ClanHallDecoration) {
	w.WriteUint8(opcode.GameServerClanHallDecoration)
	w.WriteInt32(p.HallID)
	w.WriteUint8(p.RestoreHP)
	w.WriteUint8(p.RestoreMP)
	w.WriteUint8(0)
	w.WriteUint8(p.RestoreExp)
	w.WriteUint8(p.Teleport)
	w.WriteUint8(0)
	w.WriteUint8(p.Curtains)
	w.WriteUint8(0)
	w.WriteUint8(p.SupportMagic)
	w.WriteUint8(0)
	w.WriteUint8(p.Fixtures)
	w.WriteUint8(p.CreateItem)
}

// DecodeClanHallDecoration parses a ClanHallDecoration payload.
func DecodeClanHallDecoration(payload []byte) (ClanHallDecoration, error) {
	r := newReader("ClanHallDecoration", opcode.GameServerClanHallDecoration, payload)
	p := ClanHallDecoration{HallID: r.ReadInt32()}
	p.RestoreHP = r.ReadUint8()
	p.RestoreMP = r.ReadUint8()
	r.fixedByte(0)
	p.RestoreExp = r.ReadUint8()
	p.Teleport = r.ReadUint8()
	r.fixedByte(0)
	p.Curtains = r.ReadUint8()
	r.fixedByte(0)
	p.SupportMagic = r.ReadUint8()
	r.fixedByte(0)
	p.Fixtures = r.ReadUint8()
	p.CreateItem = r.ReadUint8()
	return decoded(&r, p)
}
