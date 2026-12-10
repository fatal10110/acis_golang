package botclient

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNoPacketPackageImport keeps the client on the shared opcode constants
// and packet layouts: a server package brings that server's code with it.
func TestNoPacketPackageImport(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(imported, "github.com/fatal10110/acis_golang/internal/") {
				t.Errorf("%s imports the server package %s", path, imported)
			}
		}
	}
	if checked == 0 {
		t.Fatal("found no Go files")
	}
}
