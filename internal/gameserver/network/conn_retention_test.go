package network

import (
	"net"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/rs/zerolog"
)

// liveHeap is the heap in use once unreferenced memory, pooled memory
// included, is collected: a sync.Pool gives its items up over two cycles.
func liveHeap() uint64 {
	runtime.GC()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}

// Connections that each delivered a 1000-frame burst, the size of entering a
// crowded town, and then went quiet hold no queue memory for it while they
// stay open. One frame slot per burst frame alone would be 56 KB each.
func TestConnKeepsNoQueueMemoryAfterBurst(t *testing.T) {
	const conns, frames, maxPerConn = 32, 1000, 16 << 10
	synctest.Test(t, func(t *testing.T) {
		released := make([]atomic.Int32, conns*frames)
		var open []*Conn
		var clients []net.Conn
		for range conns {
			server, client := net.Pipe()
			open = append(open, newConn(server, zerolog.Nop(), testRejects()))
			clients = append(clients, client)
		}
		synctest.Wait()
		before := liveHeap()
		for i, c := range open {
			for j := range frames {
				if !c.SendFrame(burstFrame(uint32(j), &released[i*frames+j])) {
					t.Fatalf("connection %d refused frame %d", i, j)
				}
			}
			for j := range frames {
				if _, err := testsupport.ReadFrame(clients[i]); err != nil {
					t.Fatalf("connection %d frame %d: %v", i, j, err)
				}
			}
		}
		synctest.Wait() // every writer has released its batch and is parked
		wantReleasedOnce(t, released)
		held := (int64(liveHeap()) - int64(before)) / conns
		t.Logf("held per connection after the burst: %d bytes", held)
		if held > maxPerConn {
			t.Errorf("each connection holds %d bytes after its burst drained, want at most %d", held, maxPerConn)
		}
		for i, c := range open {
			if err := c.Close(); err != nil {
				t.Fatal(err)
			}
			_ = clients[i].Close()
		}
	})
}
