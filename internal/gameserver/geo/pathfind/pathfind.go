package pathfind

import (
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/geo/block"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/engine"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
)

// Finder computes geodata paths with A* over cell centers.
type Finder struct {
	engine  *engine.Engine
	options Options
	scratch sync.Pool
}

// New builds a Finder over one geodata engine.
func New(e *engine.Engine, options Options) *Finder {
	return &Finder{
		engine:  e,
		options: options,
		scratch: sync.Pool{New: func() any {
			return &searchScratch{}
		}},
	}
}

// Find returns a path from origin to target as corner points plus the final target cell,
// and the path's total weighted cost. The returned slice omits the origin. ok is false
// when no path was found within MaxIterations, in which case the other results are zero.
func (f *Finder) Find(origin, target location.Location) ([]location.Location, int, bool) {
	return f.FindInto(nil, origin, target)
}

// FindInto is Find with caller-owned result storage. dst is reset before use.
func (f *Finder) FindInto(dst []location.Location, origin, target location.Location) ([]location.Location, int, bool) {
	return f.find(dst, origin, target, true, nil)
}

// FindTraced is Find recording into tr how long the search took, as a red
// point over the origin cell, then, for a route of three points or more,
// each corner the smoothing dropped in red and kept in green, and the
// smoothed route's segments in green from origin.
func (f *Finder) FindTraced(origin, target location.Location, tr *engine.Trace) ([]location.Location, bool) {
	path, _, ok := f.find(nil, origin, target, true, tr)
	return path, ok
}

// HasPath reports whether origin can reach target without building a result path.
func (f *Finder) HasPath(origin, target location.Location) bool {
	_, _, ok := f.find(nil, origin, target, false, nil)
	return ok
}

// maxTargetHeightGap is the search pre-gate: reject outright when the
// target's own nearest geodata height lies more than this far from the
// requested target Z.
const maxTargetHeightGap = 500

func (f *Finder) find(dst []location.Location, origin, target location.Location, buildResult bool, tr *engine.Trace) ([]location.Location, int, bool) {
	dst = dst[:0]
	if f == nil || f.engine == nil || engine.OutOfWorld(origin.X, origin.Y) || engine.OutOfWorld(target.X, target.Y) {
		return dst, 0, false
	}
	// Reject outright when either endpoint has no loaded geodata, before
	// resolving any height.
	if !f.engine.HasGeo(origin.X, origin.Y) || !f.engine.HasGeo(target.X, target.Y) {
		return dst, 0, false
	}

	scratch, _ := f.scratch.Get().(*searchScratch)
	if scratch == nil {
		scratch = &searchScratch{}
	}
	scratch.reset()
	defer f.scratch.Put(scratch)

	start := scratch.newNodeFromWorld(origin.X, origin.Y, int(f.engine.Height(origin.X, origin.Y, origin.Z)))
	start.nswe = f.engine.NSWENearest(start.gx, start.gy, start.z)
	goal := scratch.newNodeFromWorld(target.X, target.Y, int(f.engine.Height(target.X, target.Y, target.Z)))
	goal.nswe = f.engine.NSWENearest(goal.gx, goal.gy, goal.z)

	if gap := goal.z - target.Z; gap > maxTargetHeightGap || -gap > maxTargetHeightGap {
		return dst, 0, false
	}

	// A search that starts on its goal cell has no route to walk.
	if start.key() == goal.key() {
		return dst, 0, false
	}

	var began time.Time
	if tr != nil {
		began = time.Now()
	}
	var path []location.Location
	var cost int
	var ok bool
	switch f.options.Mode {
	case ModeReference:
		path, cost, ok = f.findForward(dst, start, goal, buildResult, true, scratch)
	case ModeForward:
		path, cost, ok = f.findForward(dst, start, goal, buildResult, false, scratch)
	default:
		// Parity exception #4791: the default search finds the same targets
		// as reference mode along different waypoints at a different cost.
		path, cost, ok = f.findBidirectional(dst, start, goal, buildResult, scratch)
	}

	if ok && tr != nil {
		tr.Point(strconv.FormatInt(time.Since(began).Milliseconds(), 10)+"ms", engine.TraceRed, true, engine.WorldX(start.gx), engine.WorldY(start.gy), start.z+16)
	}
	if ok && buildResult && len(path) >= 3 {
		path = f.collapseWaypoints(origin.X, origin.Y, start.z, path, tr)
		if tr != nil {
			prev := origin
			for i, next := range path {
				tr.Line("Segment #"+strconv.Itoa(i+1), engine.TraceGreen, true, prev.X, prev.Y, prev.Z, next.X, next.Y, next.Z)
				prev = next
			}
		}
	}
	return path, cost, ok
}

