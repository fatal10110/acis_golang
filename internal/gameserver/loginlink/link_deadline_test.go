package loginlink

import (
	"net"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/crypt"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// readDeadlineConn hands each read deadline set on it to deadlines.
type readDeadlineConn struct {
	net.Conn
	deadlines chan time.Time
}

func (c *readDeadlineConn) SetReadDeadline(deadline time.Time) error {
	select {
	case c.deadlines <- deadline:
	default:
	}
	return c.Conn.SetReadDeadline(deadline)
}

func TestLoginLinkEstablishedReadClearsDeadline(t *testing.T) {
	server, client := net.Pipe()
	tracked := &readDeadlineConn{Conn: server, deadlines: make(chan time.Time, 1)}
	t.Cleanup(func() { _ = client.Close() })
	l := &Link{conn: tracked, crypt: crypt.NewLinkCrypt(), frames: wire.NewFrameReader(tracked)}

	go func() { _, _ = l.readFrame() }()
	select {
	case deadline := <-tracked.deadlines:
		if !deadline.IsZero() {
			t.Fatalf("established link read deadline = %s, want none", deadline)
		}
	case <-time.After(time.Second):
		t.Fatal("established link ReadFrame did not clear its deadline")
	}
}
