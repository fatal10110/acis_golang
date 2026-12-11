package xmlread

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/shared/commons/textfmt"
)

// Attribute parse modes. Every attribute reader of the loaders reads a raw
// value through one of these, so a mode accepts and rejects the same input
// whichever reader front end it is reached by: the self-parsing attribute
// types a decoded element declares (Coord, IntList, ...), the Values bag
// over a folded attribute map, and a loader's own readers. No mode trims,
// and none accepts an empty value except where its doc says so.
//
//	mode            grammar                                      readers
//	ParseDecimal    base 10, optional sign, int range            Coord, Values.Int/Int32 (+Default)
//	ParseDecimal32  base 10, int32 range                         Coord32
//	ParseDecimal64  base 10, int64 range                         Values.Int64 (+Default)
//	ParseLiteral32  decimal, "0x"/"#" hex or leading-0 octal,    Values.Int32Literal (+Default)
//	                int32 range (textfmt.DecodeInt32)
//	ParseFloat64    strconv.ParseFloat, no "d"/"f" suffix        Values.Float64 (+Default)
//	ParseFloat32    strconv.ParseFloat at 32 bits                Values.Float32Default
//	PermissiveBool  case-insensitive "true" is true, any other   Values.Bool/BoolDefault
//	                value false; never fails
//	ParseInts       ";"-separated ParseDecimal parts; an empty   IntList, Values.IntArray
//	                value or part is an error
//	ParseIntsOrNil  ParseInts, but an empty value is a nil list
//	ParseFloats     ";"-separated ParseFloat64 parts; an empty   Values.Float64Array
//	                value or part is an error
//
// There is no strict bool mode: no loader rejects a malformed boolean.
// Composite values with a grammar of their own (spawn positions, trimmed
// "a,b" item pairs, whitespace-separated float tables, multisell npc lists)
// parse their parts themselves and are outside this table.

// ParseDecimal reads raw as a base-10 int.
func ParseDecimal(raw string) (int, error) { return strconv.Atoi(raw) }

// ParseDecimal32 reads raw as a base-10 int32.
func ParseDecimal32(raw string) (int32, error) {
	n, err := strconv.ParseInt(raw, 10, 32)
	return int32(n), err
}

// ParseDecimal64 reads raw as a base-10 int64.
func ParseDecimal64(raw string) (int64, error) { return strconv.ParseInt(raw, 10, 64) }

// ParseLiteral32 reads raw as an int32 integer literal.
func ParseLiteral32(raw string) (int32, error) { return textfmt.DecodeInt32(raw) }

// ParseFloat64 reads raw as a float64.
func ParseFloat64(raw string) (float64, error) { return strconv.ParseFloat(raw, 64) }

// ParseFloat32 reads raw as a float32.
func ParseFloat32(raw string) (float32, error) {
	n, err := strconv.ParseFloat(raw, 32)
	return float32(n), err
}

// PermissiveBool reads raw as true when it is a case-insensitive "true" and
// as false otherwise, never failing.
func PermissiveBool(raw string) bool {
	return strings.EqualFold(raw, "true")
}

// ParseInts splits raw on ";" and reads each part, untrimmed, as a base-10
// int; an empty part, so an empty raw too, is an error.
func ParseInts(raw string) ([]int, error) {
	return parseList(raw, ParseDecimal)
}

// ParseIntsOrNil is ParseInts, except that an empty raw is a nil list.
func ParseIntsOrNil(raw string) ([]int, error) {
	if raw == "" {
		return nil, nil
	}
	return ParseInts(raw)
}

// ParseFloats splits raw on ";" and reads each part, untrimmed, as a
// float64; an empty part, so an empty raw too, is an error.
func ParseFloats(raw string) ([]float64, error) {
	return parseList(raw, ParseFloat64)
}

// parseList splits raw on ";" and reads every part with parse, failing with
// the first part's error.
func parseList[T any](raw string, parse func(string) (T, error)) ([]T, error) {
	parts := strings.Split(raw, ";")
	out := make([]T, len(parts))
	for i, p := range parts {
		v, err := parse(p)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// ParseAttr reads attr with parse, naming the attribute in an error.
func ParseAttr[T any](attr xml.Attr, parse func(string) (T, error)) (T, error) {
	v, err := parse(attr.Value)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("%s: %w", attr.Name.Local, err)
	}
	return v, nil
}
