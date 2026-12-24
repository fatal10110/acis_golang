package network

import (
	"encoding/binary"
	"sync/atomic"
	"testing"

	"github.com/fatal10110/acis_golang/shared/wire"
)

// Frames come out in the order they were pushed at and around every chunk
// boundary, are each released once, and leave no trace in a recycled chunk.
func TestFrameQueueKeepsOrderAcrossChunks(t *testing.T) {
	for _, frames := range []int{0, 1, queueChunkFrames - 1, queueChunkFrames, queueChunkFrames + 1, 3*queueChunkFrames + 1} {
		var q frameQueue
		released := make([]atomic.Int32, frames)
		wireBytes := 0
		for i := range frames {
			frame := burstFrame(uint32(i), &released[i])
			wireBytes += len(frame.Bytes())
			q.push(frame, byte(i))
		}
		batch := q.take()
		if q != (frameQueue{}) {
			t.Fatalf("%d frames: queue not empty after take", frames)
		}
		vector, total := batch.appendTo(nil)
		if batch.n != frames || len(vector) != frames || total.frames != frames || total.wire != wireBytes {
			t.Fatalf("%d frames: n=%d vector=%d total=%+v, want %d wire bytes", frames, batch.n, len(vector), total, wireBytes)
		}
		for i, payload := range vector {
			if got := binary.LittleEndian.Uint32(payload[wire.FrameHeaderSize+1:]); got != uint32(i) {
				t.Fatalf("%d frames: slot %d holds frame %d", frames, i, got)
			}
		}
		for op, count := range batch.opcodeCounts() {
			if want := min(1, max(0, frames-op)); count != want {
				t.Fatalf("%d frames: opcode %d counted %d times, want %d", frames, op, count, want)
			}
		}
		batch.release()
		if batch != (frameQueue{}) {
			t.Fatalf("%d frames: queue not empty after release", frames)
		}
		wantReleasedOnce(t, released)
		for range frames/queueChunkFrames + 1 {
			chunk := chunkPool.Get().(*queueChunk)
			if chunk.n != 0 || chunk.next != nil {
				t.Fatalf("%d frames: pooled chunk still in use: n=%d", frames, chunk.n)
			}
			for i := range chunk.frames {
				if chunk.frames[i].Bytes() != nil {
					t.Fatalf("%d frames: pooled chunk still holds frame %d", frames, i)
				}
			}
		}
	}
}
