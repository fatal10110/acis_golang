package gameservertest

import (
	"os"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/announcement"
)

// writeAnnouncements writes file (a file holding none when empty) to path,
// the announcements the server keeps.
func writeAnnouncements(t *testing.T, path, file string) {
	t.Helper()
	if file == "" {
		file = "<list>\n</list>"
	}
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatalf("gameservertest: write announcements: %v", err)
	}
}

// startAnnouncements loads registry as a server start does; its schedules
// stop when the test ends.
func startAnnouncements(t *testing.T, registry *announcement.Registry) {
	t.Helper()
	if err := registry.Load(); err != nil {
		t.Fatalf("gameservertest: load announcements: %v", err)
	}
	cleanup(t, registry.Stop)
}
