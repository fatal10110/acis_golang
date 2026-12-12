package spawn

import (
	"strconv"
	"strings"
)

// SpawnTimeKind is a maker spawn-time kind.
type SpawnTimeKind uint8

// The spawn-time kinds; SpawnTimeNone is a maker with no valid spawn time.
const (
	SpawnTimeNone SpawnTimeKind = iota
	SpawnTimeHallBattleRoyal
	SpawnTimeHallFinal
	SpawnTimeHallDefend
	SpawnTimeHallAttack
	SpawnTimeSiege
	SpawnTimePCSiege
	SpawnTimeDoorOpen
)

var spawnTimeKinds = [...]struct {
	name string
	kind SpawnTimeKind
}{
	{"agit_battle_royal_start", SpawnTimeHallBattleRoyal},
	{"agit_final_start", SpawnTimeHallFinal},
	{"agit_defend_warfare_start", SpawnTimeHallDefend},
	{"agit_attack_warfare_start", SpawnTimeHallAttack},
	{"siege_warfare_start", SpawnTimeSiege},
	{"pc_siege_warfare_start", SpawnTimePCSiege},
	{"door_open", SpawnTimeDoorOpen},
}

// SpawnTime is a maker's spawnTime attribute as it loads (see
// ParseSpawnTime). The zero value is no spawn time.
type SpawnTime struct {
	Kind SpawnTimeKind
	// Params are the ';'-separated parameters inside the brackets; nil
	// when Kind is SpawnTimeNone.
	Params []string
	// residence is the residence id the first parameter names, when
	// hasResidence (see Maker.ResidenceParam).
	residence    int
	hasResidence bool
}

// ParseSpawnTime parses a spawnTime attribute such as
// "siege_warfare_start(7)". A value that does not split into a known kind
// and a parameter list counts as no spawn time.
func ParseSpawnTime(raw string) SpawnTime {
	parts := splitSpawnTime(raw)
	if len(parts) != 2 {
		return SpawnTime{}
	}
	kind := SpawnTimeKindOf(parts[0])
	if kind == SpawnTimeNone {
		return SpawnTime{}
	}
	st := SpawnTime{Kind: kind, Params: strings.Split(parts[1], ";")}
	st.residence, st.hasResidence = residenceParam(kind, st.Params[0])
	return st
}

// SpawnTimeOf returns the maker's spawn-time kind and its parameters.
func (m *Maker) SpawnTimeOf() (SpawnTimeKind, []string) {
	if m == nil {
		return SpawnTimeNone, nil
	}
	return m.SpawnTime.Kind, m.SpawnTime.Params
}

// SpawnTimeKindOf returns the spawn-time kind named name, ignoring case;
// SpawnTimeNone for an unknown name.
func SpawnTimeKindOf(name string) SpawnTimeKind {
	for _, k := range spawnTimeKinds {
		if strings.EqualFold(k.name, name) {
			return k.kind
		}
	}
	return SpawnTimeNone
}

// EventName is the maker's event: its event attribute, else the EventName
// of its maker memo, else empty.
func (m *Maker) EventName() string {
	if m == nil {
		return ""
	}
	if m.Event != "" {
		return m.Event
	}
	return m.AIParams["EventName"]
}

// OnStart reports whether the maker starts at boot: it has no event
// attribute, no spawn time, and its memo does not set on_start_spawn to 0.
func (m *Maker) OnStart() bool {
	if m == nil || m.Event != "" {
		return false
	}
	if m.SpawnTime.Kind != SpawnTimeNone {
		return false
	}
	if v, ok := m.AIParams["on_start_spawn"]; ok {
		if n, err := strconv.Atoi(v); err == nil && n == 0 {
			return false
		}
	}
	return true
}
