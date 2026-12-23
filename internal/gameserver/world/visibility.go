package world

import (
	"fmt"
	"iter"
	"slices"
	"sync"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
)

// Tracked is anything that can be placed on the world grid: an
// identifiable object of a known Kind carrying a Presence.
type Tracked interface {
	ObjectID() int32
	Kind() actor.Kind
	presence() *Presence
}

// Observer is implemented by tracked objects that react when another
// object enters or leaves their sight range — the 3x3 block of regions
// around their own. Callbacks run after the subject has entered its destination
// region or left the grid, with the world lock released. Discover and Forget run
// on whichever goroutine drives the region transition, so implementations must
// be safe to call concurrently and return promptly without blocking. They send
// before returning rather than posting to the observer's queue: the subject's
// next updates go out from the goroutine that moved it, and a deferred info
// packet would reach the observer's client after them. They must
// not call State's transition methods (Spawn, Move, Despawn, or DespawnAll)
// from a callback: the subject's placement is still being delivered, and two
// callbacks repositioning each other's subjects would wait on each other.
// Read-only queries such as Knows, AppendKnown and RegionActivity are safe;
// AppendKnown and ForEachKnown for the subject still resolve the neighborhood
// it left until its callbacks finish.
// Panics propagate and skip remaining callbacks, but region membership remains
// consistent.
type Observer interface {
	// Discover tells the observer that obj just became visible to it.
	Discover(obj Tracked)
	// Forget tells the observer that obj just left its visible range.
	Forget(obj Tracked)
}

// RegionWatcher is implemented by tracked players that react when a region
// enters or leaves their surroundings, the 3x3 block of regions around
// their own: on every grid move, spawn, teleport, Leave, Rejoin and
// Despawn. Each crossing region is told before the objects in it are
// discovered or forgotten, on the same goroutine and under the same rules
// as Observer's callbacks.
type RegionWatcher interface {
	// RegionCrossed tells the watcher r entered its surroundings, or left
	// them when entered is false.
	RegionCrossed(r *Region, entered bool)
}

// Player is a tracked player character. Only objects of KindPlayer keep a
// Region active: entering or leaving a region's 3x3 neighborhood as a
// player toggles Region.Active for the regions that lose or gain a nearby
// player. CharacterName backs State.PlayerByName; AccountName reports the
// online roster to the login server.
type Player interface {
	Tracked
	CharacterName() string
	AccountName() string
}

func isPlayer(t Tracked) bool { return t.Kind() == actor.KindPlayer }

func isObserver(t Tracked) bool {
	_, ok := t.(Observer)
	return ok
}

// Spawn places t in the world at (x, y, z) facing heading, clamping x and
// y to the world bounds, registers it, and notifies observers around the
// landing region that t entered their sight (and t of everything it now
// sees).
func (s *State) Spawn(t Tracked, x, y, z, heading int) {
	x = min(max(x, MinX), MaxX)
	y = min(max(y, MinY), MaxY)

	p := t.presence()
	s.mu.Lock()
	s.awaitIdleLocked(p)
	p.acquireLatch()
	p.setPosition(x, y, z)
	p.heading.Store(int64(heading))
	p.visible.Store(true)
	next, _ := s.RegionAt(x, y) // clamped coordinates always land on the grid
	s.relocateAndUnlock(t, next, false, func() { s.AddObject(t) })
}

