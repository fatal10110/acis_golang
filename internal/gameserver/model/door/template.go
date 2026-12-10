package door

import shareddoor "github.com/fatal10110/acis_golang/shared/model/door"

// The static door data is declared in shared/model/door, which imports no
// actor, so that geodata can shape a closed door without one.
type (
	// Template is one static door entry from doors.xml.
	Template = shareddoor.Template
	// Table stores door templates keyed by door id.
	Table = shareddoor.Table
	// Kind classifies a door template as a regular door or a wall.
	Kind = shareddoor.Kind
	// OpenKind classifies what opens a door.
	OpenKind = shareddoor.OpenKind
)

// The door kinds.
const (
	KindDoor = shareddoor.KindDoor
	KindWall = shareddoor.KindWall
)

// What opens a door.
const (
	OpenClick = shareddoor.OpenClick
	OpenTime  = shareddoor.OpenTime
	OpenSkill = shareddoor.OpenSkill
	OpenNPC   = shareddoor.OpenNPC
)

// ParseKind maps a door's XML type spelling onto its Kind.
func ParseKind(s string) (Kind, error) { return shareddoor.ParseKind(s) }

// ParseOpenKind maps a door's XML openType spelling onto its OpenKind.
func ParseOpenKind(s string) (OpenKind, error) { return shareddoor.ParseOpenKind(s) }

// NewTable builds a door table and rejects duplicate ids.
func NewTable(templates []*Template) (*Table, error) { return shareddoor.NewTable(templates) }
