package xml

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/actor/player"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/restart"
)

type restartFile struct {
	Areas  []restartAreaElement  `xml:"area"`
	Points []restartPointElement `xml:"point"`
}

type restartAreaElement struct {
	MinZ     *xmlread.Literal32          `xml:"minZ,attr"`
	MaxZ     *xmlread.Literal32          `xml:"maxZ,attr"`
	Nodes    []xmlread.PointElement      `xml:"node"`
	Restarts []restartRestrictionElement `xml:"restart"`
}

type restartRestrictionElement struct {
	Race string `xml:"race,attr"`
	Zone string `xml:"zone,attr"`
}

type restartPointElement struct {
	Sets []restartSetElement `xml:"set"`
}

type restartSetElement struct {
	Name string `xml:"name,attr"`
	Val  string `xml:"val,attr"`
}

var restartShape = shape{children: map[string]shape{
	"area": {attrs: []string{"minZ", "maxZ"}, children: map[string]shape{
		"node":    {attrs: []string{"x", "y"}},
		"restart": {attrs: []string{"race", "zone"}},
	}},
	"point": {children: map[string]shape{"set": {attrs: []string{"name", "val"}}}},
}}

// LoadRestartPoints parses restart areas and region-scale restart points.
func LoadRestartPoints(path string, opts ...Option) (*restart.Table, error) {
	var doc restartFile
	if err := newOptions(opts).read(path, &doc, restartShape); err != nil {
		return nil, fmt.Errorf("restart points: %w", err)
	}

	areas := make([]restart.Area, 0, len(doc.Areas))
	for i, el := range doc.Areas {
		area, err := buildRestartArea(el)
		if err != nil {
			return nil, fmt.Errorf("xml: %s: restart area #%d: %w", path, i+1, err)
		}
		areas = append(areas, area)
	}

	points := make([]restart.Point, 0, len(doc.Points))
	for _, el := range doc.Points {
		point, err := buildRestartPoint(el)
		if err != nil {
			return nil, fmt.Errorf("xml: %s: %w", path, err)
		}
		points = append(points, point)
	}
	return &restart.Table{Areas: areas, Points: points}, nil
}

func buildRestartArea(el restartAreaElement) (restart.Area, error) {
	if el.MinZ == nil {
		return restart.Area{}, fmt.Errorf("minZ is required")
	}
	if el.MaxZ == nil {
		return restart.Area{}, fmt.Errorf("maxZ is required")
	}
	nodes := make([]location.Point, 0, len(el.Nodes))
	for _, node := range el.Nodes {
		point, err := node.Point()
		if err != nil {
			return restart.Area{}, err
		}
		nodes = append(nodes, point)
	}
	restrictions := make(map[player.Race]string, len(el.Restarts))
	for _, r := range el.Restarts {
		race, err := restart.ParseRace(r.Race)
		if err != nil {
			return restart.Area{}, err
		}
		restrictions[race] = r.Zone
	}
	return restart.NewArea(nodes, int(*el.MinZ), int(*el.MaxZ), restrictions)
}

func buildRestartPoint(el restartPointElement) (restart.Point, error) {
	vals := make(map[string]string, len(el.Sets))
	var points []location.Location
	var chaoPoints []location.Location
	var mapRegions []location.Point
	for _, s := range el.Sets {
		switch s.Name {
		case "point":
			loc, err := restart.ParseLocationValue(s.Val)
			if err != nil {
				return restart.Point{}, err
			}
			points = append(points, loc)
		case "chaoPoint":
			loc, err := restart.ParseLocationValue(s.Val)
			if err != nil {
				return restart.Point{}, err
			}
			chaoPoints = append(chaoPoints, loc)
		case "map":
			point, err := restart.ParsePointValue(s.Val)
			if err != nil {
				return restart.Point{}, err
			}
			mapRegions = append(mapRegions, point)
		default:
			vals[s.Name] = s.Val
		}
	}

	a := xmlread.NewValues(vals, "restart: point")
	name := a.Str("name")
	if err := a.Err(); err != nil {
		return restart.Point{}, err
	}
	a.Prefix = fmt.Sprintf("restart: point %q", name)
	p := restart.Point{
		Name:       name,
		Points:     points,
		ChaoPoints: chaoPoints,
		MapRegions: mapRegions,
		BBS:        a.Int("bbs"),
		LocName:    a.Int("locName"),
	}
	if a.Has("bannedRace") {
		if race, bannedPoint, err := restart.ParseBannedRace(a.Str("bannedRace")); err != nil {
			a.Fail(err)
		} else {
			p.BannedRace, p.BannedPoint, p.HasBannedRace = race, bannedPoint, true
		}
	}
	if err := a.Err(); err != nil {
		return restart.Point{}, err
	}
	return p, nil
}