// Move updates t's position and, when the new coordinates land in a
// different region, migrates it there, notifying observers that entered or
// left its surroundings. An object that is not visible only gets its
// position updated. The position is updated even when the move fails
// because a visible object was sent outside the world bounds.
//
// A move that stays in t's region, or of an object off the grid, changes no
// region and delivers nothing, so it only takes t's placement latch — never
// the world lock — unless a placement of t is still delivering callbacks.
func (s *State) Move(t Tracked, x, y, z int) error {
	p := t.presence()
	if p.tryLatch() {
		if !p.busy.Load() {
			region := p.region.Load()
			stays := region == nil || !p.visible.Load()
			if !stays {
				next, ok := s.RegionAt(x, y)
				stays = ok && next == region
			}
			if stays {
				p.setPosition(x, y, z)
				p.releaseLatch()
				return nil
			}
		}
		p.releaseLatch()
	}

	s.mu.Lock()
	s.awaitIdleLocked(p)
	p.acquireLatch()
	p.setPosition(x, y, z)
	prev := p.region.Load()
	if prev == nil || !p.visible.Load() {
		p.releaseLatch()
		s.mu.Unlock()
		return nil
	}
	next, ok := s.RegionAt(x, y)
	if !ok {
		p.releaseLatch()
		s.mu.Unlock()
		return fmt.Errorf("move object %d: (%d, %d) is outside the world bounds", t.ObjectID(), x, y)
	}
	if next == prev {
		p.releaseLatch()
		s.mu.Unlock()
		return nil
	}
	s.relocateAndUnlock(t, next, false, nil)
	return nil
}

// SetPosition changes t's position and nothing else: t stays in the region
// holding it, so what it knows, who sees it and the region scans that find
// it follow that region until a later Move or Teleport puts it in the
// region of its position. It delivers nothing.
func (s *State) SetPosition(t Tracked, x, y, z int) {
	p := t.presence()
	if p.tryLatch() {
		if !p.busy.Load() {
			p.setPosition(x, y, z)
			p.releaseLatch()
			return
		}
		p.releaseLatch()
	}
	s.mu.Lock()
	s.awaitIdleLocked(p)
	p.acquireLatch()
	p.setPosition(x, y, z)
	p.releaseLatch()
	s.mu.Unlock()
}

// Teleport moves t to (x, y, z) as a discontinuous relocation: t leaves the
// grid and re-enters it, so every observer around its old region forgets it
// and every observer around the new one discovers it, including observers in
// regions both neighborhoods share. An object that is not visible only gets
// its position updated.
func (s *State) Teleport(t Tracked, x, y, z int) error {
	p := t.presence()
	s.mu.Lock()
	s.awaitIdleLocked(p)
	p.acquireLatch()
	p.setPosition(x, y, z)
	if p.region.Load() == nil || !p.visible.Load() {
		p.releaseLatch()
		s.mu.Unlock()
		return nil
	}
	next, ok := s.RegionAt(x, y)
	if !ok {
		p.releaseLatch()
		s.mu.Unlock()
		return fmt.Errorf("teleport object %d: (%d, %d) is outside the world bounds", t.ObjectID(), x, y)
	}
	s.relocateAndUnlock(t, next, true, nil)
	return nil
}

// Leave takes t off the grid but keeps it registered: observers around it
// forget it and it forgets them, as with Despawn. While off the grid, Move
// and Teleport only update its position; Rejoin puts it back.
func (s *State) Leave(t Tracked) {
	p := t.presence()
	s.mu.Lock()
	s.awaitIdleLocked(p)
	p.acquireLatch()
	s.relocateAndUnlock(t, nil, false, nil)
}

// Rejoin puts t, taken off the grid by Leave, back on it at its current
// position; observers around it discover it and it discovers them. It does
// nothing when t is already on the grid or was despawned.
func (s *State) Rejoin(t Tracked) {
	p := t.presence()
	s.mu.Lock()
	s.awaitIdleLocked(p)
	p.acquireLatch()
	x, y, _ := p.Position()
	next, ok := s.RegionAt(x, y)
	if p.region.Load() != nil || !p.visible.Load() || !ok {
		p.releaseLatch()
		s.mu.Unlock()
		return
	}
	s.relocateAndUnlock(t, next, false, nil)
}

// Despawn removes t from the world: it leaves its region, observers that
// could see it are told to forget it (and it forgets them), and it is
// dropped from the object registry.
func (s *State) Despawn(t Tracked) {
	p := t.presence()
	s.mu.Lock()
	s.awaitIdleLocked(p)
	p.acquireLatch()
	p.visible.Store(false)
	s.relocateAndUnlock(t, nil, false, func() { s.removeObjectIfSame(t) })
}

