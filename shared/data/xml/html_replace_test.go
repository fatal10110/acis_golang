package xml

import (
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

// Replace is HtmCache.reload: the pages read anew reach every holder of the
// cache, and a read beside it sees the old pages or the new ones.
func TestHTMLReplace(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "admin/main.htm", []byte("<html>old</html>"))
	writeFile(t, dir, "admin/gone.htm", []byte("<html>gone</html>"))
	html, _, err := LoadHTML(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "admin/main.htm", []byte("<html>new</html>"))
	if err := os.Remove(filepath.Join(dir, "admin/gone.htm")); err != nil {
		t.Fatal(err)
	}
	fresh, _, err := LoadHTML(dir)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 1000 {
			if page, ok := html.Get("data/html/admin/main.htm"); !ok || page != "<html>old</html>\n" && page != "<html>new</html>\n" {
				t.Errorf("Get(main) = %q, %v", page, ok)
				return
			}
			html.Paths()
		}
	}()
	html.Replace(fresh)
	wg.Wait()

	if page, _ := html.Get("admin/main.htm"); page != "<html>new</html>\n" {
		t.Fatalf("main page after the replace = %q, want the new one", page)
	}
	if _, ok := html.Get("admin/gone.htm"); ok || html.Len() != 1 {
		t.Fatalf("a page deleted from disk is still served (%d pages)", html.Len())
	}
}
