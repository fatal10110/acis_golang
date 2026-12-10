package network

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// localPacketNumbers are the numeric constants of the packet package that are
// not wire values: sizes, limits, indexes and geometry the builders use.
var localPacketNumbers = map[string]bool{
	"charSelectInfoCharID":    true,
	"drawingPartCapacity":     true,
	"dummyPointZ":             true,
	"gmViewBonusSlots":        true,
	"gmViewRunningMark":       true,
	"lhandPaperdollIndex":     true,
	"maxDisplayedEnchant":     true,
	"maxNpcHTML":              true,
	"maxPacketWriterCapacity": true,
	"monRaceEndX":             true,
	"monRaceLaneDY":           true,
	"monRaceLaneY":            true,
	"monRaceStartX":           true,
	"monRaceZ":                true,
	"mountNpcIdOffset":        true,
	"packetWriterCapacity":    true,
	"regenMaxScale":           true,
	"RegularMapID":            true,
	"rhandPaperdollIndex":     true,
	"showBoardEditLength":     true,
	"showBoardPageLength":     true,
	"showBoardPartLength":     true,
	"ssqClaimPercent":         true,
	"ssqRetainPercent":        true,
	"userInfoBonusSlots":      true,
	"versionCheckKeySize":     true,
	"warListPageSize":         true,
}

// TestPacketNumbersForwardToTheSharedPackage keeps shared/network/wireconst
// the only place a system message id or wire value of the game server's
// packets is written: a numeric constant of the packet package must name a
// shared one, an exported one under the same name, unless it is listed above
// as local.
func TestPacketNumbersForwardToTheSharedPackage(t *testing.T) {
	files, err := filepath.Glob("serverpackets/*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	forwarded := 0
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		// Package-level constants only: a function's own constants are its
		// arithmetic.
		for _, d := range file.Decls {
			decl, ok := d.(*ast.GenDecl)
			if !ok || decl.Tok != token.CONST {
				continue
			}
			for _, s := range decl.Specs {
				spec := s.(*ast.ValueSpec)
				for i, name := range spec.Names {
					var value ast.Expr
					if i < len(spec.Values) {
						value = spec.Values[i]
					}
					switch v := value.(type) {
					case *ast.SelectorExpr:
						pkg, ok := v.X.(*ast.Ident)
						if ok && pkg.Name == "opcode" {
							continue
						}
						if ok && pkg.Name == "wireconst" && (!name.IsExported() || v.Sel.Name == name.Name) {
							forwarded++
							continue
						}
					case *ast.BasicLit:
						if v.Kind == token.STRING {
							continue
						}
					case *ast.Ident:
						// Another name for a constant of this package,
						// which is checked itself. iota is not one.
						if v.Name != "iota" {
							continue
						}
					}
					if !localPacketNumbers[name.Name] {
						t.Errorf("%s: declare %s in shared/network/wireconst and forward to it here, or list it as local", fset.Position(name.Pos()), name.Name)
					}
				}
			}
		}
	}
	if forwarded == 0 {
		t.Error("found no forwarded constants")
	}
}
