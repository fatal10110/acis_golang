package world

import (
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
)

// relocateBenchPlayer is a Player+Observer double for the region-crossing
// hot path. Discover/Forget are no-ops so the benchmark isolates relocate's
// own allocations.
type relocateBenchPlayer struct {
	Presence
	RelocateScratch
	id int32
}

func (p *relocateBenchPlayer) ObjectID() int32       { return p.id }
func (p *relocateBenchPlayer) Discover(Tracked)      {}
func (p *relocateBenchPlayer) Forget(Tracked)        {}
func (p *relocateBenchPlayer) Kind() actor.Kind      { return actor.KindPlayer }
func (p *relocateBenchPlayer) CharacterName() string { return "" }

type relocateBenchObserver struct {
	Presence
	id int32
}

func (o *relocateBenchObserver) ObjectID() int32  { return o.id }
func (*relocateBenchObserver) Kind() actor.Kind   { return actor.KindNPC }
func (o *relocateBenchObserver) Discover(Tracked) {}
func (o *relocateBenchObserver) Forget(Tracked)   {}

func regionCenter(tileX, tileY int) (x, y int) {
	return MinX + tileX*regionSize + regionSize/2, MinY + tileY*regionSize + regionSize/2
}

// setupRelocateBench seeds n Observer-tagged neighbors into the three
// regions a player leaves and the three it enters when walking one region
// east from an interior tile, so every neighbor produces Discover/Forget
// work on the crossing.
func setupRelocateBench(n int) (s *State, p *relocateBenchPlayer, x0, y, x1 int) {
	s = New()
	const tileX, tileY = 10, 10
	x0, y = regionCenter(tileX, tileY)
	x1, _ = regionCenter(tileX+1, tileY)

	// Stationary players on the shared band keep leave and enter columns
	// active so setActive/notifyActivity do not run on the crossing.
	s.Spawn(&relocateBenchPlayer{id: int32(n + 10)}, x0, y, 0, 0)
	s.Spawn(&relocateBenchPlayer{id: int32(n + 11)}, x1, y, 0, 0)

	leave := [3][2]int{{tileX - 1, tileY - 1}, {tileX - 1, tileY}, {tileX - 1, tileY + 1}}
	enter := [3][2]int{{tileX + 2, tileY - 1}, {tileX + 2, tileY}, {tileX + 2, tileY + 1}}
	half := n / 2
	for i := 0; i < n; i++ {
		var tx, ty int
		if i < half {
			cell := leave[i%3]
			tx, ty = cell[0], cell[1]
		} else {
			cell := enter[i%3]
			tx, ty = cell[0], cell[1]
		}
		ox, oy := regionCenter(tx, ty)
		s.Spawn(&relocateBenchObserver{id: int32(i + 2)}, ox, oy, 0, 0)
	}

	p = &relocateBenchPlayer{id: 1}
	s.Spawn(p, x0, y, 0, 0)
	return s, p, x0, y, x1
}

func TestRelocatePlayerRegionCrossingAllocs(t *testing.T) {
	// p embeds RelocateScratch, so relocate reuses its notifications and
	// objects buffers across crossings instead of making fresh ones per
	// call. Bound is loose on purpose: it must catch a regression back to
	// grow-from-nil (11+ allocs at 300, 17+ at 1500) or back to a
	// per-crossing make (2 at 300/1500, see #2288) without depending on
	// exact inlining or GC timing. Steady state is 0.
	for _, tt := range []struct {
		n   int
		max float64
	}{
		{300, 0},
		{1500, 0},
	} {
		t.Run(fmt.Sprintf("nearby=%d", tt.n), func(t *testing.T) {
			s, p, x0, y, x1 := setupRelocateBench(tt.n)
			i := 0
			var moveErr error
			got := testing.AllocsPerRun(100, func() {
				i++
				dst := x1
				if i%2 == 1 {
					dst = x0
				}
				moveErr = s.Move(p, dst, y, 0)
			})
			if moveErr != nil {
				t.Fatal(moveErr)
			}
			if got > tt.max {
				t.Fatalf("relocate allocations per player region crossing = %v, want <= %v (grow-from-nil was 11 at 300 / 17 at 1500)", got, tt.max)
			}
		})
	}
}

