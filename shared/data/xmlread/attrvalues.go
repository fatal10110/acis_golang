package xmlread

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/shared/commons/textfmt"
)

// Values is a sticky-error reader over one element's attribute values after
// table substitution, keyed by attribute name. Every value is the raw string
// the data file carried, so each accessor parses as well as reads, in one of
// the parse modes of this package: it records the first failure internally
// instead of returning it, letting a builder read a long attribute list and
// check Err once at the end. Once an error is recorded, every later accessor
// is a no-op returning its default.
//
// An absent optional attribute takes the caller's default; a present one
// that fails to parse is an error, since a mangled number in a data file is
// corruption and must not silently read as the default.
type Values struct {
	// Vals is the attribute values by name.
	Vals map[string]string
	// Prefix identifies the element being built. It is prepended to the
	// first error recorded.
	Prefix string
	err    error
}

// NewValues wraps vals for sticky-error reading under prefix.
func NewValues(vals map[string]string, prefix string) *Values {
	return &Values{Vals: vals, Prefix: prefix}
}

// Err reports the first error recorded by any accessor call, if any.
func (a *Values) Err() error { return a.err }

// Fail records err, prefixed, as a's first error if none is already set.
func (a *Values) Fail(err error) {
	if a.err == nil {
		a.err = fmt.Errorf("%s: %w", a.Prefix, err)
	}
}

// Has reports whether key is present, regardless of any recorded error.
func (a *Values) Has(key string) bool {
	_, ok := a.Vals[key]
	return ok
}

// readAttr is the one read every accessor makes: the value at key parsed by
// parse. An absent key reads as def, recording a "required" error first
// when required is set; a value parse rejects records the error and reads
// as def. Once a has an error, every read returns def.
func readAttr[T any](a *Values, key string, parse func(string) (T, error), def T, required bool) T {
	if a.err != nil {
		return def
	}
	raw, ok := a.Vals[key]
	if !ok {
		if required {
			a.Fail(fmt.Errorf("attribute %q is required", key))
		}
		return def
	}
	v, err := parse(raw)
	if err != nil {
		a.Fail(fmt.Errorf("attribute %q: %w", key, err))
		return def
	}
	return v
}

// rawString, rawBool and splitStrings are the parse modes that cannot fail.
func rawString(raw string) (string, error)      { return raw, nil }
func rawBool(raw string) (bool, error)          { return PermissiveBool(raw), nil }
func splitStrings(raw string) ([]string, error) { return strings.Split(raw, ";"), nil }

// Str returns the value at key, recording an error if key is absent.
func (a *Values) Str(key string) string { return readAttr(a, key, rawString, "", true) }

// StrDefault returns the value at key, or def if key is absent.
func (a *Values) StrDefault(key, def string) string {
	return readAttr(a, key, rawString, def, false)
}

// Int returns the value at key as a base-10 int, recording an error if key
// is absent or its value fails to parse.
func (a *Values) Int(key string) int { return readAttr(a, key, ParseDecimal, 0, true) }

// Int32 returns the value at key as an int32, recording an error if key is
// absent, its value fails to parse, or it overflows int32.
func (a *Values) Int32(key string) int32 {
	n := a.Int(key)
	if n < math.MinInt32 || n > math.MaxInt32 {
		a.Fail(fmt.Errorf("attribute %q: value %d overflows int32", key, n))
		return 0
	}
	return int32(n)
}

// BoolDefault returns the value at key as a bool, or def if key is absent.
// Any spelling other than a case-insensitive "true" reads as false rather
// than an error: the shipped data files write booleans as "true"/"false",
// and a value outside that set is not treated as corruption.
func (a *Values) BoolDefault(key string, def bool) bool {
	return readAttr(a, key, rawBool, def, false)
}

// Bool returns the value at key as a bool, recording an error if key is
// absent. A present value reads the same lax way BoolDefault does.
func (a *Values) Bool(key string) bool { return readAttr(a, key, rawBool, false, true) }

// IntDefault returns the value at key as a base-10 int, or def if key is
// absent.
func (a *Values) IntDefault(key string, def int) int {
	return readAttr(a, key, ParseDecimal, def, false)
}

