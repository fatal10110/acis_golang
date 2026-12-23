package scriptfp

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"
)

// Per-literal counts catch what a comparison of distinct literals cannot: an
// entry dropped from a hand-listed table whose NPC id the script writes
// elsewhere too. Only NPC ids are counted, and only outside event
// registrations: the two languages list the registered ids in too different
// shapes for their counts to agree, and the registrations are compared id for
// id with the reference's registration manifest instead.

// npcIDBlocks are the id blocks the datapack's NPC templates lie in. They
// leave out the other 5-digit numbers scripts write most (10000, 20000, 30000
// and 50000 as times and chances, 32768 as a heading); ids 50000 to 50002,
// which no script names, are left out with them.
var npcIDBlocks = [...][2]int{
	{12001, 14999},
	{16001, 16099},
	{18001, 18399},
	{20001, 22299},
	{25001, 25599},
	{27001, 27399},
	{29001, 29099},
	{30001, 32199},
	{35001, 35699},
}

// isNPCID reports whether a canonical number literal may name an NPC.
func isNPCID(n string) bool {
	v, err := strconv.Atoi(n)
	return err == nil && slices.ContainsFunc(npcIDBlocks[:], func(b [2]int) bool { return v >= b[0] && v <= b[1] })
}

// npcRegistrations are the reference Quest methods whose arguments register
// NPC ids for an event.
var npcRegistrations = map[string]bool{
	"addAbnormalStatusChanged": true, "addAttackFinished": true, "addAttacked": true,
	"addClanAttacked": true, "addClanDied": true, "addCreated": true, "addDecayed": true,
	"addEventId": true, "addEventIds": true, "addFirstTalkId": true, "addMyDying": true,
	"addNoDesire": true, "addOutOfTerritory": true, "addPartyAttacked": true,
	"addPartyDied": true, "addQuestStart": true, "addSeeCreature": true, "addSeeItem": true,
	"addSeeSpell": true, "addSpelled": true, "addStaticObjectClanAttacked": true,
	"addTalkId": true, "addUseSkillFinished": true,
}

// behaviorIDs is the field in which a reference behavior lists the NPC ids it
// registers.
const behaviorIDs = "_npcIds"

// registrationTokens marks the tokens of f that only register NPC ids: the
// arguments of the registration calls, a loop doing nothing but such calls, a
// behavior's id list, and the value of a constant or field every use of which
// is inside one of the calls or loops.
func registrationTokens(f *javaFile) []bool {
	p := &javaParser{f: f}
	marked := make([]bool, len(f.toks))
	mark := func(from, to int) {
		for i := from; i < to && i < len(marked); i++ {
			marked[i] = true
		}
	}
	for i := range f.toks {
		if t := f.toks[i]; t.kind == tokIdent && npcRegistrations[t.text] && p.tok(i+1).is("(") {
			mark(i+1, f.match[i+1]+1)
		}
	}
	for i, t := range f.toks {
		if t.ident("for") {
			if end, ok := p.registeringStatement(i); ok {
				mark(i, end)
			}
		}
	}
	inCall := slices.Clone(marked)
	uses := map[string][]int{}
	for i, t := range f.toks {
		if t.kind == tokIdent {
			uses[t.text] = append(uses[t.text], i)
		}
	}
	for i, t := range f.toks {
		// A declaration with a value: a type, the name, then '='.
		if t.kind != tokIdent || !p.tok(i+1).is("=") || p.tok(i+2).is("=") || p.tok(i-1).kind != tokIdent && !p.tok(i-1).is("]") && !p.tok(i-1).is(">") {
			continue
		}
		registers := t.text == behaviorIDs
		if !registers {
			registers = len(uses[t.text]) > 1
			for _, use := range uses[t.text] {
				registers = registers && (use == i || inCall[use])
			}
		}
		if registers {
			mark(i+2, p.skipExpr(i+2))
		}
	}
	return marked
}