// collapseWaypoints is the post-search smoothing: a single forward pass
// over the returned waypoints that drops waypoint B whenever a straight move
// from the current anchor (starting at origin) reaches the following
// waypoint C directly, with no distance cap on the CanMove check. The
// anchor only advances to B when B is kept; on a successful skip it stays
// put so a chain of mutually visible points can collapse across more than
// one removal. The final waypoint (the target) is never subject to removal.
func (f *Finder) collapseWaypoints(originX, originY, originZ int, path []location.Location, tr *engine.Trace) []location.Location {
	ax, ay, az := originX, originY, originZ
	j := 0
	for i := 0; i < len(path)-1; i++ {
		next := path[i+1]
		b := path[i]
		if f.engine.CanMove(ax, ay, az, next.X, next.Y, next.Z) {
			tr.Point("", engine.TraceRed, false, b.X, b.Y, b.Z)
			continue
		}
		tr.Point("", engine.TraceGreen, false, b.X, b.Y, b.Z)
		path[j] = b
		j++
		ax, ay, az = b.X, b.Y, b.Z
	}
	path[j] = path[len(path)-1]
	j++
	return path[:j]
}

// findForward is the single-frontier search. With reference set it is
// reference mode: every node keeps seq 0, so the heap orders by f alone and
// ties fall out of its sift order, and candidates take addReferenceCandidate.
func (f *Finder) findForward(dst []location.Location, start, goal *node, buildResult, reference bool, scratch *searchScratch) ([]location.Location, int, bool) {
	start.h = f.heuristic(start, goal)
	start.f = start.h

	opened := &scratch.opened
	opened.push(start)

	scratch.set.slot(start.key()).fwd = start.id
	seq := int64(1)
	iterations := 0

	for opened.Len() > 0 && iterations < f.options.MaxIterations {
		current := opened.pop()

		if current.gx == goal.gx && current.gy == goal.gy && current.z == goal.z {
			if !buildResult {
				return dst, current.g, true
			}
			return buildPath(dst, current), current.g, true
		}

		f.expandForward(current, goal, &seq, reference, scratch)

		iterations++
	}

	return dst, 0, false
}

func (f *Finder) findBidirectional(dst []location.Location, start, goal *node, buildResult bool, scratch *searchScratch) ([]location.Location, int, bool) {
	start.h = f.heuristic(start, goal)
	start.f = start.h
	start.seq = 1
	goal.h = f.heuristic(goal, start)
	goal.f = goal.h
	goal.seq = 2

	scratch.opened.push(start)
	scratch.set.slot(start.key()).fwd = start.id
	scratch.backOpened.push(goal)
	scratch.set.slot(goal.key()).back = goal.id

	// A popped node meets the other frontier wherever that frontier holds
	// the same cell, whether it is still queued there or already expanded.
	seq := int64(3)
	iterations := 0
	for scratch.opened.Len() > 0 && scratch.backOpened.Len() > 0 && iterations < f.options.MaxIterations {
		if scratch.opened[0].f <= scratch.backOpened[0].f {
			current := scratch.opened.pop()
			if id := scratch.set.lookup(current.key()).back; id != 0 {
				meet := scratch.nodes.at(id)
				if !buildResult {
					return dst, current.g + meet.g, true
				}
				return buildBidirectionalPath(dst, current, meet, scratch), current.g + meet.g, true
			}
			f.expandForward(current, goal, &seq, false, scratch)
		} else {
			current := scratch.backOpened.pop()
			if id := scratch.set.lookup(current.key()).fwd; id != 0 {
				meet := scratch.nodes.at(id)
				if !buildResult {
					return dst, current.g + meet.g, true
				}
				return buildBidirectionalPath(dst, meet, current, scratch), current.g + meet.g, true
			}
			f.expandBackward(current, start, &seq, scratch)
		}
		iterations++
	}

	return dst, 0, false
}

