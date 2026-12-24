//go:build !race

package network

import (
	"net"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/wire"
	"github.com/rs/zerolog"
)

// batchSink takes every write and signals written each time perBatch more
// frames went through.
type batchSink struct {
	net.Conn
	perBatch, seen int
	written        chan struct{}
}

func (c *batchSink) Write(p []byte) (int, error) {
	if c.seen++; c.seen == c.perBatch {
		c.seen = 0
		c.written <- struct{}{}
	}
	return len(p), nil
}

func (c *batchSink) SetWriteDeadline(time.Time) error { return nil }

// In steady state a connection queues and writes batches of several chunks
// without allocating.
func TestConnSteadyBatchesDoNotAllocate(t *testing.T) {
	const frames = 3*queueChunkFrames + 1
	server, client := net.Pipe()
	defer client.Close()
	sink := &batchSink{Conn: server, perBatch: frames, written: make(chan struct{})}
	c := newConnDelay(sink, zerolog.Nop(), testRejects(), 0)
	defer c.Close()
	raw, err := wire.FrameBytes([]byte{0x01, 0x02, 0x03})
	if err != nil {
		t.Fatal(err)
	}
	batch := func() {
		for range frames {
			c.SendFrame(wire.OwnedFrame(raw, nil, nil))
		}
		<-sink.written
	}
	for range 10 {
		batch()
	}
	if allocs := testing.AllocsPerRun(500, batch); allocs != 0 {
		t.Fatalf("a batch of %d frames allocates %v times, want 0", frames, allocs)
	}
}
