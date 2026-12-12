package zone

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	zonedata "github.com/fatal10110/acis_golang/shared/model/zone"
)

// The zone data model; see shared/model/zone.
type (
	Form        = zonedata.Form
	Mark        = zonedata.Mark
	MarkPart    = zonedata.MarkPart
	Class       = zonedata.Class
	TargetScope = zonedata.TargetScope
	SkillRef    = zonedata.SkillRef
	SpawnKind   = zonedata.SpawnKind
	Spawns      = zonedata.Spawns
)

// The outline parts.
const (
	MarkFloor   = zonedata.MarkFloor
	MarkCeiling = zonedata.MarkCeiling
	MarkEdge    = zonedata.MarkEdge
)

// The occupant families.
const (
	ClassOther  = zonedata.ClassOther
	ClassNPC    = zonedata.ClassNPC
	ClassSummon = zonedata.ClassSummon
	ClassPlayer = zonedata.ClassPlayer
)

// The effect target scopes.
const (
	ScopePlayer   = zonedata.ScopePlayer
	ScopeSummon   = zonedata.ScopeSummon
	ScopePlayable = zonedata.ScopePlayable
	ScopeNPC      = zonedata.ScopeNPC
	ScopeCreature = zonedata.ScopeCreature
)

// The spawn point groups.
const (
	SpawnBanish     = zonedata.SpawnBanish
	SpawnChaotic    = zonedata.SpawnChaotic
	SpawnChallenger = zonedata.SpawnChallenger
	SpawnNormal     = zonedata.SpawnNormal
	SpawnOther      = zonedata.SpawnOther
	SpawnOwner      = zonedata.SpawnOwner
)

// Outline is zonedata.Outline.
func Outline(f Form) []Mark { return zonedata.Outline(f) }

// NewCuboid is zonedata.NewCuboid.
func NewCuboid(x1, x2, y1, y2, z1, z2 int) (Form, error) {
	return zonedata.NewCuboid(x1, x2, y1, y2, z1, z2)
}

// NewCylinder is zonedata.NewCylinder.
func NewCylinder(x, y, z1, z2, rad int) (Form, error) {
	return zonedata.NewCylinder(x, y, z1, z2, rad)
}

// NewPolygon is zonedata.NewPolygon.
func NewPolygon(nodes []location.Point, z1, z2 int) (Form, error) {
	return zonedata.NewPolygon(nodes, z1, z2)
}

// ParseTargetScope is zonedata.ParseTargetScope.
func ParseTargetScope(s string) (TargetScope, error) { return zonedata.ParseTargetScope(s) }
