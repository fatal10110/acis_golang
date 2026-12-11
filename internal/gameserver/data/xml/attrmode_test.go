package xml

import (
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/commons/textfmt"
	"github.com/fatal10110/acis_golang/shared/data/xmlread"
)

// attrModeCorpus covers each parse mode's edges: empty, padding, sign,
// integer-literal prefixes, int32/int64 bounds, float suffixes, bool
// spellings and list separators.
var attrModeCorpus = []string{
	"", " ", "0", "7", "-7", "+7", " 7", "7 ", "010", "08", "0x1F", "0X1f", "#1f", "-0x10", "0x",
	"2147483647", "2147483648", "-2147483648", "-2147483649", "9223372036854775807", "9223372036854775808",
	"1.5", "-0.25", "1e3", "1.5d", "1.5f", "NaN", "Inf", "3.5e38", "1e400",
	"true", "TRUE", "True", " true", "false", "yes", "1",
	"1;2", "1;;2", ";", "1;", "1; 2", "0x1;2", "1.5;2", "a", "a;b",
}

// preRefactor is the grammar each reader had before the readers shared the
// parse modes, written against the standard library directly.
var preRefactor = map[string]func(raw string) (any, error){
	"decimal":   func(raw string) (any, error) { return strconv.Atoi(raw) },
	"decimal32": func(raw string) (any, error) { n, err := strconv.ParseInt(raw, 10, 32); return int32(n), err },
	"decimal64": func(raw string) (any, error) { return strconv.ParseInt(raw, 10, 64) },
	"literal32": func(raw string) (any, error) { return textfmt.DecodeInt32(raw) },
	"float64":   func(raw string) (any, error) { return strconv.ParseFloat(raw, 64) },
	"float32":   func(raw string) (any, error) { n, err := strconv.ParseFloat(raw, 32); return float32(n), err },
	"bool":      func(raw string) (any, error) { return strings.EqualFold(raw, "true"), nil },
	"str":       func(raw string) (any, error) { return raw, nil },
	"strs":      func(raw string) (any, error) { return strings.Split(raw, ";"), nil },
	"decimal/int32": func(raw string) (any, error) {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return 0, err
		}
		if n < math.MinInt32 || n > math.MaxInt32 {
			return 0, fmt.Errorf("value %d overflows int32", n)
		}
		return int32(n), nil
	},
	"ints": func(raw string) (any, error) {
		var out []int
		for _, p := range strings.Split(raw, ";") {
			n, err := strconv.Atoi(p)
			if err != nil {
				return nil, err
			}
			out = append(out, n)
		}
		return out, nil
	},
	"intsOrNil": func(raw string) (any, error) {
		if raw == "" {
			return []int(nil), nil
		}
		var out []int
		for _, p := range strings.Split(raw, ";") {
			n, err := strconv.Atoi(p)
			if err != nil {
				return nil, err
			}
			out = append(out, n)
		}
		return out, nil
	},
	"floats": func(raw string) (any, error) {
		var out []float64
		for _, p := range strings.Split(raw, ";") {
			n, err := strconv.ParseFloat(p, 64)
			if err != nil {
				return nil, err
			}
			out = append(out, n)
		}
		return out, nil
	},
}

func viaAttr[T any, P interface {
	*T
	UnmarshalXMLAttr(xml.Attr) error
}, V any](conv func(T) V,
) func(string) (any, error) {
	return func(raw string) (any, error) {
		var v T
		err := P(&v).UnmarshalXMLAttr(xml.Attr{Name: xml.Name{Local: "v"}, Value: raw})
		return conv(v), err
	}
}

func viaBag[T any](read func(a *attrValues) T) func(string) (any, error) {
	return func(raw string) (any, error) {
		a := newAttrValues(map[string]string{"v": raw}, "el")
		v := read(a)
		return v, a.Err()
	}
}