// DespawnAll removes every object in ts from the world in one pass. Objects
// that share a departure region trigger a single neighbor scan and a single
// Forget per observer instead of one scan per object, which matters when
// many objects expire in the same tick (e.g. co-located ground-item
// cleanup): scanning each neighbor region's contents once per despawn is
// quadratic in same-region batch size. Like Despawn, it updates the grid
// under the world lock and delivers every callback after releasing it.
//
// An Observer in ts is despawned on its own through Despawn, first: only
// that path also tells it to forget everything it knew.
func (s *State) DespawnAll(ts []Tracked) {
	if slices.ContainsFunc(ts, isObserver) {
		batch := make([]Tracked, 0, len(ts))
		for _, t := range ts {
			if isObserver(t) {
				s.Despawn(t)
			} else {
				batch = append(batch, t)
			}
		}
		ts = batch
	}
	s.mu.Lock()
	for slices.ContainsFunc(ts, func(t Tracked) bool { return t.presence().busy.Load() }) {
		s.idle.Wait()
	}

	// Each object's latch is held only around its own writes, never several
	// at once, so a batch listing an object twice can't wait on itself. A
	// lock-free Move landing between them only updates the position of an
	// object that is already invisible.
	byRegion := make(map[*Region][]Tracked, len(ts))
	for _, t := range ts {
		p := t.presence()
		p.acquireLatch()
		p.visible.Store(false)
		region := p.region.Load()
		p.releaseLatch()
		byRegion[region] = append(byRegion[region], t)
	}

	var areaBuf [9]*Region
	var toggles []regionToggle
	var notifications []visibilityNotification
	for region, group := range byRegion {
		if region == nil {
			continue
		}
		left := group[:0]
		for _, t := range group {
			if region.removeIfSame(t.ObjectID(), t) {
				left = append(left, t)
			}
		}
		if len(left) == 0 {
			continue
		}
		areas := s.AppendNeighbors(areaBuf[:0], region, 1)
		if slices.ContainsFunc(left, isPlayer) {
			for _, r := range areas {
				if s.regionNeighborhoodEmpty(r) && r.setActive(false) {
					toggles = append(toggles, regionToggle{r, false})
				}
			}
		}
		for _, r := range areas {
			for _, o := range r.objects {
				w, ok := o.(Observer)
				if !ok {
					continue
				}
				for _, t := range left {
					if o.ObjectID() != t.ObjectID() {
						notifications = append(notifications, visibilityNotification{observer: w, object: t})
					}
				}
			}
		}
	}
	for _, t := range ts {
		p := t.presence()
		p.acquireLatch()
		p.region.Store(nil)
		p.busy.Store(true)
		p.releaseLatch()
	}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		for _, t := range ts {
			t.presence().busy.Store(false)
		}
		s.idle.Broadcast()
		s.mu.Unlock()
	}()
	for _, notification := range notifications {
		notification.notify()
	}
	for _, tg := range toggles {
		s.notifyActivity(tg.region, tg.active)
	}
	for _, t := range ts {
		s.removeObjectIfSame(t)
	}
}

// awaitIdleLocked waits until no earlier placement of p is still delivering
// its callbacks, so two placements of one object never interleave their
// notifications. The caller holds s.mu for writing; waiting releases it.
func (s *State) awaitIdleLocked(p *Presence) {
	for p.busy.Load() {
		s.idle.Wait()
	}
}

