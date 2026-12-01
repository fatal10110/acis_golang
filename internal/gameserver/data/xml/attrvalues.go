package xml

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/textfmt"
)

// attrValues is a sticky-error reader over one element's attribute values
// after table substitution, keyed by attribute name. Every value is the raw
// string the data file carried, so each accessor parses as well as reads,
// in one of the parse modes of attrmode.go: it records the first failure
// internally instead of returning it, letting a builder read a long
// attribute list and check Err once at the end. Once an error is recorded,
// every later accessor is a no-op returning its default.
//
// An absent optional attribute takes the caller's default; a present one
// that fails to parse is an error, since a mangled number in a data file is
// corruption and must not silently read as the default.
type attrValues struct {
	vals   map[string]string
	prefix string
	err    error
}

// newAttrValues wraps vals for sticky-error reading. prefix identifies the
// element being built and is prepended to the first error recorded.
func newAttrValues(vals map[string]string, prefix string) *attrValues {
	return &attrValues{vals: vals, prefix: prefix}
}

// Err reports the first error recorded by any accessor call, if any.
func (a *attrValues) Err() error { return a.err }

// fail records err, prefixed, as a's first error if none is already set.
func (a *attrValues) fail(err error) {
	if a.err == nil {
		a.err = fmt.Errorf("%s: %w", a.prefix, err)
	}
}

// has reports whether key is present, regardless of any recorded error.
func (a *attrValues) has(key string) bool {
	_, ok := a.vals[key]
	return ok
}

// readAttr is the one read every accessor makes: the value at key parsed by
// parse. An absent key reads as def, recording a "required" error first
// when required is set; a value parse rejects records the error and reads
// as def. Once a has an error, every read returns def.
func readAttr[T any](a *attrValues, key string, parse func(string) (T, error), def T, required bool) T {
	if a.err != nil {
		return def
	}
	raw, ok := a.vals[key]
	if !ok {
		if required {
			a.fail(fmt.Errorf("attribute %q is required", key))
		}
		return def
	}
	v, err := parse(raw)
	if err != nil {
		a.fail(fmt.Errorf("attribute %q: %w", key, err))
		return def
	}
	return v
}

// rawString, rawBool and splitStrings are the parse modes that cannot fail.
func rawString(raw string) (string, error)      { return raw, nil }
func rawBool(raw string) (bool, error)          { return permissiveBool(raw), nil }
func splitStrings(raw string) ([]string, error) { return strings.Split(raw, ";"), nil }

// str returns the value at key, recording an error if key is absent.
func (a *attrValues) str(key string) string { return readAttr(a, key, rawString, "", true) }

// strDefault returns the value at key, or def if key is absent.
func (a *attrValues) strDefault(key, def string) string {
	return readAttr(a, key, rawString, def, false)
}

// int returns the value at key as a base-10 int, recording an error if key
// is absent or its value fails to parse.
func (a *attrValues) int(key string) int { return readAttr(a, key, parseDecimal, 0, true) }

// int32 returns the value at key as an int32, recording an error if key is
// absent, its value fails to parse, or it overflows int32.
func (a *attrValues) int32(key string) int32 {
	n := a.int(key)
	if n < math.MinInt32 || n > math.MaxInt32 {
		a.fail(fmt.Errorf("attribute %q: value %d overflows int32", key, n))
		return 0
	}
	return int32(n)
}

// boolDefault returns the value at key as a bool, or def if key is absent.
// Any spelling other than a case-insensitive "true" reads as false rather
// than an error: the shipped data files write booleans as "true"/"false",
// and a value outside that set is not treated as corruption.
func (a *attrValues) boolDefault(key string, def bool) bool {
	return readAttr(a, key, rawBool, def, false)
}

// boolean returns the value at key as a bool, recording an error if key is
// absent. A present value reads the same lax way boolDefault does.
func (a *attrValues) boolean(key string) bool { return readAttr(a, key, rawBool, false, true) }

// intDefault returns the value at key as a base-10 int, or def if key is
// absent.
func (a *attrValues) intDefault(key string, def int) int {
	return readAttr(a, key, parseDecimal, def, false)
}

