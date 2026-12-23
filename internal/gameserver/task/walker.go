package task

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/scheduler"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

const (
	// WalkerTick is the fixed route-walker delay check interval.
	WalkerTick = time.Second

	walkerGeoFailLimit = 10
)

// WalkerActor is the narrow NPC surface route walking needs.
type WalkerActor interface {
	world.Tracked
	Queued
	Position() location.Location
	Moving() bool
	MoveToLocation(location.Location) (event.Move, error)
	TeleportTo(location.Location)
	GeoPathFailCount() int
	ResetGeoPathFailCount()
	AddGeoPathFailCount()
	SayNPCString(id int)
	SocialAction(id int)
}

// WalkerPath answers route reachability before a walking NPC requests movement.
type WalkerPath interface {
	CanMove(origin, target location.Location) bool
	HasPath(origin, target location.Location) bool
}

// PathFinder is the geodata path search method WalkerPath can wrap.
type PathFinder interface {
	Find(origin, target location.Location) ([]location.Location, int, bool)
}

type pathChecker interface {
	HasPath(origin, target location.Location) bool
}

// MoveGeo is the straight-line movement query WalkerPath can wrap.
type MoveGeo interface {
	CanMove(ox, oy, oz, tx, ty, tz int) bool
}

// GeoPath adapts the geodata engine and pathfinder to WalkerPath.
type GeoPath struct {
	Geo    MoveGeo
	Finder PathFinder
}

// CanMove reports whether origin can directly reach target.
func (p GeoPath) CanMove(origin, target location.Location) bool {
	return p.Geo != nil && p.Geo.CanMove(origin.X, origin.Y, origin.Z, target.X, target.Y, target.Z)
}

// HasPath reports whether pathfinding found a non-empty route to target.
func (p GeoPath) HasPath(origin, target location.Location) bool {
	if p.Finder == nil {
		return false
	}
	if checker, ok := p.Finder.(pathChecker); ok {
		return checker.HasPath(origin, target)
	}
	path, _, ok := p.Finder.Find(origin, target)
	return ok && len(path) > 0
}

// Walker advances registered NPC route walkers and releases delayed walkers
// on the one-second task tick. All methods are safe for concurrent use; mu
// guards entries, their per-actor route state, and carried.
type Walker struct {
	// routes are the loaded walker routes and their listing; //reload
	// npcwalker swaps them.
	routes atomic.Pointer[walkerRoutes]
	path   WalkerPath
	now    func() time.Time
	state  *world.State
	log    zerolog.Logger // set by Start, before the first tick

	mu      sync.Mutex
	entries map[int32]*walkerEntry
	// carried holds, by object id, the route node and direction an actor
	// comes back with from an earlier life, until it takes up a route.
	carried map[int32]carriedWalk
}

// walkerRoutes is one load of the walker routes with their listing.
type walkerRoutes struct {
	byName  route.WalkerRoutes
	listing []route.WalkerRow
}

// carriedWalk is the route node an actor headed for and its direction.
type carriedWalk struct {
	index   int
	reverse bool
}

type walkerEntry struct {
	actor    WalkerActor
	route    string
	npc      string
	index    int
	onRoute  bool
	reverse  bool
	wakeTime time.Time
	// left marks an actor taken off its route by LeaveRoute: neither an
	// arrival nor the end of a node delay moves it until Walk.
	left bool
}

// NewWalker returns a route walker over loaded walkerRoutes.xml data,
// listing names that share a bucket by name (see SetRoutes). A nil
// state treats every walker as active. When state is non-nil, registered
// actors must already be spawned into it; off-grid actors are not ticked.
func NewWalker(routes route.WalkerRoutes, path WalkerPath, now func() time.Time, state *world.State) (*Walker, error) {
	if path == nil {
		return nil, errors.New("task: walker path is nil")
	}
	if now == nil {
		now = time.Now
	}
	w := &Walker{
		path:    path,
		now:     now,
		state:   state,
		entries: make(map[int32]*walkerEntry),
		carried: make(map[int32]carriedWalk),
	}
	w.SetRoutes(routes, nil)
	return w, nil
}

// SetRoutes replaces the walker routes with routes, put in in the order
// loaded gives (see route.WalkerRoutes.Listing). A walker looks its route
// up at every node, so one already on a route takes its next node from the
// new routes.
func (w *Walker) SetRoutes(routes route.WalkerRoutes, loaded []route.WalkerKey) {
	w.routes.Store(&walkerRoutes{byName: routes, listing: routes.Listing(loaded)})
}

// Routes returns the loaded walker routes. The caller must not modify them.
func (w *Walker) Routes() route.WalkerRoutes { return w.routes.Load().byName }

// Listing returns every NPC route of the loaded walker routes in listing
// order. The caller must not modify it.
func (w *Walker) Listing() []route.WalkerRow { return w.routes.Load().listing }

