package serverpackets

import (
	"fmt"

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

// zeros reads n bytes the layout always leaves zero.
func (r *reader) zeros(n int) {
	for _, b := range r.ReadBytes(n) {
		if b != 0 {
			r.fail("reserved bytes are not zero")
			return
		}
	}
}

// byteFlag reads a boolean carried as one byte.
func (r *reader) byteFlag() bool {
	v := r.ReadUint8()
	if v > 1 {
		r.fail("byte flag holds %d, want 0 or 1", v)
	}
	return v == 1
}

// decoded returns p, or the zero packet and the reason r's payload is not
// exactly one packet.
func decoded[T any](r *reader, p T) (T, error) {
	var zero T
	switch {
	case r.invalid != nil:
		return zero, fmt.Errorf("serverpackets: %s: %w", r.packet, r.invalid)
	case r.Err() != nil:
		return zero, fmt.Errorf("serverpackets: %s: %w", r.packet, r.Err())
	case r.Remaining() != 0:
		return zero, fmt.Errorf("serverpackets: %s: %d bytes after the packet", r.packet, r.Remaining())
	}
	return p, nil
}
