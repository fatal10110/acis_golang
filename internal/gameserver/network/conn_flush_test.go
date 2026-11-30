package network

import (
	"bytes"
	"encoding/binary"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/wire"
	gamecipher "github.com/fatal10110/acis_golang/internal/gameserver/network/cipher"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/rs/zerolog"
)

// holdForever is a flush window no test outlives: frames leave only through
// an early flush (sendLast, Close, flushBytes, flushQueued).
const holdForever = time.Hour

// flushCountConn counts the writer's flushes. writeBatch sets one write
// deadline per vectored write, so the deadline count is the write count even
// where net.Pipe splits the vector into one Write per frame.
type flushCountConn struct {
	net.Conn
	flushes atomic.Int64
}

func (c *flushCountConn) SetWriteDeadline(deadline time.Time) error {
	c.flushes.Add(1)
	return c.Conn.SetWriteDeadline(deadline)
}

func newFlushCountConn(t testing.TB, delay time.Duration) (*Conn, *flushCountConn, net.Conn) {
	t.Helper()
	server, client := net.Pipe()
	counted := &flushCountConn{Conn: server}
	c := newConnDelay(counted, zerolog.Nop(), testRejects(), delay)
	t.Cleanup(func() {
		_ = client.Close()
		_ = c.Close()
	})
	return c, counted, client
}

// readSequence reads n frames from client and fails unless they carry
// sequences first, first+1, ... in that order.
func readSequence(t *testing.T, client net.Conn, first, n int) {
	t.Helper()
	for i := first; i < first+n; i++ {
		payload, err := testsupport.ReadFrame(client)
		if err != nil {
			t.Fatalf("read frame %d: %v", i, err)
		}
		if got := binary.LittleEndian.Uint32(payload); got != uint32(i) {
			t.Fatalf("frame %d arrived as sequence %d", i, got)
		}
	}
}

func wantFlushes(t *testing.T, counted *flushCountConn, want int64) {
	t.Helper()
	if got := counted.flushes.Load(); got != want {
		t.Fatalf("writer flushed %d times, want %d", got, want)
	}
}

// Frames queued back to back inside the flush window leave in one vectored
// write, in queue order.
func TestConnHoldsBackToBackFramesForOneWrite(t *testing.T) {
	c, counted, client := newFlushCountConn(t, holdForever)
	var released atomic.Int64
	const frames = 40
	for i := range frames {
		if !sendWithin(t, c, countedFrame(t, 64, uint32(i), &released)) {
			t.Fatalf("frame %d rejected", i)
		}
	}
	c.flushQueued()
	readSequence(t, client, 0, frames)
	wantFlushes(t, counted, 1)

	// The next burst gets a window of its own.
	for i := frames; i < 2*frames; i++ {
		if !sendWithin(t, c, countedFrame(t, 64, uint32(i), &released)) {
			t.Fatalf("frame %d rejected", i)
		}
	}
	c.flushQueued()
	readSequence(t, client, frames, frames)
	wantFlushes(t, counted, 2)
}

// A backlog reaching flushBytes is written without waiting out the window.
func TestConnFlushesEarlyAtFlushBytes(t *testing.T) {
	c, counted, client := newFlushCountConn(t, holdForever)
	var released atomic.Int64
	const size = 1024
	frames := flushBytes / size
	for i := range frames {
		if !sendWithin(t, c, countedFrame(t, size, uint32(i), &released)) {
			t.Fatalf("frame %d rejected", i)
		}
	}
	readSequence(t, client, 0, frames)
	wantFlushes(t, counted, 1)
}

// The window ends on its own: held frames arrive with no flush request.
func TestConnFlushWindowExpires(t *testing.T) {
	c, _, client := newFlushCountConn(t, flushDelay)
	var released atomic.Int64
	for i := range 3 {
		if !sendWithin(t, c, countedFrame(t, 64, uint32(i), &released)) {
			t.Fatalf("frame %d rejected", i)
		}
	}
	readSequence(t, client, 0, 3)
}

