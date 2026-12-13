package main

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/config"
)

// TestLoginServerConfigReadsTrustedGameServers: with no TrustedGameServerIDs
// key, or an empty one, no game server is trusted; a list names the trusted
// ids; anything but server ids is a config error.
func TestLoginServerConfigReadsTrustedGameServers(t *testing.T) {
	load := func(text string) (loginServerConfig, error) {
		t.Helper()
		props, err := config.ParseString(text)
		if err != nil {
			t.Fatal(err)
		}
		return loginServerConfigFromProperties(loginServerPaths{}, props)
	}

	for _, tc := range []struct {
		text string
		want []int
	}{
		{"LoginserverPort = 2106\n", nil},
		{"TrustedGameServerIDs =\n", nil},
		{"TrustedGameServerIDs = 1\n", []int{1}},
		{"TrustedGameServerIDs = 1, 2;255\n", []int{1, 2, 255}},
	} {
		cfg, err := load(tc.text)
		if err != nil {
			t.Fatalf("%q: %v", tc.text, err)
		}
		if !slices.Equal(cfg.TrustedGameServers, tc.want) {
			t.Errorf("%q: TrustedGameServers = %v, want %v", tc.text, cfg.TrustedGameServers, tc.want)
		}
	}

	for _, text := range []string{
		"TrustedGameServerIDs = all\n",
		"TrustedGameServerIDs = 0\n",
		"TrustedGameServerIDs = -1\n",
		"TrustedGameServerIDs = 256\n",
		"TrustedGameServerIDs = 1,x\n",
	} {
		if _, err := load(text); err == nil {
			t.Errorf("%q: accepted", text)
		}
	}
}
