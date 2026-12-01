package pathfind

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/geo/engine"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
)

// starterVillages are the five starting villages' centers, where new
// characters walk in legs of at most villageLeg (#5413).
var starterVillages = []struct {
	name   string
	center location.Location
}{
	{name: "talking_island", center: location.Location{X: -84318, Y: 244579, Z: -3730}},
	{name: "elven", center: location.Location{X: 46934, Y: 51467, Z: -2977}},
	{name: "dark_elven", center: location.Location{X: 9745, Y: 15606, Z: -4574}},
	{name: "orc", center: location.Location{X: -44836, Y: -112524, Z: -235}},
	{name: "dwarven", center: location.Location{X: 115113, Y: -178212, Z: -901}},
}

const (
	// villageRadius bounds how far from the center a walk starts.
	villageRadius = 1500
	// villageLeg is the longest single move a walking client sends.
	villageLeg = 3000
)

// villageTiles lists the regions a village's searches may reach.
func villageTiles(center location.Location) [][2]int {
	const reach = villageRadius + villageLeg + escortTileMargin
	var tiles [][2]int
	for _, dx := range []int{-reach, 0, reach} {
		for _, dy := range []int{-reach, 0, reach} {
			if t := escortTile(center.X+dx, center.Y+dy); !slices.Contains(tiles, t) {
				tiles = append(tiles, t)
			}
		}
	}
	return tiles
}

// villageCases draws n walks around center that a straight move cannot make:
// an origin within villageRadius, a target at most villageLeg away, both
// snapped to the geodata layer nearest the village's height.
func villageCases(e *engine.Engine, center location.Location, seed int64, n int) []pathCase {
	r := rand.New(rand.NewSource(seed))
	point := func(x, y int) location.Location {
		return location.Location{X: x, Y: y, Z: int(e.Height(x, y, center.Z))}
	}
	var cases []pathCase
	for tries := 0; len(cases) < n && tries < 100*n; tries++ {
		ox := center.X + r.Intn(2*villageRadius+1) - villageRadius
		oy := center.Y + r.Intn(2*villageRadius+1) - villageRadius
		tx := ox + r.Intn(2*villageLeg+1) - villageLeg
		ty := oy + r.Intn(2*villageLeg+1) - villageLeg
		c := pathCase{origin: point(ox, oy), target: point(tx, ty)}
		if !e.CanMove(c.origin.X, c.origin.Y, c.origin.Z, c.target.X, c.target.Y, c.target.Z) {
			cases = append(cases, c)
		}
	}
	return cases
}

// BenchmarkFinderVillage measures FindInto on starting-village walks that
// need a search, per mode: the move workload of #5413. It runs only where
// the shared datapack's geodata is present.
func BenchmarkFinderVillage(b *testing.B) {
	for i, v := range starterVillages {
		b.Run(v.name, func(b *testing.B) {
			e := loadGeodataTiles(b, villageTiles(v.center))
			cases := villageCases(e, v.center, int64(i+1), 200)
			for _, m := range benchModes {
				options := DefaultOptions()
				options.Mode = m.mode
				finder := New(e, options)
				routed, failed := splitByResult(finder, cases)
				b.Logf("%s %s: %d routed, %d failed", v.name, m.name, len(routed), len(failed))
				b.Run(m.name, func(b *testing.B) {
					benchmarkCases(b, finder, "routed", routed)
					benchmarkCases(b, finder, "failed", failed)
				})
			}
		})
	}
}
