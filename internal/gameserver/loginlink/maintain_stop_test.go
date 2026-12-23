package loginlink

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/testsupport/linkserver"
)

// TestMaintainReturnsOnlyAfterTheLinkEnds cancels maintain while a link is
// up: maintain closes the link and returns only once its read loop has
// ended, so nothing of the link outlives the caller's shutdown.
func TestMaintainReturnsOnlyAfterTheLinkEnds(t *testing.T) {
	addr, servers, _ := linkserver.Start(t, false)
	servers.Register(1, linkserver.HexID)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	links := make(chan *Link, 1)
	auth := func() Auth {
		return Auth{ServerID: 1, HexID: linkserver.HexID, HostName: "*", Port: 7777, MaxPlayers: 300}
	}
	never := func(time.Duration) <-chan time.Time { return nil }
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		maintain(ctx, addr, auth, Handlers{}, DefaultReconnectDelay, never, func(l *Link) { links <- l }, zerolog.Nop())
	}()

	link := within(t, links, "the link")
	cancel()
	within(t, stopped, "maintain to return")
	select {
	case <-link.Done():
	default:
		t.Fatal("maintain returned while the link's read loop was still running")
	}
}