// int32Default returns the value at key as an int32, or def if key is
// absent. A present-but-malformed or overflowing value is still an error.
func (a *attrValues) int32Default(key string, def int32) int32 {
	n := a.intDefault(key, int(def))
	if n < math.MinInt32 || n > math.MaxInt32 {
		a.fail(fmt.Errorf("attribute %q: value %d overflows int32", key, n))
		return def
	}
	return int32(n)
}

// int64Default returns the value at key as a base-10 int64, or def if key
// is absent. A present-but-malformed value is still an error.
func (a *attrValues) int64Default(key string, def int64) int64 {
	return readAttr(a, key, parseDecimal64, def, false)
}

// int64 returns the value at key as a base-10 int64, recording an error if
// key is absent or its value fails to parse.
func (a *attrValues) int64(key string) int64 { return readAttr(a, key, parseDecimal64, 0, true) }

// intArray returns the value at key split on ";" with each part read as a
// base-10 int, recording an error if key is absent or any part, including
// an empty one, fails to parse.
func (a *attrValues) intArray(key string) []int { return readAttr(a, key, parseInts, nil, true) }

// float64Array returns the value at key split on ";" with each part read as
// a float64, recording an error if key is absent or any part, including an
// empty one, fails to parse.
func (a *attrValues) float64Array(key string) []float64 {
	return readAttr(a, key, parseFloats, nil, true)
}

// strArray returns the value at key split on ";", recording an error if key
// is absent. Empty parts are kept.
func (a *attrValues) strArray(key string) []string {
	return readAttr(a, key, splitStrings, nil, true)
}

// gameDuration returns the value at key as a textfmt.ParseGameDuration
// duration, or 0 when key is absent or empty.
func (a *attrValues) gameDuration(key string) time.Duration {
	raw := a.strDefault(key, "")
	if a.err != nil || raw == "" {
		return 0
	}
	d, err := textfmt.ParseGameDuration(raw)
	if err != nil {
		a.fail(fmt.Errorf("%s: %w", key, err))
		return 0
	}
	return d
}

// int32Literal returns the value at key as an int32 integer literal (see
// textfmt.DecodeInt32), recording an error if key is absent or its value
// fails to parse.
func (a *attrValues) int32Literal(key string) int32 {
	return readAttr(a, key, parseLiteral32, 0, true)
}

// int32LiteralDefault returns the value at key as an int32, or def if key is
// absent. The value is parsed as an integer literal by textfmt.DecodeInt32,
// so "0x"/"#" hex and leading-zero octal are accepted.
func (a *attrValues) int32LiteralDefault(key string, def int32) int32 {
	return readAttr(a, key, parseLiteral32, def, false)
}

// float32Default returns the value at key as a float32, or def if key is
// absent.
func (a *attrValues) float32Default(key string, def float32) float32 {
	return readAttr(a, key, parseFloat32, def, false)
}

// float64 returns the value at key as a float64, recording an error if key
// is absent. Deliberately strict (issue #4779): surrounding white space or
// a "d"/"f" suffix is a parse error rather than read as the number, so a
// hand-edited value fails its skill instead of loading silently.
func (a *attrValues) float64(key string) float64 { return readAttr(a, key, parseFloat64, 0, true) }

// float64Default returns the value at key as a float64, or def if key is
// absent.
func (a *attrValues) float64Default(key string, def float64) float64 {
	return readAttr(a, key, parseFloat64, def, false)
}

// attrEnum returns the value at key parsed by parse, recording an error if
// key is absent or its value matches no known name. parse's error is
// recorded as is: it already names the value.
func attrEnum[E any](a *attrValues, key string, parse func(string) (E, error)) E {
	var zero E
	if a.err != nil {
		return zero
	}
	raw, ok := a.vals[key]
	if !ok {
		a.fail(fmt.Errorf("attribute %q is required", key))
		return zero
	}
	e, err := parse(raw)
	if err != nil {
		a.fail(err)
		return zero
	}
	return e
}

// attrEnumDefault is like attrEnum but returns def when key is absent. A
// present value matching no known name is still an error.
func attrEnumDefault[E any](a *attrValues, key string, parse func(string) (E, error), def E) E {
	if a.err != nil {
		return def
	}
	if _, ok := a.vals[key]; !ok {
		return def
	}
	return attrEnum(a, key, parse)
}