func BenchmarkRelocatePlayerRegionCrossing(b *testing.B) {
	for _, n := range []int{50, 300, 1500} {
		b.Run(fmt.Sprintf("nearby=%d", n), func(b *testing.B) {
			s, p, x0, y, x1 := setupRelocateBench(n)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				dstX := x1
				if i%2 == 1 {
					dstX = x0
				}
				if err := s.Move(p, dstX, y, 0); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// parallelWorld spreads 512 non-player objects over 64 regions, 8 per
// region, so each parallel benchmark worker owns one object in its own
// region: the hot spot is shared world state, not the objects themselves.
func parallelWorld() (*State, []*regionTestObject, []int) {
	s := New()
	var objs []*regionTestObject
	var xs []int
	for r := range 64 {
		x, y := regionCenter(10+(r%8)*3, 10+(r/8)*3)
		for i := range 8 {
			o := &regionTestObject{id: int32(r*8 + i + 1)}
			s.Spawn(o, x+i, y, 0, 0)
			objs = append(objs, o)
			xs = append(xs, x)
		}
	}
	return s, objs, xs
}

// BenchmarkParallel* run every CPU against the world at once; run with
// -cpu 1,8 to see how the same-region Move and known-list scan paths scale.
func BenchmarkParallelSameRegionMove(b *testing.B) {
	s, objs, xs := parallelWorld()
	var next atomic.Int32
	b.RunParallel(func(pb *testing.PB) {
		w := int(next.Add(1)-1) * 8 % len(objs)
		o, x := objs[w], xs[w]
		y := o.Y()
		for i := 0; pb.Next(); i++ {
			_ = s.Move(o, x+i%64, y, 0)
		}
	})
}

func BenchmarkParallelAppendKnown(b *testing.B) {
	s, objs, _ := parallelWorld()
	var next atomic.Int32
	b.RunParallel(func(pb *testing.PB) {
		o := objs[int(next.Add(1)-1)*8%len(objs)]
		var buf []Tracked
		for pb.Next() {
			buf = s.AppendKnown(buf[:0], o)
		}
	})
}

func BenchmarkParallelMoveAndAppendKnown(b *testing.B) {
	s, objs, xs := parallelWorld()
	var next atomic.Int32
	b.RunParallel(func(pb *testing.PB) {
		w := int(next.Add(1)-1) * 8 % len(objs)
		o, x := objs[w], xs[w]
		y := o.Y()
		var buf []Tracked
		for i := 0; pb.Next(); i++ {
			if i%4 == 0 {
				buf = s.AppendKnown(buf[:0], o)
			} else {
				_ = s.Move(o, x+i%64, y, 0)
			}
		}
	})
}

// setupItemPile drops n non-observing objects, standing in for ground items,
// on one spot with a player in sight of it.
func setupItemPile(n int) (s *State, x, y int) {
	s = New()
	x, y = regionCenter(10, 10)
	for i := range n {
		s.Spawn(&regionTestObject{id: int32(i + 100)}, x, y, 0, 0)
	}
	s.Spawn(&relocateBenchPlayer{id: 2}, x, y, 0, 0)
	return s, x, y
}

// An item observes nothing, so dropping one beside a pile and picking it up
// again allocates what it does on bare ground: no notification buffer sized
// by the pile.
func TestItemPlacementBesidePileAllocatesNothingForThePile(t *testing.T) {
	allocs := func(pile int) float64 {
		s, x, y := setupItemPile(pile)
		item := &regionTestObject{id: 1}
		return testing.AllocsPerRun(100, func() {
			s.Spawn(item, x, y, 0, 0)
			s.Despawn(item)
		})
	}
	if bare, piled := allocs(0), allocs(1000); piled > bare {
		t.Fatalf("allocations per item spawn and despawn = %v beside 1000 items, %v on bare ground", piled, bare)
	}
}

// BenchmarkSpawnItemBesidePile spawns and despawns one item beside 16,000
// items and one player.
func BenchmarkSpawnItemBesidePile(b *testing.B) {
	s, x, y := setupItemPile(16000)
	item := &regionTestObject{id: 1}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		s.Spawn(item, x, y, 0, 0)
		s.Despawn(item)
	}
}
