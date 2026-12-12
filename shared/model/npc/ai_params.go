package npc

import (
	"fmt"
	"strconv"
)

// AIParams are the name/value pairs of one <ai> block, kept as text. A
// template and a spawn entry each carry one; neither is written after
// load. The zero value is an empty set.
type AIParams map[string]string

// Int reads name as a decimal int32: an optional sign, then digits, in
// range. It returns def when name is absent and an error when the value is
// present but does not read as one.
func (p AIParams) Int(name string, def int32) (int32, error) {
	v, ok := p[name]
	if !ok {
		return def, nil
	}
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("npc: AI parameter %q: %w", name, err)
	}
	return int32(n), nil
}

// String returns the value of name, def when it is absent. A present empty
// value is returned as it is.
func (p AIParams) String(name, def string) string {
	if v, ok := p[name]; ok {
		return v
	}
	return def
}
