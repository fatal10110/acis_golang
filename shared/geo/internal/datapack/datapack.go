// Package datapack locates the shipped data files for the geodata tests. This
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

// geodataEnv points the geodata tests at a data/geodata directory directly.
const geodataEnv = "ACIS_GEODATA_DIR"

// Path returns elem joined under the nearest aCis_datapack directory. Without
// one it skips the calling test, or fails it when ACIS_REQUIRE_DATAPACK is set.
func Path(t testing.TB, elem ...string) string {
	t.Helper()
	dir, ok := find("")
	if !ok {
		if os.Getenv(requireEnv) != "" {
			t.Fatalf("aCis_datapack not found above this module and %s is set", requireEnv)
		}
		t.Skipf("aCis_datapack not checked out near this module (set %s=1 to fail instead)", requireEnv)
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
		t.Skipf("no aCis_datapack with %s found above this module and %s unset", sub, geodataEnv)
	}
	return filepath.Join(dir, sub)
}

// find walks from this source file to the filesystem root and returns the
// first aCis_datapack directory, directly under an ancestor or under an
// ancestor's acis_public directory, that holds sub ("" for the directory
// itself).
func find(sub string) (string, bool) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", false
	}
	for dir := filepath.Dir(thisFile); ; {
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
