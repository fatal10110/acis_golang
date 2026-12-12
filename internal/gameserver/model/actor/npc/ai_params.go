package npc

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// resolveAIInt reads name from spawn first and tmpl second, falling back
// to def. The template value is parsed even when spawn shadows it, and a
// value that does not read as an int, in either set, gives def.
func resolveAIInt(spawn, tmpl AIParams, name string, def int32) int32 {
	fallback, err := tmpl.Int(name, def)
	if err != nil {
		return def
	}
	v, err := spawn.Int(name, fallback)
	if err != nil {
		return def
	}
	return v
}

// resolveAIString reads name from spawn first and tmpl second, falling
// back to def.
func resolveAIString(spawn, tmpl AIParams, name, def string) string {
	return spawn.String(name, tmpl.String(name, def))
}

// resolveAISkill reads name, resolved as resolveAIString does, as an
// "id-level" skill reference. ok is false when neither set holds name. A
// value with fewer than two '-'-separated fields, or a field that is not
// an int, is an error. Fields past the second are ignored. The parsed
// skill reference is not checked against the skill table.
func resolveAISkill(spawn, tmpl AIParams, name string) (ref skill.Ref, ok bool, err error) {
	v, found := spawn[name]
	if !found {
		v, found = tmpl[name]
	}
	if !found {
		return skill.Ref{}, false, nil
	}
	fields := strings.Split(v, "-")
	// Trailing empty fields do not count: "1-" has one field.
	for len(fields) > 0 && fields[len(fields)-1] == "" {
		fields = fields[:len(fields)-1]
	}
	if len(fields) < 2 {
		return skill.Ref{}, false, fmt.Errorf("npc: AI skill parameter %q: %q is not id-level", name, v)
	}
	id, err := strconv.ParseInt(fields[0], 10, 32)
	if err != nil {
		return skill.Ref{}, false, fmt.Errorf("npc: AI skill parameter %q: %w", name, err)
	}
	level, err := strconv.ParseInt(fields[1], 10, 32)
	if err != nil {
		return skill.Ref{}, false, fmt.Errorf("npc: AI skill parameter %q: %w", name, err)
	}
	return skill.Ref{ID: skill.ID(id), Level: int(level)}, true, nil
}
