package xml

import (
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/zone"
)

const zoneBox = `<node x="0" y="0"/><node x="5" y="5"/>`

// loadZoneFixture loads a directory holding one zone file with zones as its
// <zone> elements.
func loadZoneFixture(t *testing.T, file, zones string) (*zone.Index, error) {
	t.Helper()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, file), `<list>`+zones+`</list>`)
	return LoadZones(dir)
}

// loadOneZone loads a single cuboid zone of the type file names, carrying
// body besides its two nodes.
func loadOneZone(t *testing.T, file, body string) (*zone.Definition, error) {
	t.Helper()
	index, err := loadZoneFixture(t, file, `<zone shape="Cuboid" minZ="0" maxZ="10">`+body+zoneBox+`</zone>`)
	if err != nil {
		return nil, err
	}
	all := index.All()
	if len(all) != 1 {
		t.Fatalf("LoadZones(%s) = %d zones, want 1", file, len(all))
	}
	return all[0], nil
}

func zoneStats(pairs ...string) string {
	var b strings.Builder
	for i := 0; i < len(pairs); i += 2 {
		fmt.Fprintf(&b, `<stat name=%q val=%q/>`, pairs[i], pairs[i+1])
	}
	return b.String()
}

// Every shipped zone element loads (all have valid shapes and node counts),
// so the expected counts equal the per-file element counts.
func TestLoadZonesAgainstDatapack(t *testing.T) {
	t.Parallel()
	index, err := LoadZones(datapackPath(t, filepath.Join("data", "xml", "zones")))
	if err != nil {
		t.Fatalf("LoadZones: %v", err)
	}

	got := map[zone.Type]int{}
	byID := map[int]*zone.Definition{}
	var arenas []int
	var giran *zone.Definition
	var firstEffect zone.EffectSettings
	type announce struct{ race, enter, leave int }
	motherTrees := map[announce]int{}
	for _, d := range index.All() {
		got[d.Type]++
		byID[d.ID] = d
		switch s := d.Settings.(type) {
		case zone.TownSettings:
			if s.TownID == 9 && giran == nil {
				giran = d
			}
		case zone.EffectSettings:
			if got[zone.TypeEffect] == 1 {
				firstEffect = s
			}
		case zone.MotherTreeSettings:
			motherTrees[announce{s.AffectedRace, s.EnterMessage, s.LeaveMessage}]++
		}
		if d.Type == zone.TypeArena {
			arenas = append(arenas, d.ID)
		}
		if d.Type == zone.TypeOlympiadStadium && len(d.Spawns.Spawn(zone.SpawnNormal)) == 0 {
			t.Errorf("stadium %d has no NORMAL spawns", d.ID)
		}
	}

	want := map[zone.Type]int{
		zone.TypeArena: 4, zone.TypeBoss: 17, zone.TypeCastleTeleport: 9, zone.TypeCastle: 9,
		zone.TypeClanHall: 45, zone.TypeDamage: 35, zone.TypeDerbyTrack: 8, zone.TypeEffect: 167,
		zone.TypeFishing: 43, zone.TypeHQ: 22, zone.TypeJail: 4, zone.TypeMotherTree: 16,
		zone.TypeNoLanding: 29, zone.TypeNoRestart: 6, zone.TypeNoSummonFriend: 16,
		zone.TypeOlympiadStadium: 22, zone.TypePeace: 117, zone.TypePrayer: 11, zone.TypeScript: 4,
		zone.TypeSiege: 15, zone.TypeSwamp: 26, zone.TypeTown: 18, zone.TypeWater: 373,
	}
	if !maps.Equal(got, want) || len(index.All()) != 1016 {
		t.Errorf("zones by type = %v (total %d), want %v (1016)", got, len(index.All()), want)
	}

	// Files load in sorted name order, so the first file's dynamic ids
	// start at 1000; arena zones carry no explicit id.
	if len(arenas) != 4 || arenas[0] != 1000 || arenas[3] != 1003 {
		t.Errorf("arena dynamic ids = %v, want 1000..1003", arenas)
	}
	// The Giran town zone: town 9, castle 3, its polygon holding the
	// central square.
	if giran == nil {
		t.Fatal("Giran town zone (townId 9) not loaded")
	}
	if s := giran.Settings.(zone.TownSettings); s.CastleID != 3 || !s.Peaceful {
		t.Errorf("Giran town = %+v, want castle 3, peaceful", s)
	}
	if !giran.Form.Contains(82000, 148000, -3450) {
		t.Error("central Giran not inside the Giran town zone")
	}
	found := false
	for _, d := range index.At(82000, 148000) {
		found = found || d == giran
	}
	if !found {
		t.Error("the index does not find the Giran town zone at central Giran")
	}
	// The effect file's first entry: skill 4070 level 1, reuse 6000 ms.
	if len(firstEffect.Skills) != 1 || firstEffect.Skills[0] != (zone.SkillRef{ID: 4070, Level: 1}) || firstEffect.ReuseDelay != 6*time.Second {
		t.Errorf("first effect zone = %+v, want skill 4070-1, reuse 6s", firstEffect)
	}
	// Boss zones carry explicit ids in the 110000 range.
	if byID[110000] == nil {
		t.Error("boss zone id 110000 not loaded")
	}
	// The five elf-only Mother Trees (race 1) announce 114 and 115, the
	// eleven open to every race 1054 and 1055.
	if want := map[announce]int{{1, 114, 115}: 5, {-1, 1054, 1055}: 11}; !maps.Equal(motherTrees, want) {
		t.Errorf("Mother Tree zones by (race, entry, exit) = %v, want %v", motherTrees, want)
	}
}

