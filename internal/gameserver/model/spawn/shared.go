package spawn

import "github.com/fatal10110/acis_golang/shared/model/spawn"

// The spawnlist data model; see shared/model/spawn.
type (
	Position      = spawn.Position
	Private       = spawn.Private
	Entry         = spawn.Entry
	Maker         = spawn.Maker
	Node          = spawn.Node
	Territory     = spawn.Territory
	Table         = spawn.Table
	Terrain       = spawn.Terrain
	SpawnTimeKind = spawn.SpawnTimeKind
	SpawnTime     = spawn.SpawnTime
)

// The spawn-time kinds.
const (
	SpawnTimeNone            = spawn.SpawnTimeNone
	SpawnTimeHallBattleRoyal = spawn.SpawnTimeHallBattleRoyal
	SpawnTimeHallFinal       = spawn.SpawnTimeHallFinal
	SpawnTimeHallDefend      = spawn.SpawnTimeHallDefend
	SpawnTimeHallAttack      = spawn.SpawnTimeHallAttack
	SpawnTimeSiege           = spawn.SpawnTimeSiege
	SpawnTimePCSiege         = spawn.SpawnTimePCSiege
	SpawnTimeDoorOpen        = spawn.SpawnTimeDoorOpen
)

// ErrTerritoryBuild is spawn.ErrTerritoryBuild.
var ErrTerritoryBuild = spawn.ErrTerritoryBuild

// NewEntry is spawn.NewEntry.
func NewEntry(e Entry, multiplier float64) Entry { return spawn.NewEntry(e, multiplier) }

// NewMaker is spawn.NewMaker.
func NewMaker(m Maker, multiplier float64) *Maker { return spawn.NewMaker(m, multiplier) }

// NewTable is spawn.NewTable.
func NewTable(territories []*Territory, makers []*Maker) (*Table, error) {
	return spawn.NewTable(territories, makers)
}

// NewTerritory is spawn.NewTerritory.
func NewTerritory(name string, minZ, maxZ int, nodes []Node) (*Territory, error) {
	return spawn.NewTerritory(name, minZ, maxZ, nodes)
}

// ParseSpawnTime is spawn.ParseSpawnTime.
func ParseSpawnTime(raw string) SpawnTime { return spawn.ParseSpawnTime(raw) }

// SpawnTimeKindOf is spawn.SpawnTimeKindOf.
func SpawnTimeKindOf(name string) SpawnTimeKind { return spawn.SpawnTimeKindOf(name) }