// relocateAndUnlock moves t between grid regions: out of its current one, if
// any, and into next, unless nil. The caller holds s.mu for writing and t's
// latch, and has already updated t's position and visibility under them;
// relocateAndUnlock finishes the grid update, releases both, and only then
// delivers callbacks and runs after (when non-nil), keeping t busy until
// they finish.
//
// Every object in a region that leaves t's surroundings exchanges Forget
// notifications with t, and every object in a region that enters them
// exchanges Discover notifications; regions shared by both neighborhoods
// stay silent unless rejoin is set, in which case t forgets and rediscovers
// them too. For each affected object the other party is notified before
// t itself. A non-player arriving in an already active or inactive region is
// told that region's activity first; a player's region-activity changes are
// delivered before its visibility notifications.
func (s *State) relocateAndUnlock(t Tracked, next *Region, rejoin bool, after func()) {
	p := t.presence()
	tIsPlayer := isPlayer(t)
	prev := p.region.Load()

	var oldAreaBuf, newAreaBuf [9]*Region
	var oldAreas, newAreas []*Region
	if prev != nil && prev.removeIfSame(t.ObjectID(), t) {
		oldAreas = s.AppendNeighbors(oldAreaBuf[:0], prev, 1)
	}
	var arrival regionActivityArrival
	if next != nil {
		arrival = next.add(t)
		newAreas = s.AppendNeighbors(newAreaBuf[:0], next, 1)
	}
	// Regions both neighborhoods share stay silent unless t rejoins.
	oldShared, newShared := newAreas, oldAreas
	if rejoin {
		oldShared, newShared = nil, nil
	}
	// Published before the new region, so a concurrent known-list read
	// never resolves the new area ahead of this move's callbacks.
	p.knownFrom.Store(prev)
	p.region.Store(next)
	// A non-player entering a region that was already active or inactive
	// sees no setActive transition, so it is notified directly. One that
	// takes arrivals on their own is told of joining the grid too.
	_, arrivalActor := t.(regionArrivalActor)
	joined := prev == nil
	notifyArrival := next != nil && !tIsPlayer && (!joined || arrivalActor)

	var notificationBuf [16]visibilityNotification
	var notifications []visibilityNotification
	var scratch *RelocateScratch
	if tIsPlayer {
		if owner, ok := t.(relocateScratchOwner); ok {
			scratch = owner.relocateScratch()
		}
	}
	// Room for what appendCrossing will produce, over the same unshared
	// regions.
	_, tObserves := t.(Observer)
	n := 0
	for _, r := range oldAreas {
		if !containsRegion(oldShared, r) {
			n += crossingCapacity(r, tIsPlayer, tObserves)
		}
	}
	for _, r := range newAreas {
		if !containsRegion(newShared, r) {
			n += crossingCapacity(r, tIsPlayer, tObserves)
		}
	}
	// The scratch and stack-buffer paths keep separate slice variables so
	// the stack buffer never flows into the heap-resident scratch.
	if scratch != nil {
		if cap(scratch.notifications) < n {
			scratch.notifications = make([]visibilityNotification, 0, n)
		}
		scratch.notifications = appendCrossing(scratch.notifications[:0], t, oldAreas, oldShared, newAreas, newShared)
		notifications = scratch.notifications
	} else {
		buf := notificationBuf[:0]
		if cap(buf) < n {
			buf = make([]visibilityNotification, 0, n)
		}
		notifications = appendCrossing(buf, t, oldAreas, oldShared, newAreas, newShared)
	}

	var toggleBuf [18]regionToggle
	toggles := toggleBuf[:0]
	if tIsPlayer {
		for _, r := range oldAreas {
			if !containsRegion(newAreas, r) && s.regionNeighborhoodEmpty(r) && r.setActive(false) {
				toggles = append(toggles, regionToggle{r, false})
			}
		}
		for _, r := range newAreas {
			if !containsRegion(oldAreas, r) && r.setActive(true) {
				toggles = append(toggles, regionToggle{r, true})
			}
		}
	}

	if !notifyArrival && len(toggles) == 0 && len(notifications) == 0 && after == nil {
		p.knownFrom.Store(nil)
		p.releaseLatch()
		s.mu.Unlock()
		return
	}
	p.busy.Store(true)
	p.releaseLatch()
	s.mu.Unlock()

	// Deferred so t leaves busy and scratch is reset to zero-value-clean,
	// empty slices on every return path, including a panic propagating out
	// of a callback below (Observer's doc comment: panics propagate and skip
	// remaining callbacks). clear zeroes the full capacity, not just the
	// length this call used, so a shrinking crossing (widest cap held over
	// from a crowded earlier region) can't keep stale Tracked references
	// reachable from the player's scratch past their despawn. A buffer far
	// wider than this crossing needed is dropped instead, so a player does
	// not hold the storage of the densest crowd it ever crossed.
	defer func() {
		if scratch != nil {
			if c := cap(scratch.notifications); c > relocateScratchKeep && c > relocateScratchSlack*len(scratch.notifications) {
				scratch.notifications = nil
			} else {
				clear(scratch.notifications[:c])
				scratch.notifications = scratch.notifications[:0]
			}
		}
		s.mu.Lock()
		p.knownFrom.Store(nil)
		p.busy.Store(false)
		s.idle.Broadcast()
		s.mu.Unlock()
	}()
	if notifyArrival {
		s.notifyArrivalActivity(next, t, arrival, joined)
	}
	for _, tg := range toggles {
		s.notifyActivity(tg.region, tg.active)
	}
	for _, notification := range notifications {
		notification.notify()
	}
	if after != nil {
		after()
	}
}