func TestLoadZonesRejectsMalformedData(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ file, zone string }{
		"unknown kind":            {"MysteryZone.xml", `<zone shape="Cuboid" minZ="0" maxZ="10">` + zoneBox + `</zone>`},
		"cuboid node count":       {"PeaceZone.xml", `<zone shape="Cuboid" minZ="0" maxZ="10"><node x="0" y="0"/></zone>`},
		"polygon node count":      {"PeaceZone.xml", `<zone shape="NPoly" minZ="0" maxZ="10">` + zoneBox + `</zone>`},
		"cylinder missing radius": {"PeaceZone.xml", `<zone shape="Cylinder" minZ="0" maxZ="10"><node x="0" y="0"/></zone>`},
		"missing nodes":           {"PeaceZone.xml", `<zone shape="Cuboid" minZ="0" maxZ="10"/>`},
		"unknown shape":           {"PeaceZone.xml", `<zone shape="Sphere" minZ="0" maxZ="10"><node x="0" y="0"/></zone>`},
		"malformed skill":         {"EffectZone.xml", `<zone shape="Cuboid" minZ="0" maxZ="10">` + zoneStats("skill", "4070") + zoneBox + `</zone>`},
		"malformed stadium spawn": {"OlympiadStadiumZone.xml", `<zone shape="Cuboid" minZ="0" maxZ="10">` + zoneBox + `<spawn type="NORMAL" x="1" y="1"/></zone>`},
		"unknown spawn kind":      {"OlympiadStadiumZone.xml", `<zone shape="Cuboid" minZ="0" maxZ="10">` + zoneBox + `<spawn type="HOME" x="1" y="1" z="1"/></zone>`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadZoneFixture(t, tc.file, tc.zone); err == nil {
				t.Error("LoadZones succeeded, want error")
			}
		})
	}
}

