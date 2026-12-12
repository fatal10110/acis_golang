package xml

import (
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/spawn"
)

type spawnlistFile struct {
	Territories []territoryElement `xml:"territory"`
	Makers      []makerElement     `xml:"npcmaker"`
}

type territoryElement struct {
	Attrs []xml.Attr        `xml:",any,attr"`
	Nodes []territoryNodeEl `xml:"node"`
}

type territoryNodeEl struct {
	Attrs []xml.Attr `xml:",any,attr"`
}

type makerElement struct {
	Attrs []xml.Attr        `xml:",any,attr"`
	AI    []aiElement       `xml:"ai"`
	NPCs  []spawnNPCElement `xml:"npc"`
}

type aiElement struct {
	Attrs []xml.Attr        `xml:",any,attr"`
	Sets  []spawnSetElement `xml:"set"`
}

// spawnSetElement is one <set name="..." val="..."/> AI parameter.
type spawnSetElement struct {
	Name string `xml:"name,attr"`
	Val  string `xml:"val,attr"`
}

type spawnNPCElement struct {
	Attrs    []xml.Attr        `xml:",any,attr"`
	Privates []spawnPrivatesEl `xml:"privates"`
	AI       []aiElement       `xml:"ai"`
}

type spawnPrivatesEl struct {
	Entries []spawnPrivateEl `xml:"private"`
}

type spawnPrivateEl struct {
	Attrs []xml.Attr `xml:",any,attr"`
}

// spawnAIShape is what is read of a maker's <ai> block, and spawnNPCAIShape
// of an npc's, whose type nothing reads.
var (
	spawnAIShape    = shape{attrs: []string{"type"}, children: spawnAISets}
	spawnNPCAIShape = shape{children: spawnAISets}
	spawnAISets     = map[string]shape{"set": {attrs: []string{"name", "val"}}}
)

var spawnlistShape = shape{children: map[string]shape{
	"territory": {attrs: []string{"name", "minZ", "maxZ"}, children: map[string]shape{
		"node": {attrs: []string{"x", "y"}},
	}},
	"npcmaker": {attrs: []string{"name", "territory", "ban", "maker", "maximumNpcs", "event", "spawnTime"}, children: map[string]shape{
		"ai": spawnAIShape,
		"npc": {attrs: []string{"id", "pos", "total", "respawn", "respawnRand", "dbName", "dbSaving"}, children: map[string]shape{
			"privates": {children: map[string]shape{
				"private": {attrs: []string{"id", "weight", "respawn"}},
			}},
			"ai": spawnNPCAIShape,
		}},
	}},
}}

// LoadSpawnlist parses every region-sharded spawnlist XML file directly under
// dir and returns the full in-memory territory/maker table. The table lists
// the makers file by file, in file name order, and in declaration order
// inside each file.
//
// spawnMultiplier is the npcs.properties SpawnMultiplier (default 1): it
// scales and rounds maker maximums and coordinate-less entry totals (see
// spawn.NewMaker and spawn.NewEntry).
//
// A territory that cannot be built is left out and reported as a
// RejectedRow. A name a maker gives for a territory that is not there is
// reported as an UnresolvedValue with an UnknownTerritoryError.
func LoadSpawnlist(dir string, spawnMultiplier float64, opts ...Option) (*spawn.Table, error) {
	o := newOptions(opts)
	docs, err := xmlread.ReadDir[spawnlistFile](dir, "spawnlist", func(path string, dst any) error {
		return o.read(path, dst, spawnlistShape)
	})
	if err != nil {
		return nil, err
	}

	territoryMap := make(map[string]*spawn.Territory)
	var territories []*spawn.Territory
	var makers []*spawn.Maker

	for _, doc := range docs {
		for _, el := range doc.Data.Territories {
			territory, err := buildTerritory(el)
			if err != nil {
				if errors.Is(err, spawn.ErrTerritoryBuild) {
					o.problem(Problem{Kind: RejectedRow, File: doc.Path, Element: "list/territory", Err: err})
					continue
				}
				return nil, fmt.Errorf("data/xml: parse territory in %s: %w", doc.Path, err)
			}
			// Conflicting same-name territory declarations are all
			// retained rather than rejected, and a lookup by name resolves
			// to one of them (here: the first declared). Keep every
			// declaration for the table and let the first-declared name win
			// the resolution map.
			key := strings.ToLower(territory.Name)
			if _, exists := territoryMap[key]; !exists {
				territoryMap[key] = territory
			}
			territories = append(territories, territory)
		}
	}

	for _, doc := range docs {
		unknown := func(maker, territory string) {
			o.problem(Problem{Kind: UnresolvedValue, File: doc.Path, Element: "list/npcmaker", Err: &UnknownTerritoryError{Maker: maker, Territory: territory}})
		}
		for _, el := range doc.Data.Makers {
			maker, err := buildMaker(el, territoryMap, unknown, spawnMultiplier)
			if err != nil {
				return nil, fmt.Errorf("data/xml: parse maker in %s: %w", doc.Path, err)
			}
			makers = append(makers, maker)
		}
	}

	return spawn.NewTable(territories, makers)
}