// sendLast and Close flush at once: the final frame and everything held
// ahead of it go out together, then the connection closes.
func TestConnLastFrameAndCloseSkipFlushWindow(t *testing.T) {
	for _, tc := range []struct {
		name string
		end  func(c *Conn, released *atomic.Int64) bool
	}{
		{"sendLast", func(c *Conn, released *atomic.Int64) bool {
			return c.sendLast(countedFrame(t, 64, 5, released))
		}},
		{"Close", func(*Conn, *atomic.Int64) bool { return false }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, counted, client := newFlushCountConn(t, holdForever)
			var released atomic.Int64
			for i := range 5 {
				if !sendWithin(t, c, countedFrame(t, 64, uint32(i), &released)) {
					t.Fatalf("frame %d rejected", i)
				}
			}
			frames := 5
			if tc.end(c, &released) {
				frames++
			}
			closed := make(chan error, 1)
			go func() { closed <- c.Close() }()
			readSequence(t, client, 0, frames)
			if _, err := testsupport.ReadFrame(client); err == nil {
				t.Fatal("read past the flushed frames succeeded, want connection closed")
			}
			if err := <-closed; err != nil {
				t.Fatalf("Close: %v", err)
			}
			wantFlushes(t, counted, 1)
			if got := released.Load(); got != int64(frames) {
				t.Fatalf("released %d frames, want %d", got, frames)
			}
		})
	}
}

// A reply queued while a request was handled leaves as soon as the reading
// goroutine waits for the next request, not after the flush window.
func TestSessionReadWaitFlushesReplies(t *testing.T) {
	c, counted, client := newFlushCountConn(t, holdForever)
	cipher, err := gamecipher.NewCipher(make([]byte, gamecipher.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	session := NewSession(c, cipher)
	if !session.SendFrame(serverpackets.FrameActionFailed()) {
		t.Fatal("SendFrame rejected")
	}
	readErr := make(chan error, 1)
	go func() {
		_, err := session.ReadFrame()
		readErr <- err
	}()
	payload, err := testsupport.ReadFrame(client)
	if err != nil {
		t.Fatalf("read reply: %v", err)
	}
	reply := serverpackets.FrameActionFailed()
	want := bytes.Clone(reply.Bytes()[wire.FrameHeaderSize:])
	reply.Release()
	if !bytes.Equal(payload, want) {
		t.Fatalf("reply = % x, want % x", payload, want)
	}
	wantFlushes(t, counted, 1)
	_ = client.Close()
	if err := <-readErr; err == nil {
		t.Fatal("ReadFrame on a closed peer succeeded")
	}
}

// Held frames are each recipient's own copy: changing the source or one
// recipient's copy while both are held leaves the other's bytes intact.
func TestConnHeldBroadcastCopiesStayIndependent(t *testing.T) {
	a, _, clientA := newFlushCountConn(t, holdForever)
	b, _, clientB := newFlushCountConn(t, holdForever)
	payload := []byte{0x25, 1, 2, 3, 4, 5, 6, 7}
	raw, err := wire.FrameBytes(payload)
	if err != nil {
		t.Fatal(err)
	}
	source := wire.OwnedFrame(raw, nil, nil)
	copyA, err := serverpackets.CopyFrame(source)
	if err != nil {
		t.Fatal(err)
	}
	copyB, err := serverpackets.CopyFrame(source)
	if err != nil {
		t.Fatal(err)
	}
	heldA := copyA.Bytes()
	if !a.SendFrame(copyA) || !b.SendFrame(copyB) {
		t.Fatal("SendFrame rejected a copy")
	}
	source.Bytes()[wire.FrameHeaderSize+1] ^= 0xff
	heldA[wire.FrameHeaderSize+2] ^= 0xff
	source.Release()
	b.flushQueued()
	got, err := testsupport.ReadFrame(clientB)
	if err != nil {
		t.Fatalf("read B: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("B read % x, want % x", got, payload)
	}
	a.flushQueued()
	got, err = testsupport.ReadFrame(clientA)
	if err != nil {
		t.Fatalf("read A: %v", err)
	}
	if bytes.Equal(got, payload) || got[2] != payload[2]^0xff {
		t.Fatalf("A read % x, want its own copy's change", got)
	}
}

// BenchmarkConnBackToBackFlushes reports how many vectored writes a burst
// of frames queued back to back costs with the production flush window.
func BenchmarkConnBackToBackFlushes(b *testing.B) {
	c, counted, client := newFlushCountConn(b, flushDelay)
	const burst = 16
	frame := func(seq uint32) wire.Frame {
		payload := make([]byte, 60)
		binary.LittleEndian.PutUint32(payload, seq)
		raw, err := wire.FrameBytes(payload)
		if err != nil {
			b.Fatal(err)
		}
		return wire.OwnedFrame(raw, nil, nil)
	}
	b.ResetTimer()
	for range b.N {
		for i := range burst {
			if !c.SendFrame(frame(uint32(i))) {
				b.Fatal("SendFrame rejected")
			}
		}
		for i := range burst {
			if _, err := testsupport.ReadFrame(client); err != nil {
				b.Fatalf("read frame %d: %v", i, err)
			}
		}
	}
	b.ReportMetric(float64(counted.flushes.Load())/float64(b.N*burst), "writes/frame")
}