// A spawn element under a type without spawn points is stale data: it is not
// read, so a malformed one does not fail the load.
func TestLoadZonesSpawns(t *testing.T) {
	t.Parallel()
	d, err := loadOneZone(t, "JailZone.xml", `<spawn type="HOME"/>`)
	if err != nil {
		t.Fatalf("JailZone with a malformed spawn: %v", err)
	}
	if got := d.Spawns.Spawn(zone.SpawnNormal); got != nil {
		t.Errorf("jail zone spawns = %v, want none", got)
	}
	d, err = loadOneZone(t, "OlympiadStadiumZone.xml", `<spawn type="NORMAL" x="1" y="2" z="3"/><spawn type="BANISH" x="4" y="5" z="6"/>`)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := d.Spawns.Spawn(zone.SpawnOwner), (location.Location{X: 1, Y: 2, Z: 3}); len(got) != 1 || got[0] != want {
		t.Errorf("owner spawns = %v, want the NORMAL fallback %v", got, want)
	}
	if got, want := d.Spawns.Spawn(zone.SpawnBanish), (location.Location{X: 4, Y: 5, Z: 6}); len(got) != 1 || got[0] != want {
		t.Errorf("banish spawns = %v, want %v", got, want)
	}
}

func TestLoadZonesDynamicIDsJumpPerFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "ArenaZone.xml"),
		`<list>
			<zone shape="Cuboid" minZ="0" maxZ="10"><node x="0" y="0"/><node x="5" y="5"/></zone>
			<zone shape="Cuboid" minZ="0" maxZ="10"><node x="10" y="10"/><node x="15" y="15"/></zone>
		</list>`)
	writeXMLFixture(t, filepath.Join(dir, "PeaceZone.xml"),
		`<list>
			<zone id="70000" shape="Cuboid" minZ="0" maxZ="10"><node x="0" y="0"/><node x="5" y="5"/></zone>
			<zone shape="Cuboid" minZ="0" maxZ="10"><node x="10" y="10"/><node x="15" y="15"/></zone>
		</list>`)
	index, err := LoadZones(dir)
	if err != nil {
		t.Fatalf("LoadZones: %v", err)
	}
	var got []int
	for _, d := range index.All() {
		got = append(got, d.ID)
	}
	// The explicit id is honored and does not advance the counter; the
	// second file's counter jumped to the next thousand.
	if want := []int{1000, 1001, 70000, 2000}; !reflect.DeepEqual(got, want) {
		t.Errorf("zone ids = %v, want %v", got, want)
	}
}

func TestLoadZonesMissingDir(t *testing.T) {
	t.Parallel()
	if _, err := LoadZones(filepath.Join(os.TempDir(), "no-such-zone-dir")); err == nil {
		t.Error("LoadZones on a missing directory succeeded, want error")
	}
}

// zoneSettingKeys lists every <stat> a settings-taking zone type reads as a
// plain decimal int.
var zoneSettingKeys = map[string][]string{
	"BossZone":           {"InvadeTime", "oustX", "oustY", "oustZ"},
	"CastleTeleportZone": {"castleId", "spawnMinX", "spawnMaxX", "spawnMinY", "spawnMaxY", "spawnZ"},
	"CastleZone":         {"castleId"},
	"ClanHallZone":       {"clanHallId"},
	"DamageZone":         {"castleId", "eventId", "hpDamage", "initialDelay", "reuseDelay"},
	"EffectZone":         {"chance", "initialDelay", "reuseDelay"},
	"MotherTreeZone":     {"enterMsgId", "leaveMsgId", "MpRegenBonus", "HpRegenBonus", "affectedRace"},
	"SiegeZone":          {"castleId", "clanHallId"},
	"SwampZone":          {"castleId", "eventId", "move_bonus"},
	"TownZone":           {"townId", "castleId"},
}

// A present int setting that is empty, space-padded or non-numeric fails the
// load instead of reading as the default, while a type that takes no
// settings ignores its stats.
func TestLoadZonesRejectsMalformedSettings(t *testing.T) {
	t.Parallel()
	for file, keys := range zoneSettingKeys {
		for _, key := range keys {
			for _, bad := range []string{"", " 1", "1 ", "x", "1.5"} {
				if _, err := loadOneZone(t, file+".xml", zoneStats(key, bad)); err == nil {
					t.Errorf("%s %s=%q loaded, want an error", file, key, bad)
				}
			}
		}
	}
	d, err := loadOneZone(t, "PeaceZone.xml", zoneStats("castleId", "x"))
	if err != nil {
		t.Errorf("PeaceZone with a malformed unused stat: %v", err)
	} else if d.Settings != nil {
		t.Errorf("PeaceZone settings = %+v, want none", d.Settings)
	}
	for _, stats := range []string{zoneStats("targetType", "Monster"), zoneStats("skill", "1-x"), zoneStats("skill", "1-1;")} {
		if _, err := loadOneZone(t, "EffectZone.xml", stats); err == nil {
			t.Errorf("EffectZone %s loaded, want an error", stats)
		}
	}
}

