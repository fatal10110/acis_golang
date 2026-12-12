// Package utf16 forwards to shared/commons/utf16, where client text is
// counted, cut and converted in UTF-16 code units.
package utf16

import shared "github.com/fatal10110/acis_golang/shared/commons/utf16"

// Len reports how many UTF-16 code units s encodes to.
func Len(s string) int { return shared.Len(s) }

// Units returns s as UTF-16 code units.
func Units(s string) []uint16 { return shared.Units(s) }

// String converts UTF-16 code units back to a string.
func String(units []uint16) string { return shared.String(units) }

// Cut returns the first n UTF-16 code units of s, or s when it is no longer.
func Cut(s string, n int) string { return shared.Cut(s, n) }
