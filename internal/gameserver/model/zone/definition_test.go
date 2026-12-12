package zone

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/location"
	zonedata "github.com/fatal10110/acis_golang/shared/model/zone"
)

// Every zone type a definition can declare has its rules here, and exactly the
// types that carry spawn points take them.
func TestFromDefinitionCoversEveryType(t *testing.T) {
	t.Parallel()
	seen := 0
	for typ := zonedata.TypeArena; ; typ++ {
		if _, ok := zonedata.ParseType(typ.String()); !ok {
			break
		}
		seen++
		d := &zonedata.Definition{Type: typ, ID: seen}
		d.Spawns.AddSpawn(zonedata.SpawnNormal, location.Location{X: 1, Y: 2, Z: 3})
		k, err := FromDefinition(d)
		if err != nil {
			t.Errorf("%s: %v", typ, err)
			continue
		}
		if k.Core().ID() != seen {
			t.Errorf("%s: id = %d, want %d", typ, k.Core().ID(), seen)
		}
		site, ok := k.(interface {
			Spawn(SpawnKind) []location.Location
		})
		if ok != typ.HasSpawns() {
			t.Errorf("%s: carries spawns = %v, want %v", typ, ok, typ.HasSpawns())
		}
		if ok && len(site.Spawn(SpawnNormal)) != 1 {
			t.Errorf("%s: spawns = %v, want the definition's one", typ, site.Spawn(SpawnNormal))
		}
	}
	if seen != int(zonedata.TypeWater) {
		t.Errorf("zone types = %d, want %d", seen, zonedata.TypeWater)
	}
	if _, err := FromDefinition(&zonedata.Definition{}); err == nil {
		t.Error("FromDefinition of the zero type succeeded, want error")
	}
}

// A definition without settings leaves the kind's defaults.
func TestFromDefinitionKeepsDefaults(t *testing.T) {
	t.Parallel()
	for _, typ := range []zonedata.Type{zonedata.TypeDamage, zonedata.TypeSwamp, zonedata.TypeEffect} {
		k, err := FromDefinition(&zonedata.Definition{Type: typ})
		if err != nil {
			t.Fatal(err)
		}
		switch z := k.(type) {
		case *Damage:
			if z.HPDamage != 200 {
				t.Errorf("damage = %d, want 200", z.HPDamage)
			}
		case *Swamp:
			if z.MoveBonus != -50 {
				t.Errorf("swamp bonus = %d, want -50", z.MoveBonus)
			}
		case *Effect:
			if !z.Enabled() || z.Chance != 100 {
				t.Errorf("effect enabled %v chance %d, want enabled, 100", z.Enabled(), z.Chance)
			}
		}
	}
}
