// Package datapack locates the shipped data files for the loader tests. This
// module has none of them: they come from an aCis_datapack checkout above it.
package datapack

import (
	"os"
	"path/filepath"
	"testing"
)

// requireEnv turns a missing datapack from a skip into a test failure.
const requireEnv = "ACIS_REQUIRE_DATAPACK"

// Path returns elem joined under the nearest aCis_datapack directory,
// directly under the working directory or an ancestor of it, or under their
// acis_public directory. `go test` runs a package's tests in its directory,
// so the walk passes this module's root. Without a datapack it skips the
// calling test, or fails it when ACIS_REQUIRE_DATAPACK is set.
func Path(t testing.TB, elem ...string) string {
	t.Helper()
	if dir, err := os.Getwd(); err == nil {
		for ; ; dir = filepath.Dir(dir) {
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
		t.Fatalf("aCis_datapack not found above the working directory and %s is set", requireEnv)
	}
	t.Skipf("aCis_datapack not checked out above the working directory (set %s=1 to fail instead)", requireEnv)
	return ""
}
