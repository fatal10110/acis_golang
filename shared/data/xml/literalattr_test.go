package xml

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// literalValues is the accepted-input table for an integer attribute, per
// grammar. "lit" is the reference's Integer.decode result and "dec" its
// Integer.parseInt result for the same input, both taken from a Java probe
// (OpenJDK 21.0.11); "ERR" means the reference threw. The rows are chosen
// so the two grammars disagree in both directions ("010", "08", "0x10"),
// which is what makes each field's case non-vacuous: a field wired to the
// wrong grammar fails at least three rows.
var literalValues = []struct {
	in, lit, dec string
	signed       bool // only run for fields where a negative value is legal
}{
	{in: "12", lit: "12", dec: "12"},
	{in: "+12", lit: "12", dec: "12"},
	{in: "010", lit: "8", dec: "10"},
	{in: "0x10", lit: "16", dec: "ERR"},
	{in: "0X10", lit: "16", dec: "ERR"},
	{in: "#10", lit: "16", dec: "ERR"},
	{in: "-0x10", lit: "-16", dec: "ERR", signed: true},
	{in: "08", lit: "ERR", dec: "8"},
	{in: "0b1", lit: "ERR", dec: "ERR"},
	{in: "0o10", lit: "ERR", dec: "ERR"},
	{in: "1_0", lit: "ERR", dec: "ERR"},
	{in: "0x+1", lit: "ERR", dec: "ERR"},
	{in: "", lit: "ERR", dec: "ERR"},
	{in: " 10 ", lit: "ERR", dec: "ERR"},
	{in: "2147483648", lit: "ERR", dec: "ERR"},
	{in: "0x80000000", lit: "ERR", dec: "ERR"},
	// Both grammars read ASCII digits only.
	{in: "\u0661\u0662", lit: "ERR", dec: "ERR"},
	{in: "\uFF11\uFF12", lit: "ERR", dec: "ERR"},
	{in: "0x\uFF11\uFF10", lit: "ERR", dec: "ERR"},
}

// probeInt returns the first candidate value for which found reports a hit.
// A loaded table is often keyed by the value under test, so the probe set
// is every value literalValues can produce.
func probeInt(found func(int) bool) (int, error) {
	for _, v := range []int{12, 8, 10, 16, -16} {
		if found(v) {
			return v, nil
		}
	}
	return 0, fmt.Errorf("no entry loaded under any expected value")
}

// noValue marks a field whose loaded value is not cheaply observable.
const noValue = -1 << 40

type literalField struct {
	name    string
	attr    string
	file    string // fixture file name inside a fresh dir; default fixture.xml
	doc     string // one %s where the attribute under test is written
	decimal bool   // the reference reads this one with Integer.parseInt
	signed  bool
	load    func(dir, path string) (int, error)
}

// TestIntAttrGrammarMatchesReferencePerField drives the integer attributes
// whose reference read is Integer.decode (and, as controls, ones it reads
// with Integer.parseInt) through their loader with each literalValues row,
// and requires the loaded value or the rejection the reference produces. A
// rejection must name the attribute and the file.
func TestIntAttrGrammarMatchesReferencePerField(t *testing.T) {
	t.Parallel()

	const square = `<node x="0" y="0"/><node x="100" y="0"/><node x="100" y="100"/><node x="0" y="100"/>`

	fields := []literalField{
		// teleports.xml, instantTeleports.xml: decimal controls.
		{name: "teleport list npcId", attr: "npcId", decimal: true, doc: `<list><telPosList %s><loc desc="a" priceId="57" priceCount="1" x="1" y="2" z="3"/></telPosList></list>`, load: func(dir, path string) (int, error) {
			table, err := LoadTeleports(path)
			if err != nil {
				return 0, err
			}
			return probeInt(func(v int) bool { _, ok := table[v]; return ok })
		}},
		{name: "instant teleport list npcId", attr: "npcId", decimal: true, doc: `<list><telPosList %s><loc x="1" y="2" z="3"/></telPosList></list>`, load: func(dir, path string) (int, error) {
			table, err := LoadInstantTeleports(path)
			if err != nil {
				return 0, err
			}
			return probeInt(func(v int) bool { _, ok := table[v]; return ok })
		}},

		// buyLists.xml
		{name: "buylist id", attr: "id", doc: `<list><buyList %s npcId="1"/></list>`, load: func(dir, path string) (int, error) {
			table, err := LoadBuyLists(path, nil)
			if err != nil {
				return 0, err
			}
			return probeInt(func(v int) bool { _, ok := table.Find(v); return ok })
		}},
		{name: "buylist npcId", attr: "npcId", doc: `<list><buyList id="1" %s/></list>`, load: func(dir, path string) (int, error) {
			table, err := LoadBuyLists(path, nil)
			if err != nil {
				return 0, err
			}
			l, _ := table.Find(1)
			return l.NPCID, nil
		}},

		// restartPointAreas.xml
		{name: "restart area minZ", attr: "minZ", signed: true, doc: `<list><area %s maxZ="100">` + square + `</area></list>`, load: func(dir, path string) (int, error) {
			table, err := LoadRestartPoints(path)
			if err != nil {
				return 0, err
			}
			lo, _ := restartZBand(table.Areas[0])
			return lo, nil
		}},
		{name: "restart area maxZ", attr: "maxZ", signed: true, doc: `<list><area minZ="-100" %s>` + square + `</area></list>`, load: func(dir, path string) (int, error) {
			table, err := LoadRestartPoints(path)
			if err != nil {
				return 0, err
			}
			_, hi := restartZBand(table.Areas[0])
			return hi, nil
		}},
		{name: "restart area node x", attr: "x", signed: true, doc: `<list><area minZ="-100" maxZ="100"><node %s y="0"/><node x="100" y="0"/><node x="100" y="100"/></area></list>`, load: func(dir, path string) (int, error) {
			_, err := LoadRestartPoints(path)
			return noValue, err
		}},
	}

	for _, f := range fields {
		for _, v := range literalValues {
			if v.signed && !f.signed {
				continue
			}
			want := v.lit
			if f.decimal {
				want = v.dec
			}
			t.Run(f.name+"/"+strconv.Quote(v.in), func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				file := f.file
				if file == "" {
					file = "fixture.xml"
				}
				path := filepath.Join(dir, file)
				attr := fmt.Sprintf(`%s=%q`, f.attr, v.in)
				writeXMLFixture(t, path, fmt.Sprintf(f.doc, attr))

				got, err := f.load(dir, path)
				if want == "ERR" {
					if err == nil {
						t.Fatalf("load(%s) = %d, want a rejection", attr, got)
					}
					named := regexp.MustCompile(`(^|[^A-Za-z0-9_])` + f.attr + `"?( is required|: )`)
					if msg := err.Error(); !named.MatchString(msg) || !strings.Contains(msg, path) {
						t.Fatalf("load(%s) error %q does not name attribute %q and file %q", attr, msg, f.attr, path)
					}
					return
				}
				if err != nil {
					t.Fatalf("load(%s) error: %v", attr, err)
				}
				if got == noValue {
					return
				}
				if strconv.Itoa(got) != want {
					t.Fatalf("load(%s) = %d, want %s", attr, got, want)
				}
			})
		}
	}
}