type node struct {
	gx     int
	gy     int
	z      int
	nswe   block.NSWE
	g      int
	h      int
	f      int
	seq    int64
	parent *node
	// id is the node's nodeArena id.
	id int32
}

func (n *node) key() uint64 {
	return cellKey(n.gx, n.gy, n.z)
}

// nodeHeap is a binary min-heap ordered by f, then by seq. In the default
// searches every node carries a distinct seq, so the order is total and the
// pop sequence depends only on what was pushed, not on the heap's internal
// layout. Reference mode leaves every seq at 0: ties then pop in the heap's
// own sift order, which is that mode's contract, so push and pop must keep
// moving an entry only past a strictly greater one.
type nodeHeap []*node

func (h nodeHeap) Len() int { return len(h) }

func (a *node) before(b *node) bool {
	if a.f != b.f {
		return a.f < b.f
	}
	return a.seq < b.seq
}

func (h *nodeHeap) push(n *node) {
	*h = append(*h, n)
	q := *h
	i := len(q) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !n.before(q[parent]) {
			break
		}
		q[i] = q[parent]
		i = parent
	}
	q[i] = n
}

func (h *nodeHeap) pop() *node {
	q := *h
	top := q[0]
	last := len(q) - 1
	n := q[last]
	q[last] = nil
	q = q[:last]
	*h = q
	if last == 0 {
		return top
	}
	i := 0
	for {
		child := 2*i + 1
		if child >= last {
			break
		}
		if right := child + 1; right < last && q[right].before(q[child]) {
			child = right
		}
		if !q[child].before(n) {
			break
		}
		q[i] = q[child]
		i = child
	}
	q[i] = n
	return top
}

type searchScratch struct {
	opened     nodeHeap
	backOpened nodeHeap
	set        nodeSet
	cells      cellCache
	nodes      nodeArena
	pathNodes  []*node
}

// reset readies the scratch for the next search. The heaps and path list
// only ever point into nodes, which the scratch keeps anyway, so they are
// truncated without clearing.
func (s *searchScratch) reset() {
	s.opened = s.opened[:0]
	s.backOpened = s.backOpened[:0]
	s.set.reset()
	s.cells.reset()
	s.nodes.reset()
	s.pathNodes = s.pathNodes[:0]
}

func (s *searchScratch) newNodeFromWorld(worldX, worldY, z int) *node {
	return s.newNode(engine.GeoX(worldX), engine.GeoY(worldY), z)
}

func (s *searchScratch) newNode(gx, gy, z int) *node {
	n := s.nodes.alloc()
	n.gx, n.gy, n.z = gx, gy, z
	return n
}

// cardinalSteps are the four straight neighbor expansions: N, S, W, E, in
// that order. Corner (diagonal) gating below indexes into this array by
// direction to pick the X and Y flags each diagonal must pass.
var cardinalSteps = [4]struct {
	dx, dy int
	flag   block.NSWE
}{
	{dx: 0, dy: -1, flag: block.North},
	{dx: 0, dy: 1, flag: block.South},
	{dx: -1, dy: 0, flag: block.West},
	{dx: 1, dy: 0, flag: block.East},
}

const maxSmoothCells = 32

const (
	dirN = iota
	dirS
	dirW
	dirE
)

// cornerSteps are the four diagonal neighbor expansions, in order:
// NW, NE, SW, SE. xDir/yDir name which cardinalSteps entries supply the
// mutual-mask gate for this diagonal.
var cornerSteps = [4]struct {
	dx, dy     int
	xDir, yDir int
}{
	{dx: -1, dy: -1, xDir: dirW, yDir: dirN},
	{dx: 1, dy: -1, xDir: dirE, yDir: dirN},
	{dx: -1, dy: 1, xDir: dirW, yDir: dirS},
	{dx: 1, dy: 1, xDir: dirE, yDir: dirS},
}