// crossingCapacity is how many notifications to make room for when r leaves
// or enters the surroundings of a moving object; observes tells whether that
// object is an Observer. A player takes the worst case, two per object and
// r's own crossing, which its scratch keeps as headroom for the next one.
// Anything else counts the players, the observers of a live world, so a pile
// of ground items adds nothing; any other Observer only makes the buffer
// grow. The caller holds State.mu.
func crossingCapacity(r *Region, player, observes bool) int {
	if player {
		return 2*len(r.objects) + 1
	}
	n := len(r.players)
	if observes {
		n += len(r.objects)
	}
	return n
}

// appendCrossing appends the notifications t's move produces: Forget for
// regions of oldAreas outside oldShared, then Discover for regions of
// newAreas outside newShared. The caller holds s.mu.
func appendCrossing(notes []visibilityNotification, t Tracked, oldAreas, oldShared, newAreas, newShared []*Region) []visibilityNotification {
	notes = appendRegionChange(notes, t, oldAreas, oldShared, false)
	return appendRegionChange(notes, t, newAreas, newShared, true)
}

// appendRegionChange appends, for every region of areas outside shared,
// the crossing of that region told to t when t is a RegionWatcher player,
// then for every object in it the notification to that object about t and
// then t's own about that object.
func appendRegionChange(notes []visibilityNotification, t Tracked, areas, shared []*Region, discover bool) []visibilityNotification {
	tObs, tObserves := t.(Observer)
	watcher, watches := t.(RegionWatcher)
	watches = watches && isPlayer(t)
	for _, r := range areas {
		if containsRegion(shared, r) {
			continue
		}
		if watches {
			notes = append(notes, visibilityNotification{watcher: watcher, region: r, discover: discover})
		}
		for _, o := range r.objects {
			if o.ObjectID() == t.ObjectID() {
				continue
			}
			if w, ok := o.(Observer); ok {
				notes = append(notes, visibilityNotification{observer: w, object: t, discover: discover})
			}
			if tObserves {
				notes = append(notes, visibilityNotification{observer: tObs, object: o, discover: discover})
			}
		}
	}
	return notes
}

// visibilityNotification is one callback a placement delivers: observer
// told about object, or, when watcher is set, watcher told about region
// crossing its surroundings.
type visibilityNotification struct {
	observer Observer
	object   Tracked
	watcher  RegionWatcher
	region   *Region
	discover bool
}

