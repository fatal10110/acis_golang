package network

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// TestPacketOpcodesForwardToTheSharedPackage keeps shared/opcode the only
// place an opcode value is written: every Opcode constant of the four packet
// packages must name the shared constant of its own direction.
func TestPacketOpcodesForwardToTheSharedPackage(t *testing.T) {
	for dir, prefix := range map[string]string{
		"serverpackets":                           "GameServer",
		"../../../shared/network/clientpackets":   "GameClient",
		"../../loginserver/network/serverpackets": "LoginServer",
		"../../loginserver/network/clientpackets": "LoginClient",
	} {
		files, err := filepath.Glob(dir + "/*.go")
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		found := 0
		for _, path := range files {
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
					rest, isOpcode := strings.CutPrefix(name.Name, "Opcode")
					if !isOpcode {
						continue
					}
					found++
					want := "opcode." + prefix + rest
					got := ""
					if i < len(spec.Values) {
						if sel, ok := spec.Values[i].(*ast.SelectorExpr); ok {
							if pkg, ok := sel.X.(*ast.Ident); ok {
								got = pkg.Name + "." + sel.Sel.Name
							}
						}
					}
					if got != want {
						t.Errorf("%s: %s must be declared as %s", fset.Position(name.Pos()), name.Name, want)
					}
				}
				return true
			})
		}
		if found == 0 {
			t.Errorf("%s: found no opcode constants", dir)
		}
	}
}