// registeringStatement reports whether the statement at i only registers NPC
// ids, a registration call or a loop over nothing but such statements, and
// returns the index after it.
func (p *javaParser) registeringStatement(i int) (int, bool) {
	t := p.tok(i)
	if t.ident("for") && p.tok(i+1).is("(") {
		body := p.f.match[i+1] + 1
		if !p.tok(body).is("{") {
			return p.registeringStatement(body)
		}
		end := p.f.match[body]
		for next := body + 1; next < end; {
			after, ok := p.registeringStatement(next)
			if !ok {
				return 0, false
			}
			next = after
		}
		return end + 1, true
	}
	if t.kind != tokIdent || !npcRegistrations[t.text] || !p.tok(i+1).is("(") {
		return 0, false
	}
	end := p.f.match[i+1] + 1
	if !p.tok(end).is(";") {
		return 0, false
	}
	return end + 1, true
}

// goNumber returns the canonical form of a Go number literal.
func goNumber(lit *ast.BasicLit) (string, bool) {
	text := strings.ReplaceAll(lit.Value, "_", "")
	switch lit.Kind {
	case token.INT:
		v, err := strconv.ParseUint(text, 0, 64)
		return strconv.FormatUint(v, 10), err == nil
	case token.FLOAT:
		v, err := strconv.ParseFloat(text, 64)
		return canonicalFloat(v), err == nil
	}
	return "", false
}

// countIDs counts the NPC id literals of files outside the event
// registrations.
func countIDs(files []*ast.File) map[string]int {
	registrations := goRegistrations(files)
	ids := map[string]int{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			if registrations[n] {
				return false
			}
			if lit, ok := n.(*ast.BasicLit); ok {
				if v, ok := goNumber(lit); ok && isNPCID(v) {
					ids[v]++
				}
			}
			return true
		})
	}
	return ids
}

// goRegistrations returns the nodes of files that only register NPC ids: a
// script.Bindings literal, the NPCs list of a Script literal, and the value
// or body of a constant, variable or parameterless function every use of which
// is inside one of those. Names are matched by spelling, so a name declared
// twice counts as registration only when no use of either is anything else.
func goRegistrations(files []*ast.File) map[ast.Node]bool {
	direct := map[ast.Node]bool{}
	declared := map[*ast.Ident]bool{}
	values := map[string][]ast.Node{}
	declare := func(name *ast.Ident, value ast.Node) {
		declared[name] = true
		values[name.Name] = append(values[name.Name], value)
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				switch typeName(n.Type) {
				case "Bindings":
					direct[n] = true
				case "Script":
					for _, elt := range n.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok {
							if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "NPCs" {
								direct[kv.Value] = true
							}
						}
					}
				}
			case *ast.FuncDecl:
				if n.Recv == nil && n.Body != nil && n.Type.Params.NumFields() == 0 {
					declare(n.Name, n.Body)
				}
			case *ast.ValueSpec:
				for i, name := range n.Names {
					if i < len(n.Values) {
						declare(name, n.Values[i])
					}
				}
			case *ast.AssignStmt:
				if n.Tok == token.DEFINE && len(n.Lhs) == len(n.Rhs) {
					for i, lhs := range n.Lhs {
						if name, ok := lhs.(*ast.Ident); ok {
							declare(name, n.Rhs[i])
						}
					}
				}
			}
			return true
		})
	}

	registering, other := map[string]bool{}, map[string]bool{}
	var walk func(root ast.Node, inside bool)
	walk = func(root ast.Node, inside bool) {
		ast.Inspect(root, func(n ast.Node) bool {
			if direct[n] && !inside {
				walk(n, true)
				return false
			}
			switch n := n.(type) {
			case *ast.SelectorExpr: // the selected name is no use of a declaration
				walk(n.X, inside)
				return false
			case *ast.Ident:
				switch {
				case declared[n]:
				case inside:
					registering[n.Name] = true
				default:
					other[n.Name] = true
				}
			}
			return true
		})
	}
	for _, file := range files {
		walk(file, false)
	}
	for name, nodes := range values {
		if registering[name] && !other[name] {
			for _, node := range nodes {
				direct[node] = true
			}
		}
	}
	return direct
}
