package datapack

import (
	"os"
	"path/filepath"
	"testing"
)

// TestResolutionStartsAtWorkingDirectory pins that the datapack is found from
// the directory the test runs in, not from a source path, which a -trimpath
// build does not record.
func TestResolutionStartsAtWorkingDirectory(t *testing.T) {
	t.Setenv(geodataEnv, "")
	ws := filepath.Join(t.TempDir(), "acis_public")
	data := filepath.Join(ws, "aCis_datapack")
	geodata := filepath.Join(data, "data", "geodata")
	pkg := filepath.Join(ws, "acis_golang", "shared", "geo", "engine")
	for _, dir := range []string{geodata, pkg} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(pkg)

	if got, want := Path(t, "data", "xml"), filepath.Join(data, "data", "xml"); got != want {
		t.Errorf("Path() = %q; want %q", got, want)
	}
	if got := Geodata(t); got != geodata {
		t.Errorf("Geodata() = %q; want %q", got, geodata)
	}
}