// attrModeTable is the per-reader mode table: every attribute reader front
// end, the parse mode it reads in, and the error prefix it adds.
var attrModeTable = []struct {
	reader, mode, errPrefix string
	read                    func(raw string) (any, error)
}{
	{"coord", "decimal", "v: ", viaAttr[coord](func(c coord) int { return int(c) })},
	{"coord32", "decimal32", "v: ", viaAttr[coord32](func(c coord32) int32 { return int32(c) })},
	{"literal32", "literal32", "v: ", viaAttr[literal32](func(l literal32) int32 { return int32(l) })},
	{"floatAttr", "float64", "v: ", viaAttr[floatAttr](func(f floatAttr) float64 { return float64(f) })},
	{"boolAttr", "bool", "v: ", viaAttr[boolAttr](func(b boolAttr) bool { return bool(b) })},
	{"intListAttr", "ints", "v: ", viaAttr[intListAttr](func(l intListAttr) []int { return l })},
	{"attrValues.str", "str", "", viaBag(func(a *attrValues) string { return a.str("v") })},
	{"attrValues.strDefault", "str", "", viaBag(func(a *attrValues) string { return a.strDefault("v", "d") })},
	{"attrValues.int", "decimal", `el: attribute "v": `, viaBag(func(a *attrValues) int { return a.int("v") })},
	{"attrValues.intDefault", "decimal", `el: attribute "v": `, viaBag(func(a *attrValues) int { return a.intDefault("v", 9) })},
	{"attrValues.int32", "decimal/int32", `el: attribute "v": `, viaBag(func(a *attrValues) int32 { return a.int32("v") })},
	{"attrValues.int32Default", "decimal/int32", `el: attribute "v": `, viaBag(func(a *attrValues) int32 { return a.int32Default("v", 9) })},
	{"attrValues.int64", "decimal64", `el: attribute "v": `, viaBag(func(a *attrValues) int64 { return a.int64("v") })},
	{"attrValues.int64Default", "decimal64", `el: attribute "v": `, viaBag(func(a *attrValues) int64 { return a.int64Default("v", 9) })},
	{"attrValues.int32Literal", "literal32", `el: attribute "v": `, viaBag(func(a *attrValues) int32 { return a.int32Literal("v") })},
	{"attrValues.int32LiteralDefault", "literal32", `el: attribute "v": `, viaBag(func(a *attrValues) int32 { return a.int32LiteralDefault("v", 9) })},
	{"attrValues.float32Default", "float32", `el: attribute "v": `, viaBag(func(a *attrValues) float32 { return a.float32Default("v", 9) })},
	{"attrValues.float64", "float64", `el: attribute "v": `, viaBag(func(a *attrValues) float64 { return a.float64("v") })},
	{"attrValues.float64Default", "float64", `el: attribute "v": `, viaBag(func(a *attrValues) float64 { return a.float64Default("v", 9) })},
	{"attrValues.boolean", "bool", "", viaBag(func(a *attrValues) bool { return a.boolean("v") })},
	{"attrValues.boolDefault", "bool", "", viaBag(func(a *attrValues) bool { return a.boolDefault("v", true) })},
	{"attrValues.intArray", "ints", `el: attribute "v": `, viaBag(func(a *attrValues) []int { return a.intArray("v") })},
	{"attrValues.float64Array", "floats", `el: attribute "v": `, viaBag(func(a *attrValues) []float64 { return a.float64Array("v") })},
	{"attrValues.strArray", "strs", "", viaBag(func(a *attrValues) []string { return a.strArray("v") })},
	{"residenceAttrs.requiredInt", "decimal", "v: ", func(raw string) (any, error) { return residenceAttrs{"v": raw}.requiredInt("v") }},
	{"residenceAttrs.optionalInt64", "decimal64", "v: ", func(raw string) (any, error) {
		n, _, err := residenceAttrs{"v": raw}.optionalInt64("v")
		return n, err
	}},
	{"residence id list", "intsOrNil", "", func(raw string) (any, error) { return xmlread.ParseIntsOrNil(raw) }},
	{"canonicalizeLiteralAttrs", "literal32", "v: ", func(raw string) (any, error) {
		vals := map[string]string{"v": raw}
		if err := canonicalizeLiteralAttrs(vals, "v"); err != nil {
			return nil, err
		}
		n, err := strconv.Atoi(vals["v"])
		return int32(n), err
	}},
}

