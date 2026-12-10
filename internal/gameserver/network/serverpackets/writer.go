package serverpackets

import (
	"sync"

	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	packetWriterCapacity = 256
	// maxPacketWriterCapacity keeps routine variable-length packets pooled while
	// preventing outliers from pinning buffers near the uint16 frame-size limit.
	maxPacketWriterCapacity = 8 * 1024
)

var packetWriterPool = sync.Pool{
	New: func() any {
		return wire.NewFrameWriter(packetWriterCapacity)
	},
}

// newWriter returns an empty pooled frame writer, for a layout encoder that
// writes the opcode itself.
func newWriter() *wire.Writer {
	w := packetWriterPool.Get().(*wire.Writer)
	w.ResetFrame(packetWriterCapacity)
	return w
}

// newFrameWriter returns a pooled frame writer that starts with opcode.
func newFrameWriter(opcode byte) *wire.Writer {
	w := newWriter()
	w.WriteUint8(opcode)
	return w
}

func poolable(w *wire.Writer) bool {
	return w.Cap() <= maxPacketWriterCapacity
}

func releaseFrameWriter(w *wire.Writer) {
	if !poolable(w) {
		return
	}
	packetWriterPool.Put(w)
}

// CopyFrame returns an independently owned pooled copy of frame for a session
// that encrypts its outgoing bytes in place. It returns an error instead when
// frame is invalid or does not contain a complete header.
func CopyFrame(frame wire.Frame) (wire.Frame, error) {
	return wire.CopyFrame(frame)
}
