package datapack

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPathResolvesFromWorkingDirectory pins that the datapack is found from
// the directory the test runs in, not from a source path, which a -trimpath
// build does not record.
func TestPathResolvesFromWorkingDirectory(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "acis_public")
	data := filepath.Join(ws, "aCis_datapack")
	pkg := filepath.Join(ws, "acis_golang", "shared", "data", "xml")
	for _, dir := range []string{data, pkg} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(pkg)

	if got, want := Path(t, "data", "xml"), filepath.Join(data, "data", "xml"); got != want {
		t.Fatalf("Path() = %q; want %q", got, want)
	}
}