func (n visibilityNotification) notify() {
	if n.watcher != nil {
		n.watcher.RegionCrossed(n.region, n.discover)
		return
	}
	if n.discover {
		n.observer.Discover(n.object)
		return
	}
	n.observer.Forget(n.object)
}

// regionToggle is a region whose activity flag setActive just flipped,
// queued so its notifyActivity runs after the world lock is released.
type regionToggle struct {
	region *Region
	active bool
}

// notifyActivity tells every object in r that r's activity changed. It
// snapshots r under s.mu and runs the callbacks after releasing it.
func (s *State) notifyActivity(r *Region, active bool) {
	s.mu.Lock()
	objects := r.appendObjects(nil)
	r.activityPending--
	s.mu.Unlock()
	for _, obj := range objects {
		notifyObjectActivity(obj, active)
	}
}

// notifyArrivalActivity tells obj, which arrival placed in r, the activity r
// had then — unless a toggle landed or is still pending since, in which case
// that toggle's notifyActivity reaches obj instead. joined reports that the
// arrival brought obj onto the grid.
func (s *State) notifyArrivalActivity(r *Region, obj Tracked, arrival regionActivityArrival, joined bool) {
	s.mu.RLock()
	changed := r.activityVersion != arrival.version
	pending := r.activityPending != 0
	active := r.Active()
	s.mu.RUnlock()
	if arrival.pending || changed || pending {
		return
	}
	if actor, ok := obj.(regionArrivalActor); ok {
		actor.OnRegionArrival(active, joined)
		return
	}
	notifyObjectActivity(obj, active)
}

// regionNeighborhoodEmpty reports whether r and its 3x3 neighborhood
// currently hold no players. The caller holds s.mu.
func (s *State) regionNeighborhoodEmpty(r *Region) bool {
	var buf [9]*Region
	for _, n := range s.AppendNeighbors(buf[:0], r, 1) {
		if len(n.players) != 0 {
			return false
		}
	}
	return true
}

// RegionActivity reports whether t is currently placed on the world grid,
// and whether that Region is active — one with a player somewhere in its
// 3x3 neighborhood. Scheduled per-object work (AI, follow, route walking)
// calls this to skip objects in regions with no nearby player. An object
// off the grid is not placed and is never active.
func (s *State) RegionActivity(t Tracked) (placed, active bool) {
	r := t.presence().currentRegion()
	if r == nil {
		return false, false
	}
	return true, r.Active()
}

// RegionActive reports whether t currently sits in an active Region.
func (s *State) RegionActive(t Tracked) bool {
	_, active := s.RegionActivity(t)
	return active
}

func containsRegion(regions []*Region, r *Region) bool {
	for _, candidate := range regions {
		if candidate == r {
			return true
		}
	}
	return false
}

// Knows reports whether target currently occupies one of the regions
// surrounding t's own (the 3x3 block) — the range within which the two
// objects see each other. Objects off the grid know nothing and are not
// known. A target marked as departing (State.Depart), before t was if t is
// too, counts as being where its move puts it.
func Knows(t, target Tracked) bool {
	a := t.presence().currentRegion()
	if a == nil {
		return false
	}
	b := target.presence().currentRegion()
	if b == nil {
		return false
	}
	if to, departing := target.presence().departingTo(t.presence().departingSince()); departing {
		b = to
	}
	return b != nil && within(a, b, 1)
}

// ForEachKnown calls fn for every object in t's surrounding regions,
// excluding t itself and those gone from there (State.Depart). It does
// nothing when t is off the grid. The objects are collected into pooled
// scratch first, so no region lock is held while fn runs. A caller that wants
// only players uses KnownPlayers.
func (s *State) ForEachKnown(t Tracked, fn func(Tracked)) {
	scratch := knownScratch.Get().(*[]Tracked)
	known := s.AppendKnown((*scratch)[:0], t)
	defer func() {
		clear(known)
		*scratch = known[:0]
		knownScratch.Put(scratch)
	}()
	for _, o := range known {
		fn(o)
	}
}

