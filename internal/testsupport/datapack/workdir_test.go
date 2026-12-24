package datapack

import (
	"path/filepath"
	"testing"
)

// TestResolutionStartsAtWorkingDirectory pins that the checkouts are found
// from the directory the test runs in, not from a source path, which a
// -trimpath build does not record.
func TestResolutionStartsAtWorkingDirectory(t *testing.T) {
	t.Setenv(geodataEnv, "")
	ws := filepath.Join(t.TempDir(), "acis_public")
	data := filepath.Join(ws, "aCis_datapack")
	ref := filepath.Join(ws, "aCis_gameserver")
	pkg := filepath.Join(ws, "acis_golang", "tests", "ai")
	mkdirs(t, filepath.Join(data, geodataDir), filepath.Join(ref, "java"), pkg)
	t.Chdir(pkg)

	if got, ok := Find(); !ok || got != data {
		t.Errorf("Find() = %q, %v; want %q, true", got, ok, data)
	}
	if got, want := Geodata(t), filepath.Join(data, geodataDir); got != want {
		t.Errorf("Geodata() = %q; want %q", got, want)
	}
	if got := Reference(t, "java"); got != ref {
		t.Errorf("Reference() = %q; want %q", got, ref)
	}
}