func buildTerritory(el territoryElement) (*spawn.Territory, error) {
	nodes := make([]spawn.Node, 0, len(el.Nodes))
	for _, nodeEl := range el.Nodes {
		a := xmlread.NewValues(xmlread.Fold(nodeEl.Attrs), "spawn territory node")
		node := spawn.Node{X: int(a.Int32Literal("x")), Y: int(a.Int32Literal("y"))}
		if err := a.Err(); err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}
	a := xmlread.NewValues(xmlread.Fold(el.Attrs), "spawn territory")
	name := a.Str("name")
	if err := a.Err(); err != nil {
		return nil, err
	}
	a.Prefix = fmt.Sprintf("spawn territory %q", name)
	minZ := int(a.Int32Literal("minZ"))
	maxZ := int(a.Int32Literal("maxZ"))
	if err := a.Err(); err != nil {
		return nil, err
	}
	return spawn.NewTerritory(name, minZ, maxZ, nodes)
}

func buildMaker(el makerElement, territories map[string]*spawn.Territory, unknown func(maker, territory string), spawnMultiplier float64) (*spawn.Maker, error) {
	a := xmlread.NewValues(xmlread.Fold(el.Attrs), "spawn maker")
	logName := a.StrDefault("name", "?")

	// territory defaults to none instead of being required (issue #4781;
	// every shipped maker names one).
	refs := resolveTerritories(logName, a.StrDefault("territory", ""), territories, unknown)
	banned := resolveTerritories(logName, a.StrDefault("ban", ""), territories, unknown)

	aiType, aiParams, _ := flattenAI(el.AI, true)
	if aiType == "" {
		aiType = a.StrDefault("maker", "")
	}

	entries := make([]spawn.Entry, 0, len(el.NPCs))
	for _, npcEl := range el.NPCs {
		entry, err := buildEntry(npcEl, spawnMultiplier)
		if err != nil {
			return nil, fmt.Errorf("maker %q: %w", logName, err)
		}
		entries = append(entries, entry)
	}

	name := a.Str("name")
	if err := a.Err(); err != nil {
		return nil, err
	}
	a.Prefix = fmt.Sprintf("spawn maker %q", name)
	maker := spawn.Maker{
		Name:              name,
		Territories:       refs,
		BannedTerritories: banned,
		AIType:            aiType,
		AIParams:          aiParams,
		MaximumNPCs:       a.Int("maximumNpcs"),
		Event:             a.StrDefault("event", ""),
		SpawnTime:         spawn.ParseSpawnTime(a.StrDefault("spawnTime", "")),
		Entries:           entries,
	}
	if err := a.Err(); err != nil {
		return nil, err
	}
	return spawn.NewMaker(maker, spawnMultiplier), nil
}

func buildEntry(el spawnNPCElement, spawnMultiplier float64) (spawn.Entry, error) {
	a := xmlread.NewValues(xmlread.Fold(el.Attrs), "spawn entry")
	npcID := a.StrDefault("id", "?")
	if err := xmlread.CanonicalizeLiteral(a.Vals, "id", "total"); err != nil {
		return spawn.Entry{}, fmt.Errorf("npc %q: %w", npcID, err)
	}

	privates := make([]spawn.Private, 0)
	for _, group := range el.Privates {
		for _, privateEl := range group.Entries {
			privateSpawn, err := buildSpawnPrivate(xmlread.NewValues(xmlread.Fold(privateEl.Attrs), "spawn private"))
			if err != nil {
				return spawn.Entry{}, fmt.Errorf("npc %q private: %w", npcID, err)
			}
			privates = append(privates, privateSpawn)
		}
	}

	_, aiParams, aiParamKeys := flattenAI(el.AI, false)
	positions, err := parsePositions(a.StrDefault("pos", ""))
	if err != nil {
		return spawn.Entry{}, fmt.Errorf("npc %q: %w", npcID, err)
	}

	id := a.Int32("id")
	if err := a.Err(); err != nil {
		return spawn.Entry{}, fmt.Errorf("npc %q: %w", npcID, err)
	}
	a.Prefix = fmt.Sprintf("spawn entry %d", id)
	entry := spawn.Entry{
		NPCID:         id,
		Total:         a.Int("total"),
		RespawnDelay:  a.GameDuration("respawn"),
		RespawnRandom: a.GameDuration("respawnRand"),
		Positions:     positions,
		Privates:      privates,
		AIParams:      aiParams,
		AIParamKeys:   aiParamKeys,
		DBName:        a.StrDefault("dbName", ""),
	}
	if a.Has("dbSaving") {
		entry.DBSaving = xmlread.CleanStrings(a.StrArray("dbSaving"))
	}
	if err := a.Err(); err != nil {
		return spawn.Entry{}, fmt.Errorf("npc %q: %w", npcID, err)
	}
	return spawn.NewEntry(entry, spawnMultiplier), nil
}