// Walking reports, for the actor of object id id, the index of the route
// node it heads for and whether it walks its route backwards, or those it
// carries into a route it has yet to take up. ok is false when the actor
// has neither.
func (w *Walker) Walking(id int32) (index int, reverse, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if e, ok := w.entries[id]; ok {
		return e.index, e.reverse, true
	}
	c, ok := w.carried[id]
	return c.index, c.reverse, ok
}

// Carry gives the actor of object id id, before it takes up a route, the
// route node index and direction reverse it comes back with from an
// earlier life: it reports them until then, and the route it takes up
// keeps its direction from the node nearest to it on.
func (w *Walker) Carry(id int32, index int, reverse bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.carried[id] = carriedWalk{index: index, reverse: reverse}
}

// Start launches the fixed one-second walker task.
func (w *Walker) Start(log zerolog.Logger) *scheduler.Ticker {
	w.log = log
	return scheduler.Start(WalkerTick, w.Tick, log)
}

// StartRoute registers actor on routeName/npcName and immediately requests
// movement toward the nearest route node.
func (w *Walker) StartRoute(actor WalkerActor, routeName, npcName string) error {
	if actor == nil {
		return errors.New("task: nil walker actor")
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if _, err := w.nodes(routeName, npcName); err != nil {
		return err
	}
	return w.moveToNextPoint(w.registerLocked(actor, routeName, npcName))
}

// HasRoute reports whether routeName holds nodes for npcName, the route
// StartRoute would walk.
func (w *Walker) HasRoute(routeName, npcName string) bool {
	_, err := w.nodes(routeName, npcName)
	return err == nil
}

// StopRoute removes actor from route walking.
func (w *Walker) StopRoute(actor WalkerActor) {
	if actor == nil {
		return
	}
	w.StopRouteByID(actor.ObjectID())
}

// StopRouteByID removes an actor from route walking by object id, for a
// caller (like despawn) that no longer holds a live WalkerActor reference,
// with what it carries.
func (w *Walker) StopRouteByID(id int32) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.entries, id)
	delete(w.carried, id)
}

