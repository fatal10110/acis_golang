package xml

import (
	"encoding/xml"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/zone"
)

type zoneFile struct {
	Zones []zoneElement `xml:"zone"`
}

type zoneElement struct {
	Attrs  []xml.Attr             `xml:",any,attr"`
	Nodes  []xmlread.PointElement `xml:"node"`
	Stats  []zoneStatElement      `xml:"stat"`
	Spawns []zoneSpawnElement     `xml:"spawn"`
}

// zoneSpawnElement is one <spawn> under a zone: a kind plus the coordinates
// it applies to, each an integer literal.
type zoneSpawnElement struct {
	Type string             `xml:"type,attr"`
	X    *xmlread.Literal32 `xml:"x,attr"`
	Y    *xmlread.Literal32 `xml:"y,attr"`
	Z    *xmlread.Literal32 `xml:"z,attr"`
}

type zoneStatElement struct {
	Name string `xml:"name,attr"`
	Val  string `xml:"val,attr"`
}

// zoneShape is what is read of a zone data file. A zone's name labels it for
// whoever reads the file, and a spawn element means something only under a
// type that has spawns: both are known and may be left unread.
var zoneShape = shape{children: map[string]shape{
	"zone": {attrs: []string{"id", "shape", "minZ", "maxZ", "rad", "name"}, children: map[string]shape{
		"node":  {attrs: []string{"x", "y"}},
		"stat":  {attrs: []string{"name", "val"}},
		"spawn": {attrs: []string{"type", "x", "y", "z"}},
	}},
}}

// zoneSettings reads each settings-taking type's <stat> values over the
// type's defaults, leaving any parse failure in set's sticky error. A type
// that is not here takes no settings and ignores its stats.
var zoneSettings = map[zone.Type]func(set *xmlread.Values) zone.Settings{
	zone.TypeBoss:           readBossSettings,
	zone.TypeCastleTeleport: readCastleTeleportSettings,
	zone.TypeCastle:         residenceSettings("castleId"),
	zone.TypeClanHall:       residenceSettings("clanHallId"),
	zone.TypeDamage:         readDamageSettings,
	zone.TypeEffect:         readEffectSettings,
	zone.TypeMotherTree:     readMotherTreeSettings,
	zone.TypeSiege:          readSiegeSettings,
	zone.TypeSwamp:          readSwampSettings,
	zone.TypeTown:           readTownSettings,
}

func readMotherTreeSettings(set *xmlread.Values) zone.Settings {
	s := zone.DefaultMotherTree()
	s.EnterMessage = set.IntDefault("enterMsgId", s.EnterMessage)
	s.LeaveMessage = set.IntDefault("leaveMsgId", s.LeaveMessage)
	s.MPBonus = set.IntDefault("MpRegenBonus", s.MPBonus)
	s.HPBonus = set.IntDefault("HpRegenBonus", s.HPBonus)
	s.AffectedRace = set.IntDefault("affectedRace", s.AffectedRace)
	return s
}

func readTownSettings(set *xmlread.Values) zone.Settings {
	s := zone.DefaultTown()
	s.TownID = set.IntDefault("townId", s.TownID)
	s.CastleID = set.IntDefault("castleId", s.CastleID)
	s.Peaceful = set.BoolDefault("isPeaceZone", s.Peaceful)
	return s
}

// readSiegeSettings links the battlefield to its castle or, when both are
// given, its clan hall.
func readSiegeSettings(set *xmlread.Values) zone.Settings {
	s := zone.DefaultSiege()
	for _, key := range []string{"castleId", "clanHallId"} {
		if set.Has(key) {
			s.ResidenceID = set.Int(key)
		}
	}
	return s
}

func residenceSettings(key string) func(set *xmlread.Values) zone.Settings {
	return func(set *xmlread.Values) zone.Settings {
		return zone.ResidenceSettings{ResidenceID: set.IntDefault(key, 0)}
	}
}