// expand generates current's neighbor candidates from each cell's decoded
// NSWE mask, then addCandidate may smooth the parent link when a bounded
// direct movement check proves that shortcut is cheaper.
func (f *Finder) expand(current, goal *node, seq *int64, scratch *searchScratch) {
	f.expandForward(current, goal, seq, false, scratch)
}

// expandForward adds current's neighbors: N, S, W, E where current's mask
// allows the step, then each corner whose two flanks allow the turn into
// each other. reference selects addReferenceCandidate over addCandidate.
func (f *Finder) expandForward(current, goal *node, seq *int64, reference bool, scratch *searchScratch) {
	if current.nswe == block.NoDirections {
		return
	}

	z := current.z + block.CellIgnoreHeight

	var cardinalNSWE [4]block.NSWE
	for i, step := range cardinalSteps {
		if !current.nswe.Allows(step.flag) {
			continue
		}
		gx, gy := current.gx+step.dx, current.gy+step.dy
		cell := f.readCell(&scratch.cells, gx, gy, z)
		if !cell.ok {
			continue
		}
		cardinalNSWE[i] = cell.nswe
		if reference {
			f.addReferenceCandidate(current, goal, scratch, gx, gy, cell.height, cell.nswe, false)
			continue
		}
		f.addCandidate(current, goal, seq, scratch, gx, gy, cell.height, cell.nswe, false)
	}

	for _, corner := range cornerSteps {
		nsweX := cardinalNSWE[corner.xDir]
		nsweY := cardinalNSWE[corner.yDir]
		flagX := cardinalSteps[corner.xDir].flag
		flagY := cardinalSteps[corner.yDir].flag
		if !nsweX.Allows(flagY) || !nsweY.Allows(flagX) {
			continue
		}

		// A flank only allows the turn once its cardinal read above
		// succeeded at this z, so that read is the flank's answer.
		gx, gy := current.gx+corner.dx, current.gy+corner.dy
		cell := f.readCell(&scratch.cells, gx, gy, z)
		if !cell.ok {
			continue
		}
		if reference {
			f.addReferenceCandidate(current, goal, scratch, gx, gy, cell.height, cell.nswe, true)
			continue
		}
		f.addCandidate(current, goal, seq, scratch, gx, gy, cell.height, cell.nswe, true)
	}
}

func (f *Finder) expandBackward(current, goal *node, seq *int64, scratch *searchScratch) {
	// The corner gates re-read the cardinal neighbors and every candidate is
	// checked against current's own cell. Both answers depend only on the
	// cell and z, so each is resolved once per expansion.
	z := current.z + block.CellIgnoreHeight
	match := currentMatch{finder: f, cells: &scratch.cells, current: current}
	var cardinal [4]cellRead
	for i, step := range cardinalSteps {
		gx, gy := current.gx-step.dx, current.gy-step.dy
		cardinal[i] = f.readCell(&scratch.cells, gx, gy, z)
		height, nswe, ok := f.backwardCandidateNSWE(gx, gy, cardinal[i], &match)
		if !ok || !nswe.Allows(step.flag) {
			continue
		}
		f.addBackwardCandidate(current, goal, seq, scratch, gx, gy, height, nswe, false)
	}

	for _, corner := range cornerSteps {
		flagX := cardinalSteps[corner.xDir].flag
		flagY := cardinalSteps[corner.yDir].flag
		gx, gy := current.gx-corner.dx, current.gy-corner.dy
		height, nswe, ok := f.backwardCandidateNSWE(gx, gy, f.readCell(&scratch.cells, gx, gy, z), &match)
		if !ok || !nswe.Allows(flagX|flagY) {
			continue
		}

		// The flanking cells are current's yDir and xDir cardinal
		// neighbors, already read at z when the corner sits on current's
		// level.
		candidateZ := height + block.CellIgnoreHeight
		cellX, cellY := cardinal[corner.yDir], cardinal[corner.xDir]
		if candidateZ != z {
			cellX = f.readCell(&scratch.cells, gx+corner.dx, gy, candidateZ)
			cellY = f.readCell(&scratch.cells, gx, gy+corner.dy, candidateZ)
		}
		if !cellX.ok || !cellX.nswe.Allows(flagY) {
			continue
		}
		if !cellY.ok || !cellY.nswe.Allows(flagX) {
			continue
		}
		f.addBackwardCandidate(current, goal, seq, scratch, gx, gy, height, nswe, true)
	}
}

