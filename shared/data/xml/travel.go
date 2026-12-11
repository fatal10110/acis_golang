package xml

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/travel"
)

type teleportFile struct {
	Lists []teleportListElement `xml:"telPosList"`
}

type teleportListElement struct {
	NPCID *xmlread.Coord32  `xml:"npcId,attr"`
	Locs  []xmlread.Element `xml:"loc"`
}

// Instant teleports decode into their own types: a <loc> there is nothing
// but coordinates, while a gatekeeper <loc> above carries a description and
// a price that travel.Teleport reads for itself.
type instantTeleportFile struct {
	Lists []instantTeleportListElement `xml:"telPosList"`
}

type instantTeleportListElement struct {
	NPCID *xmlread.Coord32   `xml:"npcId,attr"`
	Locs  []xmlread.Location `xml:"loc"`
}

var teleportShape = shape{children: map[string]shape{
	"telPosList": {
		attrs: []string{"npcId"},
		children: map[string]shape{
			"loc": {attrs: []string{"desc", "type", "priceId", "priceCount", "castleId", "x", "y", "z"}},
		},
	},
}}

var instantTeleportShape = shape{children: map[string]shape{
	"telPosList": {
		attrs:    []string{"npcId"},
		children: map[string]shape{"loc": {attrs: []string{"x", "y", "z"}}},
	},
}}

// LoadTeleports parses regular gatekeeper teleport destinations.
func LoadTeleports(path string, opts ...Option) (travel.TeleportTable, error) {
	var doc teleportFile
	if err := newOptions(opts).read(path, &doc, teleportShape); err != nil {
		return nil, fmt.Errorf("teleports: %w", err)
	}

	table := make(travel.TeleportTable, len(doc.Lists))
	for _, list := range doc.Lists {
		if list.NPCID == nil {
			return nil, fmt.Errorf("xml: %s: telPosList: npcId is required", path)
		}
		npcID := int(*list.NPCID)
		teleports := make([]travel.Teleport, 0, len(list.Locs))
		for _, loc := range list.Locs {
			t, err := buildTeleport(xmlread.NewValues(xmlread.Fold(loc.Attrs), ""))
			if err != nil {
				return nil, fmt.Errorf("xml: %s: npc %d: %w", path, npcID, err)
			}
			teleports = append(teleports, t)
		}
		table[npcID] = teleports
	}
	return table, nil
}

// buildTeleport builds one gatekeeper <loc>. desc, priceId, priceCount, x,
// y and z are required; type defaults to STANDARD and castleId to 0.
func buildTeleport(a *xmlread.Values) (travel.Teleport, error) {
	a.Prefix = "travel: teleport"
	desc := a.Str("desc")
	if err := a.Err(); err != nil {
		return travel.Teleport{}, err
	}
	a.Prefix = fmt.Sprintf("travel: teleport %q", desc)
	t := travel.Teleport{
		Location:    location.Location{X: a.Int("x"), Y: a.Int("y"), Z: a.Int("z")},
		Description: desc,
		Kind:        xmlread.EnumDefault(a, "type", travel.ParseKind, travel.KindStandard),
		PriceID:     a.Int("priceId"),
		PriceCount:  a.Int("priceCount"),
		CastleID:    a.IntDefault("castleId", 0),
	}
	if err := a.Err(); err != nil {
		return travel.Teleport{}, err
	}
	return t, nil
}

// LoadInstantTeleports parses instant teleport destinations keyed by npc id.
func LoadInstantTeleports(path string, opts ...Option) (travel.InstantTable, error) {
	var doc instantTeleportFile
	if err := newOptions(opts).read(path, &doc, instantTeleportShape); err != nil {
		return nil, fmt.Errorf("instant teleports: %w", err)
	}

	table := make(travel.InstantTable, len(doc.Lists))
	for _, list := range doc.Lists {
		if list.NPCID == nil {
			return nil, fmt.Errorf("xml: %s: telPosList: npcId is required", path)
		}
		npcID := int(*list.NPCID)
		teleports := make([]location.Location, 0, len(list.Locs))
		for _, loc := range list.Locs {
			t, err := loc.Loc()
			if err != nil {
				return nil, fmt.Errorf("xml: %s: npc %d: %w", path, npcID, err)
			}
			teleports = append(teleports, t)
		}
		table[npcID] = teleports
	}
	return table, nil
}
