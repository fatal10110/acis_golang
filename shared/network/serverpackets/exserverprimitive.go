package serverpackets

import (
	"math"

	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Row types of an ExServerPrimitive.
const (
	primitiveRowPoint = 1
	primitiveRowLine  = 2
)

// The wire sizes of a point row and a line row with an empty label.
const (
	primitivePointMinSize = 31
	primitiveLineMinSize  = primitivePointMinSize + 12
)

// PrimitivePoint is one labelled point of a debug drawing.
type PrimitivePoint struct {
	Name string
	// Color is 0xRRGGBB.
	Color uint32
	// NameColored draws the label in Color too.
	NameColored bool
	X, Y, Z     int32
}

// PrimitiveLine is one labelled segment of a debug drawing, from the point's
// coordinates to X2, Y2, Z2.
type PrimitiveLine struct {
	PrimitivePoint
	X2, Y2, Z2 int32
}

// ExServerPrimitive is one debug drawing anchored at At: the client replaces
// whatever it drew under Name with Points and Lines, written points first.
type ExServerPrimitive struct {
	Name   string
	At     location.Location
	Points []PrimitivePoint
	Lines  []PrimitiveLine
}

// EncodeExServerPrimitive writes an ExServerPrimitive payload.
func EncodeExServerPrimitive(w *wire.Writer, p ExServerPrimitive) {
	writeExtended(w, opcode.GameServerExServerPrimitive)
	w.WriteString(p.Name)
	writeLocation(w, p.At)
	// Display range and angle: unbounded.
	w.WriteInt32(math.MaxInt32)
	w.WriteInt32(math.MaxInt32)
	w.WriteInt32(int32(len(p.Points) + len(p.Lines)))
	for i := range p.Points {
		w.WriteUint8(primitiveRowPoint)
		writePrimitive(w, &p.Points[i])
	}
	for i := range p.Lines {
		l := &p.Lines[i]
		w.WriteUint8(primitiveRowLine)
		writePrimitive(w, &l.PrimitivePoint)
		w.WriteInt32(l.X2)
		w.WriteInt32(l.Y2)
		w.WriteInt32(l.Z2)
	}
}

func writePrimitive(w *wire.Writer, p *PrimitivePoint) {
	w.WriteString(p.Name)
	w.WriteInt32(int32(p.Color >> 16 & 0xff))
	w.WriteInt32(int32(p.Color >> 8 & 0xff))
	w.WriteInt32(int32(p.Color & 0xff))
	writeFlag(w, p.NameColored)
	w.WriteInt32(p.X)
	w.WriteInt32(p.Y)
	w.WriteInt32(p.Z)
}

func (r *reader) colorChannel() uint32 {
	v := r.ReadInt32()
	if v < 0 || v > 0xff {
		r.fail("color channel holds %d", v)
	}
	return uint32(v) & 0xff
}

func (r *reader) primitivePoint() PrimitivePoint {
	return PrimitivePoint{
		Name:        r.ReadString(),
		Color:       r.colorChannel()<<16 | r.colorChannel()<<8 | r.colorChannel(),
		NameColored: r.flag(),
		X:           r.ReadInt32(), Y: r.ReadInt32(), Z: r.ReadInt32(),
	}
}

// DecodeExServerPrimitive parses an ExServerPrimitive payload.
func DecodeExServerPrimitive(payload []byte) (ExServerPrimitive, error) {
	r := newExtendedReader("ExServerPrimitive", opcode.GameServerExServerPrimitive, payload)
	p := ExServerPrimitive{Name: r.ReadString(), At: r.location()}
	r.fixed(math.MaxInt32)
	r.fixed(math.MaxInt32)
	for range r.count(primitivePointMinSize) {
		switch kind := r.ReadUint8(); {
		case kind == primitiveRowPoint && p.Lines == nil:
			p.Points = append(p.Points, r.primitivePoint())
		case kind == primitiveRowLine && r.Remaining() >= primitiveLineMinSize-1:
			p.Lines = append(p.Lines, PrimitiveLine{PrimitivePoint: r.primitivePoint(), X2: r.ReadInt32(), Y2: r.ReadInt32(), Z2: r.ReadInt32()})
		default:
			r.fail("row type %d is out of place or does not fit the %d bytes left", kind, r.Remaining())
		}
		if r.invalid != nil || r.Err() != nil {
			break
		}
	}
	return decoded(&r, p)
}