// Every setting a zone carries replaces its type's default. Stat names match
// exactly, the last of a repeated one wins, booleans read case-insensitively,
// and a siege battlefield naming both residences belongs to the clan hall.
func TestLoadZonesSettings(t *testing.T) {
	t.Parallel()
	trap := func(castle, event int) zone.TrapSettings { return zone.TrapSettings{CastleID: castle, EventID: event} }
	overridden := zone.EffectSettings{
		Skills: []zone.SkillRef{{ID: 4644, Level: 2}, {ID: 4645, Level: 3}}, Chance: 70,
		InitialDelay: time.Second, ReuseDelay: 6 * time.Second, Target: zone.ScopeNPC,
	}
	cases := []struct {
		file, body string
		want       zone.Settings
	}{
		{"MotherTreeZone", "", zone.MotherTreeSettings{HPBonus: 1, MPBonus: 1, AffectedRace: -1}},
		{
			"MotherTreeZone", zoneStats("enterMsgId", "1", "leaveMsgId", "2", "MpRegenBonus", "3", "HpRegenBonus", "4", "affectedRace", "5"),
			zone.MotherTreeSettings{EnterMessage: 1, LeaveMessage: 2, MPBonus: 3, HPBonus: 4, AffectedRace: 5},
		},
		{"TownZone", "", zone.TownSettings{Peaceful: true}},
		{"TownZone", zoneStats("townId", "7", "castleId", "3", "isPeaceZone", "FALSE"), zone.TownSettings{TownID: 7, CastleID: 3}},
		{"TownZone", zoneStats("isPeaceZone", "yes"), zone.TownSettings{}},
		{"SiegeZone", "", zone.ResidenceSettings{ResidenceID: -1}},
		{"SiegeZone", zoneStats("castleId", "3"), zone.ResidenceSettings{ResidenceID: 3}},
		{"SiegeZone", zoneStats("castleId", "3", "clanHallId", "34"), zone.ResidenceSettings{ResidenceID: 34}},
		{"CastleZone", "", zone.ResidenceSettings{}},
		{"CastleZone", zoneStats("castleId", "2", "castleId", "4"), zone.ResidenceSettings{ResidenceID: 4}},
		{"ClanHallZone", "", zone.ResidenceSettings{}},
		{"ClanHallZone", zoneStats("clanHallId", "21"), zone.ResidenceSettings{ResidenceID: 21}},
		{"CastleTeleportZone", "", zone.CastleTeleportSettings{}},
		{
			"CastleTeleportZone", zoneStats("castleId", "1", "spawnMinX", "-10", "spawnMaxX", "10", "spawnMinY", "-20", "spawnMaxY", "20", "spawnZ", "-300"),
			zone.CastleTeleportSettings{CastleID: 1, ExitMinX: -10, ExitMaxX: 10, ExitMinY: -20, ExitMaxY: 20, ExitZ: -300},
		},
		{"DamageZone", "", zone.DamageSettings{DamagePulse: zone.DamagePulse{HPDamage: 200, InitialDelay: time.Second, ReuseDelay: 5 * time.Second}}},
		{
			"DamageZone", zoneStats("castleId", "5", "eventId", "6", "hpDamage", "40", "initialDelay", "7000", "reuseDelay", "9000", "move_bonus", "-30"),
			zone.DamageSettings{TrapSettings: trap(5, 6), DamagePulse: zone.DamagePulse{HPDamage: 40, InitialDelay: 7 * time.Second, ReuseDelay: 9 * time.Second}},
		},
		{"DamageZone", zoneStats("HPDAMAGE", "40"), zone.DamageSettings{DamagePulse: zone.DamagePulse{HPDamage: 200, InitialDelay: time.Second, ReuseDelay: 5 * time.Second}}},
		{"SwampZone", "", zone.SwampSettings{MoveBonus: -50}},
		{"SwampZone", zoneStats("castleId", "2", "eventId", "3", "move_bonus", "-30"), zone.SwampSettings{TrapSettings: trap(2, 3), MoveBonus: -30}},
		{"SwampZone", zoneStats("MOVE_BONUS", "-30"), zone.SwampSettings{MoveBonus: -50}},
		{"EffectZone", "", zone.EffectSettings{Chance: 100, ReuseDelay: 30 * time.Second, Target: zone.ScopePlayer, DefaultStatus: true}},
		{"EffectZone", zoneStats("skill", "4644-2;4645-3", "chance", "70", "initialDelay", "1000", "reuseDelay", "6000", "targetType", "Npc", "defaultStatus", "false"), overridden},
		{
			"EffectZone", zoneStats("targetType", "", "Chance", "35", "REUSEDELAY", "4000"),
			zone.EffectSettings{Chance: 100, ReuseDelay: 30 * time.Second, Target: zone.ScopePlayer, DefaultStatus: true},
		},
		{"BossZone", "", zone.BossSettings{}},
		{
			"BossZone", zoneStats("InvadeTime", "600000", "oustX", "1", "oustY", "-2", "oustZ", "3"),
			zone.BossSettings{InvadeWindow: 10 * time.Minute, OustLoc: location.Location{X: 1, Y: -2, Z: 3}},
		},
	}
	for _, tc := range cases {
		d, err := loadOneZone(t, tc.file+".xml", tc.body)
		if err != nil {
			t.Errorf("%s %s: %v", tc.file, tc.body, err)
			continue
		}
		if !reflect.DeepEqual(d.Settings, tc.want) {
			t.Errorf("%s %s settings = %#v, want %#v", tc.file, tc.body, d.Settings, tc.want)
		}
	}
}

