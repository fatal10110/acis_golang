package wireconst

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// TestSystemMessageIDsAreDeclaredOnce keeps every system message id written
// out under one name; a second name for it refers to the first. A
// SystemMessageParam constant is the kind of a message's parameter, not an id.
func TestSystemMessageIDsAreDeclaredOnce(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	seen := map[string]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, name := range spec.Names {
				if !strings.HasPrefix(name.Name, "SystemMessage") || strings.HasPrefix(name.Name, "SystemMessageParam") || i >= len(spec.Values) {
					continue
				}
				id, ok := spec.Values[i].(*ast.BasicLit)
				if !ok {
					continue
				}
				if first, ok := seen[id.Value]; ok {
					t.Errorf("%s and %s both declare system message %s", first, name.Name, id.Value)
				}
				seen[id.Value] = name.Name
			}
			return true
		})
	}
	if len(seen) == 0 {
		t.Fatal("no system message id found")
	}
}
