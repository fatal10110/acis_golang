package manager

import (
	"net"
	"testing"
	"time"
)

// A new ban replaces an entry whose expiry has passed, and leaves a ban in
// force, temporary or permanent, as it is.
func TestIPBanListBanReplacesOnlyExpiredEntry(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := start
	l := clockedIPBanList(&now)
	temp, perm := net.ParseIP("192.0.2.50"), net.ParseIP("192.0.2.51")
	l.Ban(temp, time.Minute)
	l.Ban(perm, 0)

	now = start.Add(time.Minute) // the last instant temp is in force
	for _, d := range []time.Duration{0, time.Second, time.Hour} {
		if l.Ban(temp, d) || l.Ban(perm, d) {
			t.Fatalf("Ban(%v) replaced a ban in force", d)
		}
	}
	if got := l.bans[temp.String()]; !got.Equal(start.Add(time.Minute)) {
		t.Fatalf("ban in force expires %v, want %v", got, start.Add(time.Minute))
	}
	if got := l.bans[perm.String()]; !got.IsZero() {
		t.Fatalf("permanent ban expires %v, want never", got)
	}

	now = start.Add(time.Minute + time.Nanosecond)
	if !l.Ban(temp, time.Hour) {
		t.Fatal("Ban over an expired entry reported no ban")
	}
	if !l.IsBanned(temp) {
		t.Fatal("Ban over an expired entry did not take effect")
	}
	if got := l.bans[temp.String()]; !got.Equal(now.Add(time.Hour)) {
		t.Fatalf("new ban expires %v, want %v", got, now.Add(time.Hour))
	}
}