// AppendKnown appends every object in t's surrounding regions to out,
// excluding t itself and those gone from there (State.Depart). It does
// nothing when t is off the grid. While t's own region change is still
// delivering callbacks, the surroundings are those of the region t left.
// Reusing out lets hot broadcast paths keep one grown snapshot buffer instead
// of allocating a fresh known-list slice per event.
func (s *State) AppendKnown(out []Tracked, t Tracked) []Tracked {
	r := t.presence().knownRegion()
	if r == nil {
		return out
	}
	from := len(out)
	var regionBuf [9]*Region
	for _, region := range s.AppendNeighbors(regionBuf[:0], r, 1) {
		out = region.appendObjectsExcept(out, t.ObjectID())
	}
	return dropGone(out, from, r, t.presence().departingSince())
}

// AppendKnownMatching is AppendKnown keeping only the objects for which
// keep reports true. keep runs under a region's read lock, so it must be
// cheap and must not call back into the world. A scan that expects few
// matches among many objects can collect them into a small stack array
// without allocating.
func (s *State) AppendKnownMatching(out []Tracked, t Tracked, keep func(Tracked) bool) []Tracked {
	r := t.presence().knownRegion()
	if r == nil {
		return out
	}
	from := len(out)
	var regionBuf [9]*Region
	for _, region := range s.AppendNeighbors(regionBuf[:0], r, 1) {
		out = region.appendMatchingExcept(out, t.ObjectID(), keep)
	}
	return dropGone(out, from, r, t.presence().departingSince())
}

// KnownPlayers yields every player in t's surrounding regions, excluding t
// itself and those gone from there (State.Depart): the recipients of a
// broadcast about t. It yields nothing when t is off the grid, and follows
// the same surroundings as AppendKnown. The players are collected into pooled
// scratch first, so no region lock is held while the loop body runs, and a
// broadcast keeps no known-list storage of its own.
func (s *State) KnownPlayers(t Tracked) iter.Seq[Tracked] {
	return func(yield func(Tracked) bool) {
		r := t.presence().knownRegion()
		if r == nil {
			return
		}
		scratch := knownScratch.Get().(*[]Tracked)
		players := (*scratch)[:0]
		var regionBuf [9]*Region
		for _, region := range s.AppendNeighbors(regionBuf[:0], r, 1) {
			players = region.appendPlayersExcept(players, t.ObjectID())
		}
		players = dropGone(players, 0, r, t.presence().departingSince())
		defer func() {
			clear(players)
			*scratch = players[:0]
			knownScratch.Put(scratch)
		}()
		for _, p := range players {
			if !yield(p) {
				return
			}
		}
	}
}

// knownScratch holds the reusable collection slices of ForEachKnown and
// KnownPlayers; each one serves a single iteration at a time.
var knownScratch = sync.Pool{New: func() any { return new([]Tracked) }}

// AppendAround appends every object in the regions surrounding the one
// holding (x, y) to out, excluding the object except: what an object in
// that region knows. It does nothing for a point off the grid.
func (s *State) AppendAround(out []Tracked, x, y int, except int32) []Tracked {
	r, ok := s.RegionAt(x, y)
	if !ok {
		return out
	}
	from := len(out)
	var regionBuf [9]*Region
	for _, region := range s.AppendNeighbors(regionBuf[:0], r, 1) {
		out = region.appendObjectsExcept(out, except)
	}
	return dropGone(out, from, r, unmarked)
}

// ForEachKnownInRadius calls fn for every object within radius units of t
// in 3D, excluding t itself and those gone from the searched regions
// (State.Depart), widened by each bodied side's collision radius. The search
// widens to as many region rings as the radius spans, and a radius of -1
// matches every object in the searched regions. It does nothing when t is off
// the grid.
func (s *State) ForEachKnownInRadius(t Tracked, radius int, fn func(Tracked)) {
	s.forEachKnownInRadius(t, radius, rangeBody3D, fn)
}

