package serverpackets

import (
	"fmt"
	"math"

	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// reader reads one packet. A read past the end returns zero, so a decoder
// reads all its fields and then calls end once.
type reader struct {
	*wire.Reader
	packet string
	// invalid is the first value the layout does not allow.
	invalid error
}

// newReader starts reading the payload of packet, whose opcode byte must be
// op.
func newReader(packet string, op byte, payload []byte) reader {
	r := reader{Reader: wire.NewReader(payload), packet: packet}
	if got := r.ReadUint8(); r.Err() == nil && got != op {
		r.fail("opcode %#02x, want %#02x", got, op)
	}
	return r
}

// newExtendedReader starts reading the payload of an extended packet: the
// extended opcode byte, then the little-endian sub-opcode sub.
func newExtendedReader(packet string, sub uint16, payload []byte) reader {
	r := reader{Reader: wire.NewReader(payload), packet: packet}
	if got := r.ReadUint8(); r.Err() == nil && got != opcode.GameServerExtended {
		r.fail("opcode %#02x, want %#02x", got, opcode.GameServerExtended)
	}
	if got := r.ReadUint16(); r.Err() == nil && got != sub {
		r.fail("sub-opcode %#04x, want %#04x", got, sub)
	}
	return r
}

func (r *reader) fail(format string, args ...any) {
	if r.invalid == nil {
		r.invalid = fmt.Errorf(format, args...)
	}
}

// fixed reads an int32 the layout always sets to want.
func (r *reader) fixed(want int32) {
	if got := r.ReadInt32(); r.Err() == nil && got != want {
		r.fail("fixed field holds %d, want %d", got, want)
	}
}

// fixedByte reads one byte the layout always sets to want.
func (r *reader) fixedByte(want uint8) {
	if got := r.ReadUint8(); r.Err() == nil && got != want {
		r.fail("fixed byte holds %d, want %d", got, want)
	}
}

// fixed16 reads a uint16 the layout always sets to want.
func (r *reader) fixed16(want uint16) {
	if got := r.ReadUint16(); r.Err() == nil && got != want {
		r.fail("fixed field holds %d, want %d", got, want)
	}
}

// fixedFloat reads a float64 the layout always sets to want, compared bit
// for bit.
func (r *reader) fixedFloat(want float64) {
	if got := r.ReadFloat64(); r.Err() == nil && math.Float64bits(got) != math.Float64bits(want) {
		r.fail("fixed field holds %v, want %v", got, want)
	}
}

// flag reads a boolean carried as an int32.
func (r *reader) flag() bool {
	v := r.ReadInt32()
	if v != 0 && v != 1 {
		r.fail("flag holds %d, want 0 or 1", v)
	}
	return v == 1
}

// flag16 reads a boolean carried as a uint16.
func (r *reader) flag16() bool {
	v := r.ReadUint16()
	if v > 1 {
		r.fail("flag holds %d, want 0 or 1", v)
	}
	return v == 1
}

// byteFlag reads a boolean carried as one byte.
func (r *reader) byteFlag() bool {
	v := r.ReadUint8()
	if v > 1 {
		r.fail("byte flag holds %d, want 0 or 1", v)
	}
	return v == 1
}

// fixedString reads a string the layout always leaves empty.
func (r *reader) fixedString() {
	if got := r.ReadString(); r.Err() == nil && got != "" {
		r.fail("fixed text holds %q, want none", got)
	}
}

// count reads an int32 count of rows taking at least rowSize bytes each. A
// count the rest of the payload cannot hold is refused, so a decoder never
// sizes a list from the count alone.
func (r *reader) count(rowSize int) int {
	n := r.ReadInt32()
	if r.Err() != nil {
		return 0
	}
	if n < 0 || int(n) > r.Remaining()/rowSize {
		r.fail("count %d does not fit the %d bytes left", n, r.Remaining())
		return 0
	}
	return int(n)
}

// count16 reads a uint16 count of rows taking at least rowSize bytes each,
// refused like count.
func (r *reader) count16(rowSize int) int {
	n := int(r.ReadUint16())
	if r.Err() != nil {
		return 0
	}
	if n > r.Remaining()/rowSize {
		r.fail("count %d does not fit the %d bytes left", n, r.Remaining())
		return 0
	}
	return n
}

// count8 reads a uint8 count of rows taking at least rowSize bytes each,
// refused like count.
func (r *reader) count8(rowSize int) int {
	n := int(r.ReadUint8())
	if r.Err() != nil {
		return 0
	}
	if n > r.Remaining()/rowSize {
		r.fail("count %d does not fit the %d bytes left", n, r.Remaining())
		return 0
	}
	return n
}

func (r *reader) location() location.Location {
	return location.Location{X: int(r.ReadInt32()), Y: int(r.ReadInt32()), Z: int(r.ReadInt32())}
}

// rows reads an int32 count and that many rows of at least rowSize bytes
// each; no rows read as nil.
func rows[T any](r *reader, rowSize int, row func() T) []T {
	n := r.count(rowSize)
	if n == 0 {
		return nil
	}
	list := make([]T, n)
	for i := range list {
		list[i] = row()
	}
	return list
}

// rows16 is rows after a uint16 count.
func rows16[T any](r *reader, rowSize int, row func() T) []T {
	n := r.count16(rowSize)
	if n == 0 {
		return nil
	}
	list := make([]T, n)
	for i := range list {
		list[i] = row()
	}
	return list
}

// data reads an int32 byte count and that many bytes; none read as nil.
func (r *reader) data() []byte {
	n := r.count(1)
	if n == 0 {
		return nil
	}
	return r.ReadBytes(n)
}

// end reports why the payload is not exactly one packet, or nil.
func (r *reader) end() error {
	switch {
	case r.invalid != nil:
		return fmt.Errorf("serverpackets: %s: %w", r.packet, r.invalid)
	case r.Err() != nil:
		return fmt.Errorf("serverpackets: %s: %w", r.packet, r.Err())
	case r.Remaining() != 0:
		return fmt.Errorf("serverpackets: %s: %d bytes after the packet", r.packet, r.Remaining())
	}
	return nil
}

// decoded returns p, or the zero packet and the reason r's payload is not one.
func decoded[T any](r *reader, p T) (T, error) {
	if err := r.end(); err != nil {
		var zero T
		return zero, err
	}
	return p, nil
}

// decodeBare decodes a packet that is its opcode alone.
func decodeBare(packet string, op byte, payload []byte) error {
	r := newReader(packet, op, payload)
	return r.end()
}

// decodeBareExtended decodes an extended packet that is its sub-opcode
// alone.
func decodeBareExtended(packet string, sub uint16, payload []byte) error {
	r := newExtendedReader(packet, sub, payload)
	return r.end()
}

// decodeObjectID decodes a packet whose only field is an object id.
func decodeObjectID(packet string, op byte, payload []byte) (int32, error) {
	r := newReader(packet, op, payload)
	return decoded(&r, r.ReadInt32())
}

func encodeObjectID(w *wire.Writer, op byte, objectID int32) {
	w.WriteUint8(op)
	w.WriteInt32(objectID)
}

func writeLocation(w *wire.Writer, at location.Location) {
	w.WriteInt32(int32(at.X))
	w.WriteInt32(int32(at.Y))
	w.WriteInt32(int32(at.Z))
}

// writeByteFlag writes a boolean as one byte.
func writeByteFlag(w *wire.Writer, v bool) {
	var b uint8
	if v {
		b = 1
	}
	w.WriteUint8(b)
}

// writeFlag writes a boolean as an int32.
func writeFlag(w *wire.Writer, v bool) {
	w.WriteInt32(int32(wire.BoolByte(v)))
}

func writeExtended(w *wire.Writer, sub uint16) {
	w.WriteUint8(opcode.GameServerExtended)
	w.WriteUint16(sub)
}