// cellRead is one candidateNSWE answer.
type cellRead struct {
	height int
	nswe   block.NSWE
	ok     bool
}

// candidateNSWE resolves a candidate cell's own decoded height and NSWE
// mask from the nearest geodata layer at or below z.
func (f *Finder) candidateNSWE(gx, gy, z int) (height int, nswe block.NSWE, ok bool) {
	worldX, worldY := engine.WorldX(gx), engine.WorldY(gy)
	if engine.OutOfWorld(worldX, worldY) {
		return 0, 0, false
	}
	h, m, found := f.engine.NodeBelow(gx, gy, z)
	if !found {
		return 0, 0, false
	}
	return int(h), m, true
}

// currentMatch reports, for one backward expansion, whether a step from a
// candidate's layer lands back on current's: the at-or-below resolve of
// current's cell at z must answer current's height. That depends on z
// alone, so each z is resolved once.
type currentMatch struct {
	finder  *Finder
	cells   *cellCache
	current *node
	n       int
	z       [8]int
	ok      [8]bool
}

func (m *currentMatch) at(z int) bool {
	for i := range m.n {
		if m.z[i] == z {
			return m.ok[i]
		}
	}
	cell := m.finder.readCell(m.cells, m.current.gx, m.current.gy, z)
	ok := cell.ok && cell.height == m.current.z
	if m.n < len(m.z) {
		m.z[m.n], m.ok[m.n] = z, ok
		m.n++
	}
	return ok
}

// backwardCandidateNSWE picks the candidate cell's layer a backward step
// reaches: below, the cell's own at-or-below read at current's z, when it
// leads back to current; otherwise the highest layer at or above that z
// which does.
func (f *Finder) backwardCandidateNSWE(gx, gy int, below cellRead, match *currentMatch) (height int, nswe block.NSWE, ok bool) {
	if below.ok && match.at(below.height+block.CellIgnoreHeight) {
		return below.height, below.nswe, true
	}
	if engine.OutOfWorld(engine.WorldX(gx), engine.WorldY(gy)) {
		return 0, 0, false
	}
	h, n, found := f.engine.NodeAtOrAbove(gx, gy, match.current.z+block.CellIgnoreHeight, func(candidateHeight int16) bool {
		return match.at(int(candidateHeight) + block.CellIgnoreHeight)
	})
	if !found {
		return 0, 0, false
	}
	return int(h), n, true
}

// addCandidate dedups against already explored/queued nodes, weights the grid
// step by the candidate's own NSWE mask, then keeps a parent-skip shortcut
// only when its straight-line cost is lower and the bounded direct movement
// check succeeds.
func (f *Finder) addCandidate(current, goal *node, seq *int64, scratch *searchScratch, gx, gy, height int, nswe block.NSWE, diagonal bool) {
	// Nothing below touches the set again before slot is written, so its
	// pointer stays valid.
	slot := scratch.set.slot(cellKey(gx, gy, height))
	if slot.fwd != 0 {
		return
	}

	weight := f.options.stepWeight(nswe, diagonal)

	// Corner-cut candidates can pass the NSWE mutual-mask gate in expand yet
	// still cross terrain CanMove would reject: on multilayer cells, the
	// diagonal target's own height (resolved independently via NodeBelow)
	// doesn't guarantee a walkable straight line from current, since
	// CanMove's line-walk visits the corner's flanking cells rather than
	// jumping straight to the target the way candidate generation does.
	// Cardinal steps need no such check: CanMove's single-iteration walk
	// for an axis-aligned 1-cell step resolves the same NodeBelow call
	// candidate generation already used, so it can never disagree.
	//
	// Both connectivity checks are CanMove line-walks, so each runs only
	// once its answer can change the outcome: a cheaper parent-skip that
	// holds makes the corner's own check moot, and a costlier one is worth
	// trying only when the corner is not reachable from current.
	parent := current
	cost := current.g + weight
	smoothable := current.parent != nil && withinSmoothRange(current.parent, gx, gy, height)
	smoothed := 0
	if smoothable {
		smoothed = current.parent.g + f.straightLineCost(current.parent, gx, gy, height, nswe)
	}
	switch {
	case smoothable && smoothed < cost && f.canMoveDirect(current.parent, gx, gy, height):
		parent, cost = current.parent, smoothed
	case !diagonal || f.canMoveDirect(current, gx, gy, height):
	case smoothable && smoothed >= cost && f.canMoveDirect(current.parent, gx, gy, height):
		parent, cost = current.parent, smoothed
	default:
		return
	}

	n := scratch.newNode(gx, gy, height)
	n.nswe = nswe
	n.g = cost
	n.parent = parent
	n.seq = *seq
	*seq = *seq + 1
	n.h = f.heuristic(n, goal)
	n.f = n.g + n.h
	scratch.opened.push(n)
	slot.fwd = n.id
}

