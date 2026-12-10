package wireconst

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConstantsKeepTheirValues pins the type and value of every constant
// listed in testdata/constants.golden, one "name, type, value" line each. A
// client reads these numbers, so none of them may move. A constant added later
// needs a line only once its value is to be pinned.
func TestConstantsKeepTheirValues(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	// The package imports nothing, so it type-checks without an importer.
	pkg, err := (&types.Config{}).Check("wireconst", fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}

	golden, err := os.ReadFile("testdata/constants.golden")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(golden), "\n"), "\n")
	for _, line := range lines {
		name, _, _ := strings.Cut(line, "\t")
		c, ok := pkg.Scope().Lookup(name).(*types.Const)
		if !ok {
			t.Errorf("%s: constant is gone", name)
			continue
		}
		kind := types.TypeString(c.Type(), func(*types.Package) string { return "" })
		if got := name + "\t" + kind + "\t" + c.Val().ExactString(); got != line {
			t.Errorf("got %q, want %q", got, line)
		}
	}
}