func readCastleTeleportSettings(set *xmlread.Values) zone.Settings {
	var s zone.CastleTeleportSettings
	s.CastleID = set.IntDefault("castleId", s.CastleID)
	s.ExitMinX = set.IntDefault("spawnMinX", s.ExitMinX)
	s.ExitMaxX = set.IntDefault("spawnMaxX", s.ExitMaxX)
	s.ExitMinY = set.IntDefault("spawnMinY", s.ExitMinY)
	s.ExitMaxY = set.IntDefault("spawnMaxY", s.ExitMaxY)
	s.ExitZ = set.IntDefault("spawnZ", s.ExitZ)
	return s
}

// readTrap overrides a trap's castle link and event trigger.
func readTrap(t *zone.TrapSettings, set *xmlread.Values) {
	t.CastleID = set.IntDefault("castleId", t.CastleID)
	t.EventID = set.IntDefault("eventId", t.EventID)
}

func readDamageSettings(set *xmlread.Values) zone.Settings {
	s := zone.DefaultDamage()
	readTrap(&s.TrapSettings, set)
	s.HPDamage = set.IntDefault("hpDamage", s.HPDamage)
	s.InitialDelay = millisDefault(set, "initialDelay", s.InitialDelay)
	s.ReuseDelay = millisDefault(set, "reuseDelay", s.ReuseDelay)
	return s
}

func readSwampSettings(set *xmlread.Values) zone.Settings {
	s := zone.DefaultSwamp()
	readTrap(&s.TrapSettings, set)
	s.MoveBonus = set.IntDefault("move_bonus", s.MoveBonus)
	return s
}

// readEffectSettings reads the skill list and target scope; an empty
// targetType keeps the default scope.
func readEffectSettings(set *xmlread.Values) zone.Settings {
	s := zone.DefaultEffect()
	s.Chance = set.IntDefault("chance", s.Chance)
	s.InitialDelay = millisDefault(set, "initialDelay", s.InitialDelay)
	s.ReuseDelay = millisDefault(set, "reuseDelay", s.ReuseDelay)
	s.DefaultStatus = set.BoolDefault("defaultStatus", s.DefaultStatus)
	skills, err := zone.ParseSkillRefs(set.StrDefault("skill", ""))
	if err != nil {
		set.Fail(err)
	}
	s.Skills = skills
	if raw := set.StrDefault("targetType", ""); raw != "" {
		s.Target = xmlread.Enum(set, "targetType", zone.ParseTargetScope)
	}
	return s
}

func readBossSettings(set *xmlread.Values) zone.Settings {
	var s zone.BossSettings
	s.InvadeWindow = millisDefault(set, "InvadeTime", s.InvadeWindow)
	s.OustLoc.X = set.IntDefault("oustX", s.OustLoc.X)
	s.OustLoc.Y = set.IntDefault("oustY", s.OustLoc.Y)
	s.OustLoc.Z = set.IntDefault("oustZ", s.OustLoc.Z)
	return s
}

// millisDefault reads a whole-millisecond delay at key, or def when absent.
func millisDefault(set *xmlread.Values, key string, def time.Duration) time.Duration {
	return time.Duration(set.IntDefault(key, int(def/time.Millisecond))) * time.Millisecond
}

// LoadZones parses every zone data file in dir into a region-attached zone
// index. Files are read in sorted name order, and the file's name decides
// the type of the zones in it; zones without an explicit id get sequential
// ids from a per-file counter that jumps to the next multiple of 1000 for
// each file.
//
// A file of an unknown type, or a zone that cannot be read, fails the load:
// no zone is left out and reported as a RejectedRow.
func LoadZones(dir string, opts ...Option) (*zone.Index, error) {
	o := newOptions(opts)
	docs, err := xmlread.ReadDir[zoneFile](dir, "zones", func(path string, dst any) error {
		return o.read(path, dst, zoneShape)
	})
	if err != nil {
		return nil, err
	}

	index := &zone.Index{}
	dynamicID := 0
	for _, doc := range docs {
		dynamicID = dynamicID/1000*1000 + 1000

		name := strings.TrimSuffix(filepath.Base(doc.Path), ".xml")
		typ, ok := zone.ParseType(name)
		if !ok {
			return nil, fmt.Errorf("xml: %s: unknown zone kind %q", doc.Path, name)
		}

		for i, el := range doc.Data.Zones {
			d, err := buildZone(typ, el, &dynamicID)
			if err != nil {
				return nil, fmt.Errorf("xml: %s: zone %d: %w", doc.Path, i, err)
			}
			index.Add(d, d.Form)
		}
	}
	return index, nil
}

