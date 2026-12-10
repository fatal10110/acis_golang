package wire

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
)

// cutReader hands out its stream in the chunks given, failing with a read
// deadline between chunks, the way a net.Conn read past its deadline fails
// while the rest of a frame is still in flight.
type cutReader struct {
	chunks [][]byte
	cut    bool // the next Read fails with the deadline
}

func (r *cutReader) Read(p []byte) (int, error) {
	if r.cut {
		r.cut = false
		return 0, os.ErrDeadlineExceeded
	}
	if len(r.chunks) == 0 {
		return 0, errors.New("stream drained")
	}
	n := copy(p, r.chunks[0])
	if r.chunks[0] = r.chunks[0][n:]; len(r.chunks[0]) == 0 {
		r.chunks = r.chunks[1:]
		r.cut = true
	}
	return n, nil
}

// cutStream returns a reader of stream that hits a read deadline after cut
// bytes and then delivers the rest.
func cutStream(stream []byte, cut int) *cutReader {
	return &cutReader{chunks: [][]byte{bytes.Clone(stream[:cut]), bytes.Clone(stream[cut:])}}
}

// TestResumableFrameReaderResumesAfterDeadline cuts a two-frame stream at
// every offset: the read the deadline interrupts fails with it, and the next
// ReadFrame resumes the frame where it stopped instead of reading a header
// out of its middle.
func TestResumableFrameReaderResumesAfterDeadline(t *testing.T) {
	first := []byte{0x03, 0x10, 0x20, 0x30, 0x40, 0x50}
	second := []byte{0x04, 0xaa, 0xbb}
	all := append(mustFrameBytes(first), mustFrameBytes(second)...)
	for cut := 1; cut < len(all); cut++ {
		frames := NewResumableFrameReader(cutStream(all, cut))
		var got [][]byte
		for len(got) < 2 {
			payload, err := frames.ReadFrame()
			if errors.Is(err, os.ErrDeadlineExceeded) {
				continue
			}
			if err != nil {
				t.Fatalf("cut at %d: frame %d: %v", cut, len(got), err)
			}
			got = append(got, bytes.Clone(payload))
		}
		if !bytes.Equal(got[0], first) || !bytes.Equal(got[1], second) {
			t.Fatalf("cut at %d: frames %x, %x; want %x, %x", cut, got[0], got[1], first, second)
		}
	}
}

// TestFrameReaderDoesNotResume pins that only the resumable reader keeps a
// partly read frame: after a failed read, a plain FrameReader takes the next
// bytes of the stream as a new header.
func TestFrameReaderDoesNotResume(t *testing.T) {
	// The payload itself reads as a 3-byte frame carrying 0x2a.
	stream := mustFrameBytes([]byte{0x03, 0x00, 0x2a})
	for _, tt := range []struct {
		name string
		cut  int
		want []byte
	}{
		{"cut after the header", FrameHeaderSize, []byte{0x2a}},
		// One header byte is dropped, so the next header is {0x00, 0x03}.
		{"cut inside the header", 1, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			frames := NewFrameReader(cutStream(stream, tt.cut))
			if _, err := frames.ReadFrame(); !errors.Is(err, os.ErrDeadlineExceeded) {
				t.Fatalf("first ReadFrame() error = %v, want the deadline", err)
			}
			payload, err := frames.ReadFrame()
			if tt.want == nil {
				if err == nil {
					t.Fatalf("second ReadFrame() = %x, want an error", payload)
				}
				return
			}
			if err != nil || !bytes.Equal(payload, tt.want) {
				t.Fatalf("second ReadFrame() = %x, %v; want %x", payload, err, tt.want)
			}
		})
	}
}

// TestFrameReaderReadsOnAfterShortHeader: a header shorter than itself is
// consumed with its error, and the frame after it reads whole.
func TestFrameReaderReadsOnAfterShortHeader(t *testing.T) {
	stream := []byte{0x01, 0x00, 0x03, 0x00, 0x07}
	for name, frames := range map[string]*FrameReader{
		"plain":     NewFrameReader(bytes.NewReader(stream)),
		"resumable": NewResumableFrameReader(bytes.NewReader(stream)),
	} {
		if _, err := frames.ReadFrame(); !errors.Is(err, ErrFrameTooShort) {
			t.Fatalf("%s: first ReadFrame() error = %v, want ErrFrameTooShort", name, err)
		}
		payload, err := frames.ReadFrame()
		if err != nil || !bytes.Equal(payload, []byte{0x07}) {
			t.Fatalf("%s: second ReadFrame() = %x, %v; want 07", name, payload, err)
		}
	}
}

// TestReadFrameLeavesTheRestUnread pins that the one-shot ReadFrame takes
// exactly one frame off r, so the next read starts at the next frame.
func TestReadFrameLeavesTheRestUnread(t *testing.T) {
	r := bytes.NewReader(append(mustFrameBytes([]byte{1, 2}), mustFrameBytes([]byte{3})...))
	for _, want := range [][]byte{{1, 2}, {3}} {
		payload, err := ReadFrame(r)
		if err != nil || !bytes.Equal(payload, want) {
			t.Fatalf("ReadFrame() = %x, %v; want %x", payload, err, want)
		}
	}
	if _, err := ReadFrame(r); !errors.Is(err, io.EOF) {
		t.Fatalf("ReadFrame() at end error = %v, want EOF", err)
	}
}
