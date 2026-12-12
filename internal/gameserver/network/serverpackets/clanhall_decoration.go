package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeClanHallDecoration is the wire opcode for ClanHallDecoration.
const OpcodeClanHallDecoration = opcode.GameServerClanHallDecoration

// ClanHallDecoration is the decoration level each rented function shows
// inside a clan hall; 0 shows none.
type ClanHallDecoration struct {
	HallID       int32
	RestoreHP    int
	RestoreMP    int
	RestoreExp   int
	Teleport     int
	Curtains     int
	SupportMagic int
	Fixtures     int
	CreateItem   int
}

// FrameClanHallDecoration builds the clan hall decoration packet: the hall
// id, then one level byte per decoration slot.
func FrameClanHallDecoration(d ClanHallDecoration) wire.Frame {
	w := newWriter()
	layout.EncodeClanHallDecoration(w, layout.ClanHallDecoration{
		HallID:       d.HallID,
		RestoreHP:    uint8(d.RestoreHP),
		RestoreMP:    uint8(d.RestoreMP),
		RestoreExp:   uint8(d.RestoreExp),
		Teleport:     uint8(d.Teleport),
		Curtains:     uint8(d.Curtains),
		SupportMagic: uint8(d.SupportMagic),
		Fixtures:     uint8(d.Fixtures),
		CreateItem:   uint8(d.CreateItem),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