// ForEachKnownIn2DRadius calls fn for every object whose point position lies
// within radius units of t's on the horizontal plane, excluding t itself.
// Height differences are ignored and collision radii never widen the check.
// Region search, the -1 radius and the objects gone behave as in
// ForEachKnownInRadius.
func (s *State) ForEachKnownIn2DRadius(t Tracked, radius int, fn func(Tracked)) {
	s.forEachKnownInRadius(t, radius, rangePoint2D, fn)
}

// rangeMetric selects how inRange measures the distance between two objects.
type rangeMetric uint8

const (
	// rangeBody3D is the 3D distance, widened by each bodied side's
	// collision radius.
	rangeBody3D rangeMetric = iota
	// rangePoint2D is the plain horizontal distance between positions.
	rangePoint2D
)

// knownInRadiusObjectCap is the stack buffer for one region's objects during
// a radius scan. 256 covers a crowded single region without spilling; a
// region holding more than 256 objects falls back to a heap slice, reused
// across the remaining regions of the same scan. The array is zeroed per
// call (4 KiB), which costs a sparse scan ~70 ns against a 32-entry buffer
// — paid back from roughly 300 objects up, where the heap spill it
// replaces costs more.
const knownInRadiusObjectCap = 256

func (s *State) forEachKnownInRadius(t Tracked, radius int, metric rangeMetric, fn func(Tracked)) {
	r := t.presence().currentRegion()
	if r == nil {
		return
	}

	// regionBuf covers searchDepth up to 3 ((2*3+1)^2 = 49 regions), the
	// deepest live radius today (aggroRange 4096 in the NPC data). A radius
	// beyond that still works via append's normal heap growth.
	var regionBuf [49]*Region
	var objectBuf [knownInRadiusObjectCap]Tracked
	objects := objectBuf[:0]
	depth := searchDepth(radius)
	since := t.presence().departingSince()
	for _, region := range s.AppendNeighbors(regionBuf[:0], r, depth) {
		objects = region.appendObjects(objects[:0])
		for _, o := range objects {
			if o.ObjectID() == t.ObjectID() || !inRange(radius, t, o, metric) || o.presence().goneFrom(r, depth, since) {
				continue
			}
			fn(o)
		}
	}
}

// searchDepth returns how many region rings a radius search must cover so
// that no object within radius units can sit outside the searched block.
func searchDepth(radius int) int {
	if radius <= regionSize {
		return 1
	}
	return radius/regionSize + 1
}

// bodied is implemented by Tracked objects that occupy physical space.
// Objects without it (ground items, static objects) count as points.
type bodied interface {
	CollisionRadius() float64
}

// inRange reports whether a and b are within rng units of each other under
// metric. rangeBody3D widens by each side's collision radius when it has
// one; rangePoint2D drops the Z axis and never widens. A rng of -1 means
// unlimited; any other negative value behaves like its absolute value. The comparison stays in float64 space end to end,
// with the collision radii summed as float64: summing them as an int before
// comparing, as an
// earlier version of this function did, silently truncates fractional
// radii (e.g. 7.5 on female player templates, or Grow-scaled NPC bodies).
func inRange(rng int, a, b Tracked, metric rangeMetric) bool {
	if rng == -1 {
		return true
	}
	if rng < 0 {
		rng = -rng
	}
	total := float64(rng)
	if metric == rangeBody3D {
		if ab, ok := a.(bodied); ok {
			total += ab.CollisionRadius()
		}
		if bb, ok := b.(bodied); ok {
			total += bb.CollisionRadius()
		}
	}

	ax, ay, az := a.presence().Position()
	bx, by, bz := b.presence().Position()
	dx := float64(ax - bx)
	dy := float64(ay - by)
	if metric == rangePoint2D {
		return float64(dx*dx)+float64(dy*dy) <= total*total
	}
	dz := float64(az - bz)
	return float64(dx*dx)+float64(dy*dy)+float64(dz*dz) <= total*total
}