// Int32Default returns the value at key as an int32, or def if key is
// absent. A present-but-malformed or overflowing value is still an error.
func (a *Values) Int32Default(key string, def int32) int32 {
	n := a.IntDefault(key, int(def))
	if n < math.MinInt32 || n > math.MaxInt32 {
		a.Fail(fmt.Errorf("attribute %q: value %d overflows int32", key, n))
		return def
	}
	return int32(n)
}

// Int64Default returns the value at key as a base-10 int64, or def if key
// is absent. A present-but-malformed value is still an error.
func (a *Values) Int64Default(key string, def int64) int64 {
	return readAttr(a, key, ParseDecimal64, def, false)
}

// Int64 returns the value at key as a base-10 int64, recording an error if
// key is absent or its value fails to parse.
func (a *Values) Int64(key string) int64 { return readAttr(a, key, ParseDecimal64, 0, true) }

// IntArray returns the value at key split on ";" with each part read as a
// base-10 int, recording an error if key is absent or any part, including
// an empty one, fails to parse.
func (a *Values) IntArray(key string) []int { return readAttr(a, key, ParseInts, nil, true) }

// Float64Array returns the value at key split on ";" with each part read as
// a float64, recording an error if key is absent or any part, including an
// empty one, fails to parse.
func (a *Values) Float64Array(key string) []float64 {
	return readAttr(a, key, ParseFloats, nil, true)
}

// StrArray returns the value at key split on ";", recording an error if key
// is absent. Empty parts are kept.
func (a *Values) StrArray(key string) []string {
	return readAttr(a, key, splitStrings, nil, true)
}

// GameDuration returns the value at key as a textfmt.ParseGameDuration
// duration, or 0 when key is absent or empty.
func (a *Values) GameDuration(key string) time.Duration {
	raw := a.StrDefault(key, "")
	if a.err != nil || raw == "" {
		return 0
	}
	d, err := textfmt.ParseGameDuration(raw)
	if err != nil {
		a.Fail(fmt.Errorf("%s: %w", key, err))
		return 0
	}
	return d
}

// Int32Literal returns the value at key as an int32 integer literal (see
// textfmt.DecodeInt32), recording an error if key is absent or its value
// fails to parse.
func (a *Values) Int32Literal(key string) int32 {
	return readAttr(a, key, ParseLiteral32, 0, true)
}

// Int32LiteralDefault returns the value at key as an int32, or def if key is
// absent. The value is parsed as an integer literal by textfmt.DecodeInt32,
// so "0x"/"#" hex and leading-zero octal are accepted.
func (a *Values) Int32LiteralDefault(key string, def int32) int32 {
	return readAttr(a, key, ParseLiteral32, def, false)
}

// Float32Default returns the value at key as a float32, or def if key is
// absent.
func (a *Values) Float32Default(key string, def float32) float32 {
	return readAttr(a, key, ParseFloat32, def, false)
}

// Float64 returns the value at key as a float64, recording an error if key
// is absent. Deliberately strict (issue #4779): surrounding white space or
// a "d"/"f" suffix is a parse error rather than read as the number, so a
// hand-edited value fails its skill instead of loading silently.
func (a *Values) Float64(key string) float64 { return readAttr(a, key, ParseFloat64, 0, true) }

// Float64Default returns the value at key as a float64, or def if key is
// absent.
func (a *Values) Float64Default(key string, def float64) float64 {
	return readAttr(a, key, ParseFloat64, def, false)
}

// Enum returns the value at key parsed by parse, recording an error if
// key is absent or its value matches no known name. parse's error is
// recorded as is: it already names the value.
func Enum[E any](a *Values, key string, parse func(string) (E, error)) E {
	var zero E
	if a.err != nil {
		return zero
	}
	raw, ok := a.Vals[key]
	if !ok {
		a.Fail(fmt.Errorf("attribute %q is required", key))
		return zero
	}
	e, err := parse(raw)
	if err != nil {
		a.Fail(err)
		return zero
	}
	return e
}

// EnumDefault is like Enum but returns def when key is absent. A
// present value matching no known name is still an error.
func EnumDefault[E any](a *Values, key string, parse func(string) (E, error), def E) E {
	if a.err != nil {
		return def
	}
	if _, ok := a.Vals[key]; !ok {
		return def
	}
	return Enum(a, key, parse)
}
