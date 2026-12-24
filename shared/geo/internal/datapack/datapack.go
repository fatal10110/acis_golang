// Package datapack locates the shipped data files for the geodata tests. This
// module has none of them: they come from an aCis_datapack checkout above it.
package datapack

import (
	"os"
	"path/filepath"
	"testing"
)

// requireEnv turns a missing datapack from a skip into a test failure.
const requireEnv = "ACIS_REQUIRE_DATAPACK"

// geodataEnv points the geodata tests at a data/geodata directory directly.
const geodataEnv = "ACIS_GEODATA_DIR"

// Path returns elem joined under the nearest aCis_datapack directory. Without
// one it skips the calling test, or fails it when ACIS_REQUIRE_DATAPACK is set.
func Path(t testing.TB, elem ...string) string {
	t.Helper()
	dir, ok := find("")
	if !ok {
		if os.Getenv(requireEnv) != "" {
			t.Fatalf("aCis_datapack not found above the working directory and %s is set", requireEnv)
		}
		t.Skipf("aCis_datapack not checked out above the working directory (set %s=1 to fail instead)", requireEnv)
	}
	return filepath.Join(append([]string{dir}, elem...)...)
}

// Geodata returns the geodata directory: $ACIS_GEODATA_DIR when set, else
// data/geodata of the nearest datapack that has one. Without one it skips the
// calling test even when ACIS_REQUIRE_DATAPACK is set, because a datapack
// copy may leave the region files out.
func Geodata(t testing.TB) string {
	t.Helper()
	if dir := os.Getenv(geodataEnv); dir != "" {
		return dir
	}
	sub := filepath.Join("data", "geodata")
	dir, ok := find(sub)
	if !ok {
		t.Skipf("no aCis_datapack with %s found above the working directory and %s unset", sub, geodataEnv)
	}
	return filepath.Join(dir, sub)
}

// find walks from the working directory to the filesystem root and returns the
// first aCis_datapack directory, directly under a directory on the way or under
// its acis_public directory, that holds sub ("" for the directory itself).
// `go test` runs a package's tests in its directory, so the walk passes this
// module's root.
func find(sub string) (string, bool) {
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for {
		for _, candidate := range []string{
			filepath.Join(dir, "aCis_datapack"),
			filepath.Join(dir, "acis_public", "aCis_datapack"),
		} {
			if info, err := os.Stat(filepath.Join(candidate, sub)); err == nil && info.IsDir() {
				return candidate, true
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}
