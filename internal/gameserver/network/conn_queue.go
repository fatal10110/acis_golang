package network

import (
	"net"
	"sync"

	"github.com/fatal10110/acis_golang/shared/wire"
)

// queueChunkFrames is how many frames one queueChunk holds. A typical batch
// fits one chunk, which takes a 2 KiB allocation.
const queueChunkFrames = 32

// pooledVectorCap is the largest write vector returned to vectorPool; a
// larger one, grown by a rare huge burst, is left to the collector.
const pooledVectorCap = 1024

// queueChunk is a fixed run of queued frames, linked to the next one.
type queueChunk struct {
	frames [queueChunkFrames]wire.Frame
	// ops is the cleartext opcode of each frame, which the backlog abort log
	// reports; the frame itself may already be encrypted.
	ops  [queueChunkFrames]byte
	n    int
	next *queueChunk
}

// chunkPool and vectorPool are shared by every connection, so a connection
// holds queue memory only for frames it has not written yet: a burst's chunks
// serve the other connections once it drains, and the collector frees those
// nobody needs. A chunk in chunkPool is empty and unlinked.
var (
	chunkPool  = sync.Pool{New: func() any { return new(queueChunk) }}
	vectorPool = sync.Pool{New: func() any { return new(net.Buffers) }}
)

// frameQueue is a FIFO of outbound frames in pooled chunks. The zero value is
// empty. It is not safe for concurrent use, and must not be copied except to
// hand the whole queue over.
type frameQueue struct {
	head, tail *queueChunk
	n          int
}

// push appends frame, whose cleartext opcode is op.
func (q *frameQueue) push(frame wire.Frame, op byte) {
	if q.tail == nil || q.tail.n == queueChunkFrames {
		chunk := chunkPool.Get().(*queueChunk)
		if q.tail == nil {
			q.head = chunk
		} else {
			q.tail.next = chunk
		}
		q.tail = chunk
	}
	t := q.tail
	t.frames[t.n], t.ops[t.n] = frame, op
	t.n++
	q.n++
}

// take empties q and returns what it held.
func (q *frameQueue) take() frameQueue {
	taken := *q
	*q = frameQueue{}
	return taken
}

// release releases every frame and gives the chunks back, leaving q empty.
func (q *frameQueue) release() {
	batch := q.take()
	for chunk := batch.head; chunk != nil; {
		for _, frame := range chunk.frames[:chunk.n] {
			frame.Release()
		}
		next := chunk.next
		clear(chunk.frames[:chunk.n]) // a pooled chunk must not pin released buffers
		chunk.n, chunk.next = 0, nil
		chunkPool.Put(chunk)
		chunk = next
	}
}

// appendTo appends each frame's bytes to vector in order and returns it with
// the frames' totals.
func (q *frameQueue) appendTo(vector net.Buffers) (net.Buffers, backlog) {
	var total backlog
	for chunk := q.head; chunk != nil; chunk = chunk.next {
		for _, frame := range chunk.frames[:chunk.n] {
			vector = append(vector, frame.Bytes())
			total.add(frame)
		}
	}
	return vector, total
}

// opcodeCounts is how many queued frames carry each cleartext opcode.
func (q *frameQueue) opcodeCounts() (counts [256]int) {
	for chunk := q.head; chunk != nil; chunk = chunk.next {
		for _, op := range chunk.ops[:chunk.n] {
			counts[op]++
		}
	}
	return counts
}

// recycleVector gives a written vector back to vectorPool without the frame
// bytes it points to.
func recycleVector(vector *net.Buffers) {
	if cap(*vector) > pooledVectorCap {
		return
	}
	clear(*vector)
	*vector = (*vector)[:0]
	vectorPool.Put(vector)
}
