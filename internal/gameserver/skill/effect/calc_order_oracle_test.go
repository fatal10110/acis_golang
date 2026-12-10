package effect

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// TestCalculatorMatchesReferenceProbe replays every chain of
// testdata/calc_order.golden, the output of
// testdata/oracle/CalcOrderProbe.java (see the README there), and compares the
// result bit for bit: the phase and attach order of the modifiers, the base
// each one reads, and the order of the float operations inside each modifier
// and finalize step.
func TestCalculatorMatchesReferenceProbe(t *testing.T) {
	f, err := os.Open("testdata/calc_order.golden")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	rows := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		n := len(fields)
		if n < 4 || !strings.HasPrefix(fields[1], "base=") || fields[n-2] != "=" {
			t.Fatalf("malformed golden line %q", line)
		}
		base := oracleFloat(t, strings.TrimPrefix(fields[1], "base="))
		want := oracleFloat(t, fields[n-1])

		var (
			actor   stat.Actor
			builtin funcs.Func
			mods    = fields[2 : n-2]
		)
		if len(mods) > 0 {
			if spec, ok := strings.CutPrefix(mods[0], "builtin="); ok {
				builtin, actor = oracleBuiltin(t, spec)
				mods = mods[1:]
			}
		}
		c := NewCalculator(builtin)
		for _, m := range mods {
			c.AddMod(oracleMod(t, m))
		}

		if got := c.Calc(actor, base, nil, nil); got != want {
			t.Errorf("%s: Calc() = %v, want %v", fields[0], got, want)
		}
		rows++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 28 {
		t.Fatalf("golden has %d rows, want 28", rows)
	}
}

func oracleFloat(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// oracleMod parses one "<Op>:<value>[:fail]" or "Enchant:<level>" modifier.
func oracleMod(t *testing.T, s string) Mod {
	t.Helper()
	ops := map[string]Op{
		"Set": OpSet, "BaseMul": OpBaseMul, "BaseAdd": OpBaseAdd,
		"Mul": OpMul, "Div": OpDiv, "Add": OpAdd, "Sub": OpSub,
		"AddMul": OpAddMul, "SubDiv": OpSubDiv,
	}
	parts := strings.Split(s, ":")
	if parts[0] == "Enchant" {
		level, err := strconv.Atoi(parts[1])
		if err != nil {
			t.Fatal(err)
		}
		owner := ItemOwner{Inst: &item.Instance{ObjectID: 1, EnchantLevel: level}, Tmpl: &item.Template{}}
		return Mod{Stat: stat.PowerDefence, Op: OpEnchant, Owner: ModOwnerItem(owner)}
	}
	op, ok := ops[parts[0]]
	if !ok {
		t.Fatalf("unknown modifier %q", s)
	}
	m := Mod{Stat: stat.PowerDefence, Op: op, Value: oracleFloat(t, parts[1])}
	if len(parts) > 2 {
		m.Cond = failingCondition{}
	}
	return m
}

// oracleBuiltin parses "<name>,<attribute>,<levelMod>,<worn>".
func oracleBuiltin(t *testing.T, s string) (funcs.Func, stat.Actor) {
	t.Helper()
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		t.Fatalf("malformed builtin %q", s)
	}
	attribute, err := strconv.Atoi(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	actor := oracleActor{attribute: attribute, levelMod: oracleFloat(t, parts[2])}
	builtin, ok := map[string]funcs.Func{"matk": funcs.MAtkMod, "patk": funcs.PAtkMod, "mdef": funcs.MDefMod}[parts[0]]
	if !ok {
		t.Fatalf("unknown builtin %q", s)
	}
	if parts[3] == "1" {
		return builtin, oraclePlayer{actor}
	}
	return builtin, actor
}

type failingCondition struct{}

func (failingCondition) Test(stat.Actor, conditions.Actor, conditions.Skill) bool { return false }

// oracleActor is the creature a row's finalize step reads: one attribute
// stands for whichever of STR, INT or MEN that step uses.
type oracleActor struct {
	attribute int
	levelMod  float64
}

func (a oracleActor) STR() int          { return a.attribute }
func (a oracleActor) INT() int          { return a.attribute }
func (a oracleActor) MEN() int          { return a.attribute }
func (a oracleActor) CON() int          { return 0 }
func (a oracleActor) DEX() int          { return 0 }
func (a oracleActor) WIT() int          { return 0 }
func (a oracleActor) Level() int        { return 0 }
func (a oracleActor) LevelMod() float64 { return a.levelMod }
func (a oracleActor) IsSummon() bool    { return false }

// oraclePlayer is a player wearing every accessory.
type oraclePlayer struct{ oracleActor }

func (oraclePlayer) IsMageClass() bool            { return false }
func (oraclePlayer) HennaBonus(stat.Stat) float64 { return 0 }
func (oraclePlayer) HasEquipped(int) bool         { return true }
func (oraclePlayer) HasWeaponEquipped() bool      { return false }
