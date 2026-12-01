package xml

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/internal/commons/textfmt"
)

// Attribute parse modes. Every attribute reader of this package reads a raw
// value through one of these, so a mode accepts and rejects the same input
// whichever reader front end it is reached by: the self-parsing attribute
// types a decoded element declares (coord, literal32, boolAttr, ...), the
// attrValues bag over a folded attribute map, and the residenceAttrs map.
// No mode trims, and none accepts an empty value except where its doc says
// so.
//
//	mode            grammar                                      readers
//	parseDecimal    base 10, optional sign, int range            coord, dashPairAttr count, attrValues int/int32 (+Default), residenceAttrs.requiredInt, skill comma lists
//	parseDecimal32  base 10, int32 range                         coord32, dashPairAttr id, skill id and level counts
//	parseDecimal64  base 10, int64 range                         attrValues int64 (+Default), residenceAttrs.optionalInt64
//	parseLiteral32  decimal, "0x"/"#" hex or leading-0 octal,    literal32, attrValues int32Literal (+Default), canonicalizeLiteralAttrs
//	                int32 range (textfmt.DecodeInt32)
//	parseFloat64    strconv.ParseFloat, no "d"/"f" suffix        floatAttr, attrValues float64 (+Default)
//	parseFloat32    strconv.ParseFloat at 32 bits                attrValues float32Default
//	permissiveBool  case-insensitive "true" is true, any other   boolAttr, attrValues boolean/boolDefault
//	                value false; never fails
//	parseInts       ";"-separated parseDecimal parts; an empty   intListAttr, attrValues intArray
//	                value or part is an error
//	parseIntsOrNil  parseInts, but an empty value is a nil list  residence id and schedule lists
//	parseFloats     ";"-separated parseFloat64 parts; an empty   attrValues float64Array
//	                value or part is an error
//
// There is no strict bool mode: no loader of this package rejects a
// malformed boolean. Composite values with a grammar of their own (spawn
// positions, trimmed "a,b" item pairs, whitespace-separated float tables,
// multisell npc lists) parse their parts themselves and are outside this
// table.

func parseDecimal(raw string) (int, error) { return strconv.Atoi(raw) }

func parseDecimal32(raw string) (int32, error) {
	n, err := strconv.ParseInt(raw, 10, 32)
	return int32(n), err
}

func parseDecimal64(raw string) (int64, error) { return strconv.ParseInt(raw, 10, 64) }

func parseLiteral32(raw string) (int32, error) { return textfmt.DecodeInt32(raw) }

func parseFloat64(raw string) (float64, error) { return strconv.ParseFloat(raw, 64) }

func parseFloat32(raw string) (float32, error) {
	n, err := strconv.ParseFloat(raw, 32)
	return float32(n), err
}

// permissiveBool reads raw as true when it is a case-insensitive "true" and
// as false otherwise, never failing.
func permissiveBool(raw string) bool {
	return strings.EqualFold(raw, "true")
}

// parseInts splits raw on ";" and reads each part, untrimmed, as a base-10
// int; an empty part, so an empty raw too, is an error.
func parseInts(raw string) ([]int, error) {
	return parseList(raw, parseDecimal)
}

// parseIntsOrNil is parseInts, except that an empty raw is a nil list.
func parseIntsOrNil(raw string) ([]int, error) {
	if raw == "" {
		return nil, nil
	}
	return parseInts(raw)
}

// parseFloats splits raw on ";" and reads each part, untrimmed, as a
// float64; an empty part, so an empty raw too, is an error.
func parseFloats(raw string) ([]float64, error) {
	return parseList(raw, parseFloat64)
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

// unmarshalAttr reads attr with parse, naming the attribute in an error.
func unmarshalAttr[T any](attr xml.Attr, parse func(string) (T, error)) (T, error) {
	v, err := parse(attr.Value)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("%s: %w", attr.Name.Local, err)
	}
	return v, nil
}
