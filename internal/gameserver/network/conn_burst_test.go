package network

import (
	"encoding/binary"
	"net"
	"sync/atomic"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	gamecipher "github.com/fatal10110/acis_golang/shared/cipher"
	"github.com/fatal10110/acis_golang/shared/wire"
	"github.com/rs/zerolog"
)

// burstFrame is a SpawnItem-sized frame numbered seq, built in a pooled writer
// that earlier packets grew to 1 KiB, counting its releases in released.
func burstFrame(seq uint32, released *atomic.Int32) wire.Frame {
	w := wire.NewFrameWriter(1024)
	w.WriteUint8(serverpackets.OpcodeSpawnItem)
	w.WriteInt32(int32(seq))
	w.WriteBytes(make([]byte, 28))
	return wire.OwnedFrame(w.Frame(), w, func(*wire.Writer) { released.Add(1) })
}

// wantReleasedOnce fails unless every counter in released is exactly one.
func wantReleasedOnce(t *testing.T, released []atomic.Int32) {
	t.Helper()
	for i := range released {
		if got := released[i].Load(); got != 1 {
			t.Fatalf("frame %d released %d times, want 1", i, got)
		}
	}
}

// A burst of 30000 ground-item frames queued before the peer reads any of them
// is accepted whole and arrives complete and in send order, decrypting in step.
func TestConnDeliversGroundItemBurstInOrder(t *testing.T) {
	const frames = 30_000
	key := make([]byte, gamecipher.KeySize)
	for i := range key {
		key[i] = byte(i*31 + 7)
	}
	serverCipher, err := gamecipher.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	peerCipher, err := gamecipher.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	peerCipher.Encrypt(nil) // arm it, as the client does once VersionCheck arrives
	server, client := net.Pipe()
	defer client.Close()
	c := newConn(server, zerolog.Nop(), testRejects())
	session := NewSession(c, serverCipher)
	session.EnableCrypt()

	released := make([]atomic.Int32, frames)
	for i := range released {
		if !session.SendFrame(burstFrame(uint32(i), &released[i])) {
			t.Fatalf("frame %d of the burst refused", i)
		}
	}
	for i := range frames {
		payload, err := testsupport.ReadFrame(client)
		if err != nil {
			t.Fatalf("read frame %d: %v", i, err)
		}
		peerCipher.Decrypt(payload)
		if got := binary.LittleEndian.Uint32(payload[1:5]); payload[0] != serverpackets.OpcodeSpawnItem || got != uint32(i) || len(payload) != 33 {
			t.Fatalf("frame %d arrived as opcode %#x sequence %d of %d bytes", i, payload[0], got, len(payload))
		}
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	wantReleasedOnce(t, released)
}

// A peer that never reads, flooded with 3-byte replies each built in a 4 KiB
// writer, is aborted at the high-water mark: past the compaction threshold the
// backlog gives the writers back and pins little more than it carries.
func TestConnAbortsStalledReaderOfTinyFramesInBoundedMemory(t *testing.T) {
	const writerCap = 4096
	server, client := net.Pipe()
	defer client.Close()
	var logs lockedBuffer
	c := newConn(server, zerolog.New(&logs), testRejects())

	want := outboundHighWater / (3 + queuedFrameBytes)
	released := make([]atomic.Int32, want+1)
	var total atomic.Int64
	accepted := 0
	for ; accepted <= want; accepted++ {
		w := wire.NewFrameWriter(writerCap)
		w.WriteUint8(serverpackets.OpcodeActionFailed)
		count := &released[accepted]
		if !c.SendFrame(wire.OwnedFrame(w.Frame(), w, func(*wire.Writer) {
			count.Add(1)
			total.Add(1)
		})) {
			break
		}
		if accepted == want-1 {
			// All but the frames queued below the threshold have given
			// their writer back while the peer still holds the backlog.
			if held := int64(want) - total.Load(); held > compactBacklogAbove/writerCap {
				t.Fatalf("%d frames still hold their writer", held)
			}
		}
	}
	if accepted != want {
		t.Fatalf("accepted %d 3-byte frames, want %d under the %d-byte high-water mark",
			accepted, want, outboundHighWater)
	}
	awaitStopped(t, c)
	wantReleasedOnce(t, released)

	for _, entry := range logs.lines(t) {
		if entry["message"] != "outbound backlog over high-water mark, aborting connection" {
			continue
		}
		bound := compactBacklogAbove + 2*outboundHighWater
		if pinned, ok := entry["pinned_bytes"].(float64); !ok || int(pinned) > bound {
			t.Fatalf("pinned_bytes = %v, want at most %d", entry["pinned_bytes"], bound)
		}
		return
	}
	t.Fatalf("no backlog abort logged; logs: %v", logs.lines(t))
}