// TestAttrReadersMatchPreRefactorGrammar: every attribute reader accepts
// and rejects exactly what its parse mode's pre-refactor grammar did, reads
// the same value, and wraps the same error.
func TestAttrReadersMatchPreRefactorGrammar(t *testing.T) {
	t.Parallel()
	for _, rc := range attrModeTable {
		oracle, ok := preRefactor[rc.mode]
		if !ok {
			t.Fatalf("%s: no grammar for mode %q", rc.reader, rc.mode)
		}
		for _, raw := range attrModeCorpus {
			want, wantErr := oracle(raw)
			got, err := rc.read(raw)
			if (err != nil) != (wantErr != nil) {
				t.Errorf("%s(%q): err = %v, want %v", rc.reader, raw, err, wantErr)
				continue
			}
			if err != nil {
				if err.Error() != rc.errPrefix+wantErr.Error() {
					t.Errorf("%s(%q): err = %q, want %q", rc.reader, raw, err, rc.errPrefix+wantErr.Error())
				}
				continue
			}
			if fmt.Sprintf("%#v", got) != fmt.Sprintf("%#v", want) {
				t.Errorf("%s(%q) = %#v, want %#v", rc.reader, raw, got, want)
			}
		}
	}
}

// TestAttrValuesAbsentKey: a required accessor records the missing
// attribute and an optional one reads its default, in every parse mode.
func TestAttrValuesAbsentKey(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		read     func(a *attrValues) any
		want     any
		required bool
	}{
		{"str", func(a *attrValues) any { return a.str("v") }, "", true},
		{"strDefault", func(a *attrValues) any { return a.strDefault("v", "d") }, "d", false},
		{"int", func(a *attrValues) any { return a.int("v") }, 0, true},
		{"intDefault", func(a *attrValues) any { return a.intDefault("v", 9) }, 9, false},
		{"int32", func(a *attrValues) any { return a.int32("v") }, int32(0), true},
		{"int32Default", func(a *attrValues) any { return a.int32Default("v", 9) }, int32(9), false},
		{"int64", func(a *attrValues) any { return a.int64("v") }, int64(0), true},
		{"int64Default", func(a *attrValues) any { return a.int64Default("v", 9) }, int64(9), false},
		{"int32Literal", func(a *attrValues) any { return a.int32Literal("v") }, int32(0), true},
		{"int32LiteralDefault", func(a *attrValues) any { return a.int32LiteralDefault("v", 9) }, int32(9), false},
		{"float32Default", func(a *attrValues) any { return a.float32Default("v", 9) }, float32(9), false},
		{"float64", func(a *attrValues) any { return a.float64("v") }, 0.0, true},
		{"float64Default", func(a *attrValues) any { return a.float64Default("v", 9) }, 9.0, false},
		{"boolean", func(a *attrValues) any { return a.boolean("v") }, false, true},
		{"boolDefault", func(a *attrValues) any { return a.boolDefault("v", true) }, true, false},
		{"intArray", func(a *attrValues) any { return a.intArray("v") }, []int(nil), true},
		{"float64Array", func(a *attrValues) any { return a.float64Array("v") }, []float64(nil), true},
		{"strArray", func(a *attrValues) any { return a.strArray("v") }, []string(nil), true},
	} {
		a := newAttrValues(map[string]string{}, "el")
		got := tc.read(a)
		if fmt.Sprintf("%#v", got) != fmt.Sprintf("%#v", tc.want) {
			t.Errorf("%s: absent = %#v, want %#v", tc.name, got, tc.want)
		}
		wantErr := ""
		if tc.required {
			wantErr = `el: attribute "v" is required`
		}
		if gotErr := fmt.Sprint(a.Err()); (a.Err() == nil) == tc.required || (tc.required && gotErr != wantErr) {
			t.Errorf("%s: absent err = %v, want %q", tc.name, a.Err(), wantErr)
		}
	}
}