// The typed zone node and spawn elements read every shipped coordinate as the
// raw attributes say, so a mistyped struct tag cannot silently load a zone
// without nodes or a stadium without spawns.
func TestZoneCoordinatesMatchRawAttributes(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(datapackPath(t, "data/xml/zones/OlympiadStadiumZone.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var typed zoneFile
	if err := xml.Unmarshal(data, &typed); err != nil {
		t.Fatal(err)
	}
	type rawEl struct {
		Attrs []xml.Attr `xml:",any,attr"`
	}
	var raw struct {
		Zones []struct {
			Nodes  []rawEl `xml:"node"`
			Spawns []rawEl `xml:"spawn"`
		} `xml:"zone"`
	}
	if err := xml.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}

	var got, want []string
	for _, z := range typed.Zones {
		for _, el := range z.Nodes {
			p, err := el.Point()
			if err != nil {
				t.Fatalf("Point(): %v", err)
			}
			got = append(got, fmt.Sprint(p.X, p.Y))
		}
		for _, el := range z.Spawns {
			if el.X == nil || el.Y == nil || el.Z == nil {
				t.Fatalf("spawn without coordinates: %+v", el)
			}
			got = append(got, fmt.Sprint(*el.X, *el.Y, *el.Z))
		}
	}
	values := func(el rawEl, names ...string) string {
		var out []any
		for _, name := range names {
			for _, a := range el.Attrs {
				if a.Name.Local == name {
					out = append(out, a.Value)
				}
			}
		}
		return strings.TrimSuffix(fmt.Sprintln(out...), "\n")
	}
	for _, z := range raw.Zones {
		for _, el := range z.Nodes {
			want = append(want, values(el, "x", "y"))
		}
		for _, el := range z.Spawns {
			want = append(want, values(el, "x", "y", "z"))
		}
	}
	if len(want) == 0 {
		t.Fatal("no coordinates read through the raw path")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("typed elements read %d coordinates that differ from the %d raw ones", len(got), len(want))
	}
}
