package shared_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// repository is the server module's path. It prefixes this module's path
// too, so the compiler would let this module import the server's internal
// packages as soon as go.mod required it.
const repository = "github.com/fatal10110/acis_golang"

func isServerPath(path string) bool {
	rest, ok := strings.CutPrefix(path, repository)
	if !ok || (rest != "" && rest[0] != '/') {
		return false
	}
	return rest != "/shared" && !strings.HasPrefix(rest, "/shared/")
}

func TestIsServerPath(t *testing.T) {
	for path, want := range map[string]bool{
		repository:                           true,
		repository + "/internal/link":        true,
		repository + "/sharedstate":          true,
		repository + "/shared":               false,
		repository + "/shared/wire":          false,
		repository + "_bot/internal/commons": false,
		"golang.org/x/crypto/blowfish":       false,
	} {
		if got := isServerPath(path); got != want {
			t.Errorf("isServerPath(%q) = %t, want %t", path, got, want)
		}
	}
}

func TestNoServerImport(t *testing.T) {
	fset := token.NewFileSet()
	files := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		files++
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if isServerPath(imported) {
				t.Errorf("%s imports the server package %s", path, imported)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("found no Go files")
	}
}

func TestGoModDoesNotRequireTheServer(t *testing.T) {
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for n, line := range strings.Split(string(mod), "\n") {
		for _, field := range strings.Fields(line) {
			if field == repository {
				t.Errorf("go.mod:%d names the server module: %s", n+1, strings.TrimSpace(line))
			}
		}
	}
}
