package wire

import (
	"bytes"
	"errors"
	"testing"
)

// Compact moves a frame that pins far more than it carries into storage of its
// own and releases the writer, once; the copy does not change when that writer
// is reused.
func TestFrameCompactReleasesOversizedWriter(t *testing.T) {
	w := NewFrameWriter(4096)
	w.WriteUint8(0x0b)
	w.WriteBytes(make([]byte, 32))
	released := 0
	owned := OwnedFrame(w.Frame(), w, func(*Writer) { released++ })
	want := bytes.Clone(owned.Bytes())

	compact := owned.Compact()
	if released != 1 {
		t.Fatalf("writer released %d times by Compact, want 1", released)
	}
	w.ResetFrame(4096)
	w.WriteBytes(bytes.Repeat([]byte{0xff}, 33))
	if !bytes.Equal(compact.Bytes(), want) {
		t.Fatalf("compact bytes = % X, want % X", compact.Bytes(), want)
	}
	if got := compact.Footprint(); got < len(want) || got > 2*len(want) {
		t.Fatalf("compact frame of %d bytes: Footprint = %d", len(want), got)
	}
	compact.Release()
	if released != 1 {
		t.Fatalf("writer released %d times after releasing the copy, want 1", released)
	}
}

// A frame already pinning no more than twice its bytes keeps its storage, and
// an invalid one keeps its error.
func TestFrameCompactKeepsFittingAndInvalidFrames(t *testing.T) {
	w := NewFrameWriter(64)
	w.WriteBytes(make([]byte, 40))
	released := 0
	owned := OwnedFrame(w.Frame(), w, func(*Writer) { released++ })
	kept := owned.Compact()
	if released != 0 || &kept.Bytes()[0] != &owned.Bytes()[0] {
		t.Fatalf("fitting frame was copied (released %d times)", released)
	}
	kept.Release()
	if released != 1 {
		t.Fatalf("writer released %d times, want 1", released)
	}

	cause := errors.New("bad frame")
	if got := InvalidFrame(cause).Compact().Err(); got != cause {
		t.Fatalf("Err after Compact = %v, want %v", got, cause)
	}
}
