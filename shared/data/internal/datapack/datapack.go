// Package datapack locates the shipped data files for the loader tests. This
// module has none of them: they come from an aCis_datapack checkout above it.
package datapack

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// requireEnv turns a missing datapack from a skip into a test failure.
const requireEnv = "ACIS_REQUIRE_DATAPACK"

// Path returns elem joined under the nearest aCis_datapack directory,
// directly under an ancestor of this module or under an ancestor's
// acis_public directory. Without one it skips the calling test, or fails it
// when ACIS_REQUIRE_DATAPACK is set.
func Path(t testing.TB, elem ...string) string {
	t.Helper()
	if _, thisFile, _, ok := runtime.Caller(0); ok {
		for dir := filepath.Dir(thisFile); ; dir = filepath.Dir(dir) {
			for _, candidate := range []string{
				filepath.Join(dir, "aCis_datapack"),
				filepath.Join(dir, "acis_public", "aCis_datapack"),
			} {
				if info, err := os.Stat(candidate); err == nil && info.IsDir() {
					return filepath.Join(append([]string{candidate}, elem...)...)
				}
			}
			if filepath.Dir(dir) == dir {
				break
			}
		}
	}
	if os.Getenv(requireEnv) != "" {
		t.Fatalf("aCis_datapack not found above this module and %s is set", requireEnv)
	}
	t.Skipf("aCis_datapack not checked out near this module (set %s=1 to fail instead)", requireEnv)
	return ""
}
