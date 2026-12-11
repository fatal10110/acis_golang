package npc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// An NPC's or a summon's stat is computed by one final of the creaturestat
// package, which owns its base, its chain and its post-step. The only code
// of these two packages that may run a chain itself is listed here: each
// package's chain resolvers, the CalcStat methods that serve a stat other
// code names, and the reads of another creature's stat.
var directStatCalls = map[string][]string{
	// Chain resolvers.
	"npc.hostileChain.Calc":   {"Calc"},
	"npc.folkChain.Calc":      {"Calc", "CalcBuiltin"},
	"npc.builtinChain.Calc":   {"CalcBuiltin"},
	"summon.summonChain.Calc": {"Calc"},
	// Stats other code names.
	"npc.Hostile.CalcStat":           {"creaturestat.Calc"},
	"npc.hostileSkillStats.CalcStat": {"creaturestat.Calc"},
	"npc.Folk.CalcStat":              {"creaturestat.Calc"},
	"npc.folkSkillStats.CalcStat":    {"creaturestat.Calc"},
	"npc.FixedStatus.CalcStat":       {"creaturestat.Calc"},
	"summon.Actor.CalcStat":          {"creaturestat.Calc"},
	"summon.skillStats.CalcStat":     {"creaturestat.Calc"},
	// The attacker's stat, through the attacker's own chain.
	"npc.Hostile.LethalInput":    {"Against.CalcStat"},
	"npc.Hostile.RaceMultiplier": {"Against.CalcStat"},
	"npc.Folk.LethalInput":       {"Against.CalcStat"},
	"npc.Folk.RaceMultiplier":    {"Against.CalcStat"},
	"summon.Actor.LethalInput":   {"Against.CalcStat"},
}

func TestStatsGoThroughTheSharedFinals(t *testing.T) {
	used := map[string]bool{}
	for _, dir := range []string{".", "../summon"} {
		abs, err := filepath.Abs(dir)
		if err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		files := 0
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			files++
			for _, ref := range statCalls(filepath.Base(abs), file) {
				if slices.Contains(directStatCalls[ref.in], ref.call) {
					used[ref.in+" "+ref.call] = true
					continue
				}
				t.Errorf("%s: %s runs a stat chain itself (%s): use or add a final in shared/skill/creaturestat",
					fset.Position(ref.pos), ref.in, ref.call)
			}
		}
		if files == 0 {
			t.Fatalf("no source files in %s", dir)
		}
	}
	for in, calls := range directStatCalls {
		for _, call := range calls {
			if !used[in+" "+call] {
				t.Errorf("%s no longer makes the allowed call %s: drop it from directStatCalls", in, call)
			}
		}
	}
}

func TestStatCallsSeesEveryWayToRunAChain(t *testing.T) {
	const src = `package npc
func (h *Hostile) A() { h.calcStat(1, 2); h.calcFor(1, 2) }
func (h *Hostile) B() { h.CalcStat(1, 2); creaturestat.Calc(nil) }
func (h *Hostile) C() { h.statSlots.Lookup(1).Calc(nil); effect.CalcBuiltin(nil) }
func (fs fixedStats) D() { fs.calc(1, 2); calcFor(1) }
func E(h *Hostile) { f := h.CalcStat; h.Against(nil, nil).CalcStat(1, f(1, 2)) }
var F = creaturestat.Calc
`
	file, err := parser.ParseFile(token.NewFileSet(), "src.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, ref := range statCalls("npc", file) {
		got = append(got, ref.in+" "+ref.call)
	}
	want := []string{
		"npc.Hostile.A calcStat", "npc.Hostile.A calcFor",
		"npc.Hostile.B CalcStat", "npc.Hostile.B creaturestat.Calc",
		"npc.Hostile.C Calc", "npc.Hostile.C CalcBuiltin",
		"npc.fixedStats.D calc", "npc.fixedStats.D calcFor",
		"npc.E CalcStat", "npc.E Against.CalcStat",
		"npc. creaturestat.Calc",
	}
	if !slices.Equal(got, want) {
		t.Errorf("statCalls =\n%q\nwant\n%q", got, want)
	}
}

type statCall struct {
	// in is the enclosing function as package.Receiver.Name, "package."
	// outside any.
	in   string
	call string
	pos  token.Pos
}

// statCalls lists every reference in file, a file of package pkg, to a
// function that runs a stat chain.
func statCalls(pkg string, file *ast.File) []statCall {
	var calls []statCall
	for _, decl := range file.Decls {
		in := pkg + "."
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if fn.Recv != nil {
				recv := fn.Recv.List[0].Type
				if star, ok := recv.(*ast.StarExpr); ok {
					recv = star.X
				}
				if id, ok := recv.(*ast.Ident); ok {
					in += id.Name + "."
				}
			}
			in += fn.Name.Name
		}
		add := func(call string, pos token.Pos) { calls = append(calls, statCall{in: in, call: call, pos: pos}) }
		ast.Inspect(decl, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && isStatCall(id.Name) {
					add(id.Name, id.Pos())
				}
			case *ast.SelectorExpr:
				name := n.Sel.Name
				if !isStatCall(name) {
					return true
				}
				switch x := n.X.(type) {
				case *ast.Ident:
					if x.Name == "creaturestat" {
						name = "creaturestat." + name
					}
				case *ast.CallExpr:
					if s, ok := x.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Against" {
						name = "Against." + name
					}
				}
				add(name, n.Sel.Pos())
			}
			return true
		})
	}
	return calls
}

func isStatCall(name string) bool {
	switch name {
	case "Calc", "CalcStat", "CalcBuiltin", "calc", "calcFor", "calcStat":
		return true
	}
	return false
}
