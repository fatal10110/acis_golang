package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// TestLoadManorSettingsUsesServerProperties pins the manor switches:
// AllowManor and RateDropManor default to on and 1, as shipped, and a
// malformed rate fails boot.
func TestLoadManorSettingsUsesServerProperties(t *testing.T) {
	for _, tc := range []struct {
		body    string
		want    app.ManorSettings
		wantErr bool
	}{
		{"", app.ManorSettings{Allowed: true, CropRate: 1}, false},
		{"AllowManor = False\nRateDropManor = 3\n", app.ManorSettings{Allowed: false, CropRate: 3}, false},
		{"RateDropManor = many\n", app.ManorSettings{}, true},
	} {
		configPath := filepath.Join(t.TempDir(), "server.properties")
		if err := os.WriteFile(configPath, []byte(tc.body), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := loadManorSettings(app.Paths{ConfigPath: configPath}, zerolog.Nop())
		if (err != nil) != tc.wantErr {
			t.Fatalf("loadManorSettings(%q) error = %v, want error %v", tc.body, err, tc.wantErr)
		}
		if got != tc.want {
			t.Fatalf("loadManorSettings(%q) = %+v, want %+v", tc.body, got, tc.want)
		}
	}
}
