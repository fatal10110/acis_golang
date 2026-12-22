package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// TestLoginServerConfigRangeChecksNumericKeys: a port, limit or time outside
// its range fails config loading with an error naming the key, and the
// bounds themselves load (#4705).
func TestLoginServerConfigRangeChecksNumericKeys(t *testing.T) {
	for _, tc := range []struct {
		key      string
		accepted []string
		rejected []string
	}{
		{"LoginserverPort", []string{"0", "65535"}, []string{"-1", "65536"}},
		{"LoginPort", []string{"0", "65535"}, []string{"-1", "65536"}},
		{"LoginTryBeforeBan", []string{"1"}, []string{"0", "-1"}},
		{"LoginBlockAfterBan", []string{"0", "2147483647"}, []string{"-1", "2147483648"}},
		{"FastConnectionLimit", []string{"0"}, []string{"-1"}},
		{"NormalConnectionTime", []string{"0"}, []string{"-1"}},
		{"FastConnectionTime", []string{"0"}, []string{"-1"}},
		{"MaxConnectionPerIP", []string{"0"}, []string{"-1"}},
	} {
		load := func(value string) error {
			props, err := config.ParseString(tc.key + " = " + value + "\n")
			if err != nil {
				t.Fatalf("ParseString: %v", err)
			}
			_, err = loginServerConfigFromProperties(loginServerPaths{}, props)
			return err
		}
		for _, value := range tc.accepted {
			if err := load(value); err != nil {
				t.Errorf("%s = %s: error = %v, want none", tc.key, value, err)
			}
		}
		for _, value := range tc.rejected {
			if err := load(value); err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Errorf("%s = %s: error = %v, want a %s error", tc.key, value, err, tc.key)
			}
		}
	}
}

// TestShippedLoginServerConfigsLoad: the shipped loginserver.properties
// files pass the range checks and hold no bool value that is neither true
// nor false.
func TestShippedLoginServerConfigsLoad(t *testing.T) {
	load := func(t *testing.T, path string) {
		var logged bytes.Buffer
		props, err := config.LoadFile(path, zerolog.New(&logged))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := loginServerConfigFromProperties(loginServerPaths{}, props); err != nil {
			t.Fatalf("%s does not load: %v", path, err)
		}
		if strings.Contains(logged.String(), "neither true nor false") {
			t.Fatalf("%s holds a bad bool value: %s", path, logged.String())
		}
	}
	t.Run("docker", func(t *testing.T) {
		load(t, "../../ops/docker/config/loginserver.properties")
	})
	t.Run("reference", func(t *testing.T) {
		const file = "config/loginserver.properties"
		load(t, datapack.Reference(t, file)+"/"+file)
	})
}
