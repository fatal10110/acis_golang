package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ExColosseumFenceInfo shows a fence: the object id it is shown under, its
// type (1 corner columns only, 2 columns joined by fences), position and
// size.
type ExColosseumFenceInfo struct {
	ObjectID     int32
	Type         int32
	X, Y, Z      int32
	SizeX, SizeY int32
}

// EncodeExColosseumFenceInfo writes an ExColosseumFenceInfo payload.
func EncodeExColosseumFenceInfo(w *wire.Writer, p ExColosseumFenceInfo) {
	writeExtended(w, opcode.GameServerExColosseumFenceInfo)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.Type)
	w.WriteInt32(p.X)
	w.WriteInt32(p.Y)
	w.WriteInt32(p.Z)
	w.WriteInt32(p.SizeX)
	w.WriteInt32(p.SizeY)
}

// DecodeExColosseumFenceInfo parses an ExColosseumFenceInfo payload.
func DecodeExColosseumFenceInfo(payload []byte) (ExColosseumFenceInfo, error) {
	r := newExtendedReader("ExColosseumFenceInfo", opcode.GameServerExColosseumFenceInfo, payload)
	return decoded(&r, ExColosseumFenceInfo{
		ObjectID: r.ReadInt32(),
		Type:     r.ReadInt32(),
		X:        r.ReadInt32(),
		Y:        r.ReadInt32(),
		Z:        r.ReadInt32(),
		SizeX:    r.ReadInt32(),
		SizeY:    r.ReadInt32(),
	})
}
