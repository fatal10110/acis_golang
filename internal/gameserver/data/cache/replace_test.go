package cache

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func writeFile(t *testing.T, dir, name string, data []byte) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Reload is CrestCache.reload: the cache holds what the directory holds
// now, keeps saving there, and a crest request beside it is race-free.
func TestCrestsReload(t *testing.T) {
	dir := t.TempDir()
	old := bytes.Repeat([]byte{1}, 256)
	writeFile(t, dir, "Crest_1.dds", old)
	crests, _, err := LoadCrests(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "Crest_1.dds")); err != nil {
		t.Fatal(err)
	}
	ally := bytes.Repeat([]byte{2}, 192)
	writeFile(t, dir, "AllyCrest_2.dds", ally)
	fresh, _, err := LoadCrests(dir)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 1000 {
			crests.Get(PledgeCrest, 1)
			crests.Has(AllyCrest, 2)
		}
	}()
	if err := crests.Reload(func(string) (*Crests, error) { return fresh, nil }); err != nil {
		t.Fatal(err)
	}
	wg.Wait()

	if crests.Has(PledgeCrest, 1) {
		t.Fatal("a crest deleted from disk is still served")
	}
	if got, ok := crests.Get(AllyCrest, 2); !ok || !bytes.Equal(got, ally) {
		t.Fatal("the alliance crest on disk is not served")
	}
	if err := crests.Save(PledgeCrest, 3, old); err != nil {
		t.Fatalf("Save() after the replace: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Crest_3.dds")); err != nil {
		t.Fatalf("saved crest not on disk: %v", err)
	}
}
