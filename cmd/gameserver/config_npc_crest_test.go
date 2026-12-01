package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// TestLoadShowNPCCrestUsesNpcsProperties pins npcs.properties ShowNpcCrest:
// read as set, false when absent.
func TestLoadShowNPCCrestUsesNpcsProperties(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"set", "ShowNpcCrest = True\n", true},
		{"cleared", "ShowNpcCrest = False\n", false},
		{"absent", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			configPath := filepath.Join(t.TempDir(), "npcs.properties")
			if err := os.WriteFile(configPath, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := loadShowNPCCrest(app.Paths{NpcsConfigPath: configPath}, zerolog.Nop())
			if err != nil {
				t.Fatalf("loadShowNPCCrest() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("loadShowNPCCrest() = %v, want %v", got, tc.want)
			}
		})
	}
}
