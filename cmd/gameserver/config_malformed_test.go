package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// TestSingleKeyLoadersFailOnBadNumber pins that a malformed number fails the
// load naming its key instead of falling back to the default, and that an
// int key rejects a value outside int32 the same way.
func TestSingleKeyLoadersFailOnBadNumber(t *testing.T) {
	type loader func(app.Paths) error
	players := func(p string) app.Paths { return app.Paths{PlayersConfigPath: p} }
	server := func(p string) app.Paths { return app.Paths{ConfigPath: p} }
	npcs := func(p string) app.Paths { return app.Paths{NpcsConfigPath: p} }
	for _, tc := range []struct {
		key   string
		isInt bool
		paths func(string) app.Paths
		load  loader
	}{
		{"PlayerSpawnProtection", true, players, func(p app.Paths) error { _, err := loadPlayerSpawnProtection(readFiles(t, p)); return err }},
		{"RespawnRestoreHP", false, players, func(p app.Paths) error { _, err := loadRespawnRestoreHP(readFiles(t, p)); return err }},
		{"DeathPenaltyChance", true, players, func(p app.Paths) error { _, err := loadDeathPenaltyChance(readFiles(t, p)); return err }},
		{"MaxBuffsAmount", true, players, func(p app.Paths) error { _, err := loadMaxBuffsAmount(readFiles(t, p)); return err }},
		{"PerfectShieldBlockRate", true, players, func(p app.Paths) error { _, err := loadPerfectShieldBlockRate(readFiles(t, p)); return err }},
		{"WeightLimit", false, players, func(p app.Paths) error { _, err := loadWeightLimitMultiplier(readFiles(t, p)); return err }},
		{"RateKarmaExpLost", false, server, func(p app.Paths) error { _, err := loadRateKarmaExpLost(readFiles(t, p)); return err }},
		{"CharacterSelectTime", true, server, func(p app.Paths) error { _, err := loadCharacterSelectDelay(readFiles(t, p)); return err }},
		{"ServerBypassTime", true, server, func(p app.Paths) error { _, err := loadServerBypassDelay(readFiles(t, p)); return err }},
		{"ManufactureTime", true, server, func(p app.Paths) error { _, err := loadManufactureDelay(readFiles(t, p)); return err }},
		{"MultisellTime", true, server, func(p app.Paths) error { _, err := loadMultisellDelay(readFiles(t, p)); return err }},
		{"ManorTime", true, server, func(p app.Paths) error { _, err := loadManorDelay(readFiles(t, p)); return err }},
		{"RollDiceTime", true, server, func(p app.Paths) error { _, err := loadRollDiceDelay(readFiles(t, p)); return err }},
		{"SocialTime", true, server, func(p app.Paths) error { _, err := loadSocialDelay(readFiles(t, p)); return err }},
		{"SubclassTime", true, server, func(p app.Paths) error { _, err := loadSubclassDelay(readFiles(t, p)); return err }},
		{"SpawnMultiplier", false, npcs, func(p app.Paths) error { _, err := loadSpawnMultiplier(readFiles(t, p)); return err }},
		{"RandomWalkRate", true, npcs, func(p app.Paths) error { _, err := loadRandomWalkRate(readFiles(t, p)); return err }},
	} {
		t.Run(tc.key, func(t *testing.T) {
			bad := []string{"soon"}
			if tc.isInt {
				bad = append(bad, "2147483648", "-2147483649")
			}
			for _, value := range bad {
				path := filepath.Join(t.TempDir(), "bad.properties")
				if err := os.WriteFile(path, []byte(tc.key+" = "+value+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				err := tc.load(tc.paths(path))
				if err == nil || !strings.Contains(err.Error(), tc.key) {
					t.Errorf("%s = %s: error %v, want one naming %s", tc.key, value, err, tc.key)
				}
			}
			// The int32 bounds themselves still load.
			if tc.isInt {
				for _, value := range []string{"2147483647", "-2147483648"} {
					path := filepath.Join(t.TempDir(), "edge.properties")
					if err := os.WriteFile(path, []byte(tc.key+" = "+value+"\n"), 0o600); err != nil {
						t.Fatal(err)
					}
					if err := tc.load(tc.paths(path)); err != nil {
						t.Errorf("%s = %s: error %v, want none", tc.key, value, err)
					}
				}
			}
		})
	}
}
