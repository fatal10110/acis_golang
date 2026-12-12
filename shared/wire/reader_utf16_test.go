package wire

import (
	"errors"
	"slices"
	"testing"
)

func TestReadUTF16KeepsUnpairedSurrogates(t *testing.T) {
	for _, units := range [][]uint16{nil, {'a'}, {'a', 0xd83d}, {0xde00, 'b'}, {0xd83d, 0xde00}} {
		var w Writer
		w.WriteUTF16(units)
		r := NewReader(w.Bytes())
		if got := r.ReadUTF16(); !slices.Equal(got, units) || (units == nil) != (got == nil) {
			t.Errorf("ReadUTF16() = %#v, want %#v", got, units)
		}
		if r.Err() != nil || r.Remaining() != 0 {
			t.Errorf("after %#v: err %v, %d bytes left", units, r.Err(), r.Remaining())
		}
	}
}

func TestReadUTF16Bounds(t *testing.T) {
	r := NewReader([]byte{'a', 0})
	if got := r.ReadUTF16(); got != nil || !errors.Is(r.Err(), ErrShortPacket) {
		t.Errorf("unterminated: %v, %v", got, r.Err())
	}
	var w Writer
	w.WriteUTF16(slices.Repeat([]uint16{'a'}, MaxStringUnits+1))
	r = NewReader(w.Bytes())
	if got := r.ReadUTF16(); got != nil || !errors.Is(r.Err(), ErrStringTooLong) {
		t.Errorf("too long: %d units, %v", len(got), r.Err())
	}
}