// addReferenceCandidate is reference mode's step: a cell already queued or
// expanded is skipped whatever its cost, and a new one is parented on
// current at the grid weight of its own NSWE mask, with no movement check.
func (f *Finder) addReferenceCandidate(current, goal *node, scratch *searchScratch, gx, gy, height int, nswe block.NSWE, diagonal bool) {
	slot := scratch.set.slot(cellKey(gx, gy, height))
	if slot.fwd != 0 {
		return
	}
	n := scratch.newNode(gx, gy, height)
	n.nswe = nswe
	n.g = current.g + f.options.stepWeight(nswe, diagonal)
	n.parent = current
	n.h = f.heuristic(n, goal)
	n.f = n.g + n.h
	scratch.opened.push(n)
	slot.fwd = n.id
}

func (f *Finder) addBackwardCandidate(current, goal *node, seq *int64, scratch *searchScratch, gx, gy, height int, nswe block.NSWE, diagonal bool) {
	// See addCandidate: the slot pointer stays valid until it is written.
	slot := scratch.set.slot(cellKey(gx, gy, height))
	if slot.back != 0 {
		return
	}

	weight := f.options.MoveWeight
	if diagonal {
		weight = f.options.MoveWeightDiag
	}
	if current.nswe != block.AllDirections {
		if diagonal {
			weight = f.options.obstacleWeightDiag()
		} else {
			weight = f.options.ObstacleWeight
		}
	}

	// See the matching comment in addCandidate: corner-cut candidates need
	// their own direct-connectivity check on multilayer terrain, cardinal
	// steps don't. The checks run in the same order as there.
	parent := current
	cost := current.g + weight
	smoothable := current.parent != nil && withinSmoothRangeFrom(gx, gy, height, current.parent.gx, current.parent.gy, current.parent.z)
	smoothed := 0
	if smoothable {
		smoothed = current.parent.g + f.straightLineCostFrom(gx, gy, height, current.parent.gx, current.parent.gy, current.parent.z, current.parent.nswe)
	}
	switch {
	case smoothable && smoothed < cost && f.canMoveTo(gx, gy, height, current.parent):
		parent, cost = current.parent, smoothed
	case !diagonal || f.canMoveTo(gx, gy, height, current):
	case smoothable && smoothed >= cost && f.canMoveTo(gx, gy, height, current.parent):
		parent, cost = current.parent, smoothed
	default:
		return
	}

	n := scratch.newNode(gx, gy, height)
	n.nswe = nswe
	n.g = cost
	n.parent = parent
	n.seq = *seq
	*seq = *seq + 1
	n.h = f.heuristic(n, goal)
	n.f = n.g + n.h
	scratch.backOpened.push(n)
	slot.back = n.id
}

func (f *Finder) canMoveDirect(from *node, gx, gy, height int) bool {
	return f.engine.CanMove(
		engine.WorldX(from.gx), engine.WorldY(from.gy), from.z,
		engine.WorldX(gx), engine.WorldY(gy), height,
	)
}

