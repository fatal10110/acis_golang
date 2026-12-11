package player

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// Every stat this package reads goes through a final in
// shared/skill/creaturestat, which picks the base, runs the chain and applies
// the output step, so that a client computes the same value. A new read
// needs a final there, not a chain run here.
func TestStatsAreReadThroughFinals(t *testing.T) {
	// The names that run a chain, or run one over a base picked here.
	chainRuns := map[string]bool{"Calc": true, "CalcStat": true, "calcStat": true, "calcFor": true, "PlayerStat": true}
	allowed := map[string]bool{
		// The resolver the finals run the chain through.
		"characterChain.Calc: Calc": false,
		// The generic reads other packages make with their own base.
		"Character.CalcStat: PlayerStat":           false,
		"characterSkillStats.CalcStat: PlayerStat": false,
		// A read of the attacker's stat, which is not necessarily a player.
		"Character.LethalInput: CalcStat": false,
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	parsed := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed++
		for _, decl := range file.Decls {
			in := declName(decl)
			ast.Inspect(decl, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok || !chainRuns[sel.Sel.Name] {
					return true
				}
				key := in + ": " + sel.Sel.Name
				if _, ok := allowed[key]; ok {
					allowed[key] = true
					return true
				}
				t.Errorf("%s: %s runs a stat chain with %s; read the stat through a final in creaturestat", fset.Position(sel.Pos()), in, sel.Sel.Name)
				return true
			})
		}
	}
	if parsed == 0 {
		t.Fatal("no source files parsed")
	}
	for key, seen := range allowed {
		if !seen {
			t.Errorf("allowed call %q no longer exists; drop it", key)
		}
	}
}

// declName is a function's name with its receiver type, or "package scope".
func declName(decl ast.Decl) string {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok {
		return "package scope"
	}
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	typ := fn.Recv.List[0].Type
	if star, ok := typ.(*ast.StarExpr); ok {
		typ = star.X
	}
	if ident, ok := typ.(*ast.Ident); ok {
		return ident.Name + "." + fn.Name.Name
	}
	return fn.Name.Name
}