// Arrived handles actor reaching its current route node.
func (w *Walker) Arrived(actor WalkerActor) error {
	if actor == nil {
		return errors.New("task: nil walker actor")
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	entry, ok := w.entries[actor.ObjectID()]
	if !ok {
		return nil
	}
	nodes, err := w.nodes(entry.route, entry.npc)
	if err != nil {
		entry.onRoute = false
		return err
	}
	if !entry.onRoute {
		return nil
	}
	if entry.index < 0 || entry.index >= len(nodes) {
		entry.onRoute = false
		return fmt.Errorf("task: walker %d route %q index %d out of range", actor.ObjectID(), entry.route, entry.index)
	}

	node := nodes[entry.index]
	if node.NPCStringID != 0 {
		actor.SayNPCString(node.NPCStringID)
	}
	if node.DelayMillis > 0 {
		if node.SocialID > 0 {
			actor.SocialAction(node.SocialID)
		}
		entry.wakeTime = w.now().Add(time.Duration(node.DelayMillis) * time.Millisecond)
		return nil
	}
	return w.moveToNextPoint(entry)
}

// LeaveRoute takes actor off its route while its AI acts on another
// desire: an arrival no longer advances the route, and a node delay that
// runs out is dropped instead of walking on. Walk puts it back.
func (w *Walker) LeaveRoute(actor WalkerActor) {
	if actor == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if entry, ok := w.entries[actor.ObjectID()]; ok {
		entry.onRoute, entry.left = false, true
	}
}

// Walk puts actor on routeName/npcName as its AI's route desire asks. An
// actor not registered on that route is registered and heads for the node
// nearest to it; one taken off it by LeaveRoute goes back on, from the node
// nearest to where it stands; one already on it walks on undisturbed.
func (w *Walker) Walk(actor WalkerActor, routeName, npcName string) error {
	if actor == nil {
		return errors.New("task: nil walker actor")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	entry, ok := w.entries[actor.ObjectID()]
	if ok && entry.actor == actor && entry.route == routeName && entry.npc == npcName {
		if !entry.left {
			return nil
		}
		entry.left = false
		return w.moveToNextPoint(entry)
	}
	if _, err := w.nodes(routeName, npcName); err != nil {
		return err
	}
	return w.moveToNextPoint(w.registerLocked(actor, routeName, npcName))
}

// registerLocked registers actor on routeName/npcName, off it until it
// heads for the node nearest to it, with the node and direction it
// carries. The caller holds w.mu.
func (w *Walker) registerLocked(actor WalkerActor, routeName, npcName string) *walkerEntry {
	id := actor.ObjectID()
	c := w.carried[id]
	delete(w.carried, id)
	entry := &walkerEntry{actor: actor, route: routeName, npc: npcName, index: c.index, reverse: c.reverse}
	w.entries[id] = entry
	return entry
}

// MoveToNextPoint immediately requests actor's next route node.
func (w *Walker) MoveToNextPoint(actor WalkerActor) error {
	if actor == nil {
		return errors.New("task: nil walker actor")
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	entry, ok := w.entries[actor.ObjectID()]
	if !ok {
		return fmt.Errorf("task: walker %d is not registered", actor.ObjectID())
	}
	entry.wakeTime = time.Time{}
	return w.moveToNextPoint(entry)
}

// Tick releases delayed route walkers whose wait has elapsed and that are no
// longer moving, each on its own queue, where a route error is logged
// without stopping the recurring task.
func (w *Walker) Tick() {
	now := w.now()
	w.mu.Lock()
	var due []WalkerActor
	for _, entry := range w.entries {
		if !entry.wakeTime.IsZero() && !now.Before(entry.wakeTime) {
			due = append(due, entry.actor)
		}
	}
	w.mu.Unlock()

	for _, actor := range due {
		actor.Queue().Post(func() {
			if err := w.release(actor, now); err != nil && !TraceRefusedWalk(&w.log, actor.ObjectID(), "route tick", err) {
				w.log.Error().Err(err).Msg("walker route tick")
			}
		})
	}
}

// release requests actor's next route node if its wait, as of now, has
// elapsed and it is no longer moving; the wait of an actor off its route is
// dropped instead.
func (w *Walker) release(actor WalkerActor, now time.Time) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	entry, ok := w.entries[actor.ObjectID()]
	if !ok || entry.actor != actor || entry.wakeTime.IsZero() || now.Before(entry.wakeTime) || actor.Moving() {
		return nil
	}
	entry.wakeTime = time.Time{}
	if entry.left {
		return nil
	}
	if err := w.moveToNextPoint(entry); err != nil {
		return fmt.Errorf("task: walker %d: %w", actor.ObjectID(), err)
	}
	return nil
}

func (w *Walker) moveToNextPoint(entry *walkerEntry) error {
	// A walker out of the world waits; one in the world walks whatever
	// its region's activity (#4797).
	if placed, _ := regionActivity(w.state, entry.actor); !placed {
		entry.wakeTime = w.now().Add(WalkerTick)
		return nil
	}

	nodes, err := w.nodes(entry.route, entry.npc)
	if err != nil {
		entry.onRoute = false
		return err
	}

	previousIndex, previousOnRoute, previousReverse := entry.index, entry.onRoute, entry.reverse
	if !entry.onRoute {
		entry.index = nearestNode(entry.actor.Position(), nodes)
	} else {
		if entry.actor.GeoPathFailCount() >= walkerGeoFailLimit {
			entry.index = 0
			entry.actor.TeleportTo(nodes[0].Location)
			entry.reverse = false
			entry.actor.ResetGeoPathFailCount()
		}

		switch {
		case entry.reverse && entry.index > 0:
			entry.index--
			if entry.index == 0 {
				entry.reverse = false
			}
		case entry.index < len(nodes)-1:
			entry.index++
		default:
			entry.index = 0
		}
	}

	node := nodes[entry.index]
	if !w.path.CanMove(entry.actor.Position(), node.Location) && !w.path.HasPath(entry.actor.Position(), node.Location) {
		entry.actor.AddGeoPathFailCount()
		switch {
		case entry.index == 0 && len(nodes) > 1:
			entry.index = len(nodes) - 2
			entry.reverse = true
		case entry.index > 0:
			entry.index--
		}
		node = nodes[entry.index]
	}

	if _, err := entry.actor.MoveToLocation(node.Location); err != nil {
		entry.index = previousIndex
		entry.onRoute = previousOnRoute
		entry.reverse = previousReverse
		entry.wakeTime = w.now().Add(WalkerTick)
		return &refusedWalk{err}
	}
	entry.onRoute = true
	return nil
}

// refusedWalk is a walk the walker asked of an actor that did not take it: a
// movement error, as against a fault in the route data.
type refusedWalk struct{ err error }

func (e *refusedWalk) Error() string { return e.err.Error() }
func (e *refusedWalk) Unwrap() error { return e.err }

// TraceRefusedWalk records err at debug level under step when it is a walk an
// actor refused, and reports whether it was one; any other route error is the
// caller's to log. A refused walk is asked for again every WalkerTick, so it
// is never more than a trace.
func TraceRefusedWalk(log *zerolog.Logger, actorID int32, step string, err error) bool {
	var refused *refusedWalk
	if !errors.As(err, &refused) {
		return false
	}
	move.TraceError(log, actorID, step, err)
	return true
}

func (w *Walker) nodes(routeName, npcName string) ([]route.WalkerLocation, error) {
	byNPC, ok := w.routes.Load().byName[routeName]
	if !ok {
		return nil, fmt.Errorf("task: walker route %q not found", routeName)
	}
	nodes, ok := byNPC[npcName]
	if !ok {
		return nil, fmt.Errorf("task: walker route %q npc %q not found", routeName, npcName)
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("task: walker route %q npc %q has no nodes", routeName, npcName)
	}
	return nodes, nil
}

func nearestNode(origin location.Location, nodes []route.WalkerLocation) int {
	bestIndex := 0
	bestDistance := math.Inf(1)
	for i, node := range nodes {
		d := origin.Distance3D(node.Location)
		if d < bestDistance {
			bestDistance = d
			bestIndex = i
		}
	}
	return bestIndex
}
