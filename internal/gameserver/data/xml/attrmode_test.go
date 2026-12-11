package xml

import (
	"encoding/xml"
	"fmt"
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
	"decimal64": func(raw string) (any, error) { return strconv.ParseInt(raw, 10, 64) },
	"literal32": func(raw string) (any, error) { return textfmt.DecodeInt32(raw) },
	"float64":   func(raw string) (any, error) { return strconv.ParseFloat(raw, 64) },
	"bool":      func(raw string) (any, error) { return strings.EqualFold(raw, "true"), nil },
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

// attrModeTable is the per-reader mode table of the readers only the loaders
// here have: the parse mode each reads in and the error prefix it adds. The
// shared readers are tested with their package.
var attrModeTable = []struct {
	reader, mode, errPrefix string
	read                    func(raw string) (any, error)
}{
	{"literal32", "literal32", "v: ", viaAttr[literal32](func(l literal32) int32 { return int32(l) })},
	{"floatAttr", "float64", "v: ", viaAttr[floatAttr](func(f floatAttr) float64 { return float64(f) })},
	{"boolAttr", "bool", "v: ", viaAttr[boolAttr](func(b boolAttr) bool { return bool(b) })},
	{"residenceAttrs.requiredInt", "decimal", "v: ", func(raw string) (any, error) { return residenceAttrs{"v": raw}.requiredInt("v") }},
	{"residenceAttrs.optionalInt64", "decimal64", "v: ", func(raw string) (any, error) {
		n, _, err := residenceAttrs{"v": raw}.optionalInt64("v")
		return n, err
	}},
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