func buildZone(typ zone.Type, el zoneElement, dynamicID *int) (*zone.Definition, error) {
	attrs := xmlread.NewValues(xmlread.Fold(el.Attrs), "zone")

	var id int
	if attrs.Has("id") {
		id = int(attrs.Int32("id"))
		if err := attrs.Err(); err != nil {
			return nil, err
		}
	} else {
		id = *dynamicID
		*dynamicID++
	}

	form, err := buildZoneForm(attrs, el.Nodes)
	if err != nil {
		return nil, fmt.Errorf("zone %d: %w", id, err)
	}
	d := &zone.Definition{Type: typ, ID: id, Form: form}

	// Stats fold into one map, exact-case keys, the last of a repeated name
	// winning (issue #4781): a differently cased initialDelay/reuseDelay is
	// ignored, a second skill stat replaces the first, and a malformed skill
	// entry fails the zone. No shipped zone repeats or re-cases a stat.
	if read, ok := zoneSettings[typ]; ok {
		stats := make(map[string]string, len(el.Stats))
		for _, stat := range el.Stats {
			stats[stat.Name] = stat.Val
		}
		set := xmlread.NewValues(stats, "settings")
		d.Settings = read(set)
		if err := set.Err(); err != nil {
			return nil, fmt.Errorf("zone %d: %w", id, err)
		}
	}

	// Spawn points only apply to types that carry them; other types'
	// files may hold stale spawn elements, which the contract ignores.
	if typ.HasSpawns() {
		for _, sp := range el.Spawns {
			if err := addZoneSpawn(&d.Spawns, sp); err != nil {
				return nil, fmt.Errorf("zone %d: %w", id, err)
			}
		}
	}
	return d, nil
}

// buildZoneForm builds the zone's shape. minZ, maxZ and a cylinder's rad
// are integer literals.
func buildZoneForm(attrs *xmlread.Values, nodeEls []xmlread.PointElement) (zone.Form, error) {
	shape := attrs.Str("shape")
	minZ := int(attrs.Int32Literal("minZ"))
	maxZ := int(attrs.Int32Literal("maxZ"))
	if err := attrs.Err(); err != nil {
		return nil, err
	}

	nodes := make([]location.Point, 0, len(nodeEls))
	for _, el := range nodeEls {
		point, err := el.Point()
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, point)
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("zone has no nodes")
	}

	switch shape {
	case "Cuboid":
		if len(nodes) != 2 {
			return nil, fmt.Errorf("cuboid zone wants 2 nodes, has %d", len(nodes))
		}
		return zone.NewCuboid(nodes[0].X, nodes[1].X, nodes[0].Y, nodes[1].Y, minZ, maxZ)
	case "NPoly":
		if len(nodes) <= 2 {
			return nil, fmt.Errorf("polygon zone wants more than 2 nodes, has %d", len(nodes))
		}
		return zone.NewPolygon(nodes, minZ, maxZ)
	case "Cylinder":
		if len(nodes) != 1 {
			return nil, fmt.Errorf("cylinder zone wants 1 node, has %d", len(nodes))
		}
		rad := int(attrs.Int32Literal("rad"))
		if err := attrs.Err(); err != nil {
			return nil, err
		}
		return zone.NewCylinder(nodes[0].X, nodes[0].Y, minZ, maxZ, rad)
	default:
		return nil, fmt.Errorf("unknown zone shape %q", shape)
	}
}

func addZoneSpawn(spawns *zone.Spawns, el zoneSpawnElement) error {
	kind, err := zone.ParseSpawnKind(el.Type)
	if err != nil {
		return err
	}
	if el.X == nil || el.Y == nil || el.Z == nil {
		return fmt.Errorf("x, y and z are required")
	}
	spawns.AddSpawn(kind, location.Location{X: int(*el.X), Y: int(*el.Y), Z: int(*el.Z)})
	return nil
}
