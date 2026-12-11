package xmlread

import (
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/commons/textfmt"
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

func viaBag[T any](read func(a *Values) T) func(string) (any, error) {
	return func(raw string) (any, error) {
		a := NewValues(map[string]string{"v": raw}, "el")
		v := read(a)
		return v, a.Err()
	}
}

// attrModeTable is the per-reader mode table: every attribute reader front
// end of this package, the parse mode it reads in, and the error prefix it
// adds.
var attrModeTable = []struct {
	reader, mode, errPrefix string
	read                    func(raw string) (any, error)
}{
	{"Coord", "decimal", "v: ", viaAttr[Coord](func(c Coord) int { return int(c) })},
	{"Coord32", "decimal32", "v: ", viaAttr[Coord32](func(c Coord32) int32 { return int32(c) })},
	{"IntList", "ints", "v: ", viaAttr[IntList](func(l IntList) []int { return l })},
	{"Values.Str", "str", "", viaBag(func(a *Values) string { return a.Str("v") })},
	{"Values.StrDefault", "str", "", viaBag(func(a *Values) string { return a.StrDefault("v", "d") })},
	{"Values.Int", "decimal", `el: attribute "v": `, viaBag(func(a *Values) int { return a.Int("v") })},
	{"Values.IntDefault", "decimal", `el: attribute "v": `, viaBag(func(a *Values) int { return a.IntDefault("v", 9) })},
	{"Values.Int32", "decimal/int32", `el: attribute "v": `, viaBag(func(a *Values) int32 { return a.Int32("v") })},
	{"Values.Int32Default", "decimal/int32", `el: attribute "v": `, viaBag(func(a *Values) int32 { return a.Int32Default("v", 9) })},
	{"Values.Int64", "decimal64", `el: attribute "v": `, viaBag(func(a *Values) int64 { return a.Int64("v") })},
	{"Values.Int64Default", "decimal64", `el: attribute "v": `, viaBag(func(a *Values) int64 { return a.Int64Default("v", 9) })},
	{"Values.Int32Literal", "literal32", `el: attribute "v": `, viaBag(func(a *Values) int32 { return a.Int32Literal("v") })},
	{"Values.Int32LiteralDefault", "literal32", `el: attribute "v": `, viaBag(func(a *Values) int32 { return a.Int32LiteralDefault("v", 9) })},
	{"Values.Float32Default", "float32", `el: attribute "v": `, viaBag(func(a *Values) float32 { return a.Float32Default("v", 9) })},
	{"Values.Float64", "float64", `el: attribute "v": `, viaBag(func(a *Values) float64 { return a.Float64("v") })},
	{"Values.Float64Default", "float64", `el: attribute "v": `, viaBag(func(a *Values) float64 { return a.Float64Default("v", 9) })},
	{"Values.Bool", "bool", "", viaBag(func(a *Values) bool { return a.Bool("v") })},
	{"Values.BoolDefault", "bool", "", viaBag(func(a *Values) bool { return a.BoolDefault("v", true) })},
	{"Values.IntArray", "ints", `el: attribute "v": `, viaBag(func(a *Values) []int { return a.IntArray("v") })},
	{"Values.Float64Array", "floats", `el: attribute "v": `, viaBag(func(a *Values) []float64 { return a.Float64Array("v") })},
	{"Values.StrArray", "strs", "", viaBag(func(a *Values) []string { return a.StrArray("v") })},
	{"ParseIntsOrNil", "intsOrNil", "", func(raw string) (any, error) { return ParseIntsOrNil(raw) }},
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
		read     func(a *Values) any
		want     any
		required bool
	}{
		{"Str", func(a *Values) any { return a.Str("v") }, "", true},
		{"StrDefault", func(a *Values) any { return a.StrDefault("v", "d") }, "d", false},
		{"Int", func(a *Values) any { return a.Int("v") }, 0, true},
		{"IntDefault", func(a *Values) any { return a.IntDefault("v", 9) }, 9, false},
		{"Int32", func(a *Values) any { return a.Int32("v") }, int32(0), true},
		{"Int32Default", func(a *Values) any { return a.Int32Default("v", 9) }, int32(9), false},
		{"Int64", func(a *Values) any { return a.Int64("v") }, int64(0), true},
		{"Int64Default", func(a *Values) any { return a.Int64Default("v", 9) }, int64(9), false},
		{"Int32Literal", func(a *Values) any { return a.Int32Literal("v") }, int32(0), true},
		{"Int32LiteralDefault", func(a *Values) any { return a.Int32LiteralDefault("v", 9) }, int32(9), false},
		{"Float32Default", func(a *Values) any { return a.Float32Default("v", 9) }, float32(9), false},
		{"Float64", func(a *Values) any { return a.Float64("v") }, 0.0, true},
		{"Float64Default", func(a *Values) any { return a.Float64Default("v", 9) }, 9.0, false},
		{"Bool", func(a *Values) any { return a.Bool("v") }, false, true},
		{"BoolDefault", func(a *Values) any { return a.BoolDefault("v", true) }, true, false},
		{"IntArray", func(a *Values) any { return a.IntArray("v") }, []int(nil), true},
		{"Float64Array", func(a *Values) any { return a.Float64Array("v") }, []float64(nil), true},
		{"StrArray", func(a *Values) any { return a.StrArray("v") }, []string(nil), true},
	} {
		a := NewValues(map[string]string{}, "el")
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