// parsePositions decodes the semicolon-separated "pos" attribute shape used
// by spawnlist XML: either one fixed [x;y;z;heading] tuple or N weighted
// [x;y;z;heading;chance%] tuples.
func parsePositions(raw string) ([]spawn.Position, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	raw = strings.TrimRight(raw, ";")
	if raw == "" {
		return nil, nil
	}

	parts := strings.Split(raw, ";")
	if len(parts) == 4 {
		pos, err := parsePosition(parts, false)
		if err != nil {
			return nil, err
		}
		return []spawn.Position{pos}, nil
	}
	if len(parts) < 5 {
		return nil, fmt.Errorf("spawn: malformed pos %q", raw)
	}

	// The weighted list holds count/5 tuples: a token count of 5 or more
	// that isn't a multiple of 5 yields floor(count/5) complete tuples, and
	// the remainder tokens are silently dropped without being parsed.
	groups := len(parts) / 5
	positions := make([]spawn.Position, 0, groups)
	for i := 0; i < groups; i++ {
		pos, err := parsePosition(parts[i*5:i*5+5], true)
		if err != nil {
			return nil, err
		}
		positions = append(positions, pos)
	}
	return positions, nil
}

func parsePosition(parts []string, weighted bool) (spawn.Position, error) {
	nums := make([]int, 4)
	for i, name := range []string{"x", "y", "z", "heading"} {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return spawn.Position{}, fmt.Errorf("spawn: pos %s: %w", name, err)
		}
		nums[i] = n
	}
	chance := 0
	if weighted {
		n, err := strconv.Atoi(strings.TrimSuffix(parts[4], "%"))
		if err != nil {
			return spawn.Position{}, fmt.Errorf("spawn: pos chance: %w", err)
		}
		chance = n
	}

	return spawn.Position{
		Location: location.Location{X: nums[0], Y: nums[1], Z: nums[2]},
		Heading:  nums[3],
		Chance:   chance,
	}, nil
}

// buildSpawnPrivate builds one private spawn row under a spawn entry's
// <privates> block. id and weight are required; respawn defaults to 0
// instead of being required (issue #4781; every shipped private sets it).
func buildSpawnPrivate(a *xmlread.Values) (spawn.Private, error) {
	p := spawn.Private{
		NPCID:        a.Int32("id"),
		Weight:       a.Int("weight"),
		RespawnDelay: a.GameDuration("respawn"),
	}
	if err := a.Err(); err != nil {
		return spawn.Private{}, err
	}
	return p, nil
}

// flattenAI merges the <ai> blocks ai into the last type they name and
// their parameters, a later value replacing an earlier one, with the
// parameter names in the order each first appears.
func flattenAI(ai []aiElement, stripAt bool) (kind string, params map[string]string, keys []string) {
	params = make(map[string]string)
	for _, el := range ai {
		if t, ok := xmlread.Fold(el.Attrs)["type"]; ok {
			kind = t
		}
		for _, param := range el.Sets {
			value := param.Val
			if stripAt {
				value = strings.ReplaceAll(value, "@", "")
			}
			if _, seen := params[param.Name]; !seen {
				keys = append(keys, param.Name)
			}
			params[param.Name] = value
		}
	}
	if len(params) == 0 {
		params = nil
	}
	return kind, params, keys
}

// resolveTerritories looks up each ";"-delimited name in raw: an unknown
// single name resolves to nothing (dropped, and passed to unknown). A
// multi-name group is all-or-nothing — one unknown call and no territory for
// the whole group the moment any member is missing, rather than a partial
// composite — so an unresolved name here drops every name in that group, not
// just the missing one.
func resolveTerritories(makerName, raw string, territories map[string]*spawn.Territory, unknown func(maker, territory string)) []*spawn.Territory {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var names []string
	for _, name := range strings.Split(raw, ";") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		names = append(names, name)
	}

	resolved := make([]*spawn.Territory, 0, len(names))
	for _, name := range names {
		territory, ok := territories[strings.ToLower(name)]
		if !ok {
			unknown(makerName, name)
			if len(names) > 1 {
				return nil
			}
			continue
		}
		resolved = append(resolved, territory)
	}
	return resolved
}