// canMoveTo is canMoveDirect in the backward direction: from the cell to
// node.
func (f *Finder) canMoveTo(gx, gy, height int, to *node) bool {
	return f.engine.CanMove(
		engine.WorldX(gx), engine.WorldY(gy), height,
		engine.WorldX(to.gx), engine.WorldY(to.gy), to.z,
	)
}

func withinSmoothRange(from *node, gx, gy, height int) bool {
	return withinSmoothRangeFrom(from.gx, from.gy, from.z, gx, gy, height)
}

// withinSmoothRangeFrom bounds the search's parent-skip smoothing to
// maxSmoothCells geodata cells. It is a search-cost cap, not a game range
// gate, so the exact boundary stays inside.
func withinSmoothRangeFrom(fromGX, fromGY, fromZ, toGX, toGY, toZ int) bool {
	dx := toGX - fromGX
	dy := toGY - fromGY
	dz := (toZ - fromZ) / block.CellHeight
	return location.In3DRange(0, 0, 0, dx, dy, dz, maxSmoothCells)
}

func (f *Finder) straightLineCost(from *node, gx, gy, height int, nswe block.NSWE) int {
	return f.straightLineCostFrom(from.gx, from.gy, from.z, gx, gy, height, nswe)
}

func (f *Finder) straightLineCostFrom(fromGX, fromGY, fromZ, toGX, toGY, toZ int, nswe block.NSWE) int {
	dx := toGX - fromGX
	dy := toGY - fromGY
	dz := (toZ - fromZ) / block.CellHeight
	weight := f.options.MoveWeight
	if nswe != block.AllDirections {
		weight = f.options.ObstacleWeight
	}
	return int(math.Sqrt(float64(dx*dx+dy*dy+dz*dz)) * float64(weight))
}

func (f *Finder) heuristic(from, to *node) int {
	dx := from.gx - to.gx
	if dx < 0 {
		dx = -dx
	}
	dy := from.gy - to.gy
	if dy < 0 {
		dy = -dy
	}
	dz := from.z - to.z
	if dz < 0 {
		dz = -dz
	}
	return int(math.Sqrt(float64(dx*dx+dy*dy+(dz/block.CellHeight)*(dz/block.CellHeight))) * float64(f.options.HeuristicWeight))
}

func buildPath(path []location.Location, goal *node) []location.Location {
	dx, dy := 0, 0

	for current, parent := goal, goal.parent; parent != nil; current, parent = parent, parent.parent {
		nx := parent.gx - current.gx
		ny := parent.gy - current.gy
		if dx != nx || dy != ny {
			path = append(path, location.Location{
				X: engine.WorldX(current.gx),
				Y: engine.WorldY(current.gy),
				Z: current.z,
			})
			dx = nx
			dy = ny
		}
	}

	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

func buildBidirectionalPath(path []location.Location, fromStart, fromGoal *node, scratch *searchScratch) []location.Location {
	nodes := scratch.pathNodes[:0]
	for n := fromStart; n != nil; n = n.parent {
		nodes = append(nodes, n)
	}
	for i, j := 0, len(nodes)-1; i < j; i, j = i+1, j-1 {
		nodes[i], nodes[j] = nodes[j], nodes[i]
	}
	for n := fromGoal.parent; n != nil; n = n.parent {
		nodes = append(nodes, n)
	}
	scratch.pathNodes = nodes
	return buildPathFromNodes(path, nodes)
}

func buildPathFromNodes(path []location.Location, nodes []*node) []location.Location {
	for i := 1; i < len(nodes); i++ {
		dx := nodes[i].gx - nodes[i-1].gx
		dy := nodes[i].gy - nodes[i-1].gy
		if i < len(nodes)-1 {
			nextDX := nodes[i+1].gx - nodes[i].gx
			nextDY := nodes[i+1].gy - nodes[i].gy
			if dx == nextDX && dy == nextDY {
				continue
			}
		}
		path = append(path, location.Location{
			X: engine.WorldX(nodes[i].gx),
			Y: engine.WorldY(nodes[i].gy),
			Z: nodes[i].z,
		})
	}
	return path
}
