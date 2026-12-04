// Package move models a creature's requested movement state.
package move

import (
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/geo/block"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/engine"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// FollowMode identifies the active follow task flavor.
type FollowMode uint8

const (
	// FollowNone means no follow task is active.
	FollowNone FollowMode = iota
	// FollowFriendly reevaluates a non-combat follow target every second.
	FollowFriendly
	// FollowOffensive reevaluates a combat follow target twice per second.
	FollowOffensive
)

// PositionUpdateInterval is the movement correction cadence.
const PositionUpdateInterval = 100 * time.Millisecond

// walkStartUpdates is how many position updates at the start of a move use
// the start speed SetSpeeds records (a player's walk speed).
const walkStartUpdates = 5

// maxTravelTicks is the largest position-update count a duration can hold.
const maxTravelTicks = float64(time.Duration(1<<63-1) / PositionUpdateInterval)

// Pawn is the target of a pawn walk: the walk toward a creature pawn ends
// once its last leg brings the walker within the walk's offset of the pawn's
// current position, and the walk toward any other pawn (a static object)
// runs onto the pawn's point. A tracking pawn walk
// (MoveToPawnWithPathOutcome) also re-aims at that position on every
// position update of its last leg.
type Pawn interface {
	ObjectID() int32
	Kind() actor.Kind
	Position() (x, y, z int)
}

// MoveType is how a mover travels: on the ground, swimming or flying.
type MoveType uint8

const (
	// MoveGround walks on the geodata floor and measures distances on the
	// ground plane.
	MoveGround MoveType = iota
	// MoveSwim moves through a water zone.
	MoveSwim
	// MoveFly moves through the air.
	MoveFly
)

// waterDepthMin is how far below a water zone's surface the floor must lie
// for the surface to cap a mover's height.
const waterDepthMin = 20

const worldZMax = 16410

// flyCorridorHeight is the corridor height a swimming or flying player's
// straight-line and partial-progress fly queries test.
const flyCorridorHeight = 32

// TargetSnapshot is the target state a follow tick needs. Build Known from
// the current known-list relationship before calling FollowTick.
type TargetSnapshot struct {
	ObjectID        int32
	Position        location.Location
	CollisionRadius float64
	Known, InBoat   bool
}

// CreatureMove holds movement state owned and updated by one caller.
//
// origin is the actor's current server-authoritative position. mu guards
// every mutable field below. The arrival timer runs on the owner's queue,
// but another actor's effect stops the move synchronously from its own
// queue (AbortAll or StopMove).
//
// A single request may resolve into multiple segments: when the straight
// line is blocked, route resolution produces a sequence of waypoints
// (segments) the actor walks in order. The current segment's destination
// lives in destination; the remaining ones queue in waypoints. The arrived
// hook fires only when the final segment completes, not once per segment.
//
// A tracking pawn walk (a player's) never path-finds: it heads straight for
// its pawn, and a line that closes ends it blocked on the position update
// that meets it. A chase pawn walk (an NPC's or a summon's) resolves its route
// like a walk to a fixed point and never re-aims; only its stop follows the
// pawn.
// A straight walk (an NPC walking to a ground item) heads for its fixed
// point with path-finding off, and a closed line ends it blocked the same
// way.
//
// A mover standing in a water zone swims, and one SetFlying marks flies (a
// swimmer counts as swimming even while flying). A mover WithZoneSwim opts in
// (a player) swims instead only while SetSwimming says its zones hold it in
// water, which may lag behind where it stands. A swimming or flying mover
// measures its legs, steps and pawn stops in 3D, moves its height straight
// toward the destination's instead of along the geodata floor, and is never
// stopped by a closed geodata line under way.
//
// A mover given SetSpeeds (a player) steps by the player rules: each update
// measures its delta from the current cell and rounds the next one, advances
// by the queue-clock time passed since the move started or the last update
// (a retarget catch-up included), and retargeting a walk in flight first
// advances it by the time passed since the last update. Every update
// measures from the one before it, never from the shared ticker's schedule,
// so a late update walks the extra time once and the next one only what is
// left: the walk always covers the time that passed.
//
// The arrival timer preserves progress when no position-update task is
// wired. When it is wired, the position updates advance origin on the
// movement correction ticks and may complete the move first. A timer that
// elapses on the last leg of a pawn walk runs the position updates it stands
// for, so it ends the walk where they would, whichever of the two runs
// first. A blocked interpolation tick that still has queued waypoints
// reseeds the next remaining leg instead of stopping; the blocked hook fires
// only once the route is exhausted, including when an earlier tick on that
// same request was blocked.
type CreatureMove struct {
	geo   Geo
	water func(location.Location) (int, bool)

	mu                              sync.Mutex
	origin, destination             location.Location
	accurateX, accurateY, accurateZ float64
	flying                          bool
	// inBoat marks a player riding a boat: like a flyer, it is held at the
	// water surface.
	inBoat bool
	// zoneSwim marks a mover whose swimming follows swimming, set from its
	// zone membership, instead of the water query. capSwimmer marks one of
	// them that is not a player: it is held at the water surface while it
	// swims rather than while it flies.
	zoneSwim, swimming, capSwimmer bool
	// timedType is the move type the active leg's arrival was timed with;
	// a position update that changes the type re-times the leg.
	timedType    MoveType
	moving       bool
	routeBlocked bool
	speed        float64
	followTarget int32
	followMode   FollowMode
	// startSpeed, when hasStartSpeed, is the speed the first
	// walkStartUpdates position updates of a move use (see
	// routeState.updates).
	hasStartSpeed bool
	followOffset  int
	startSpeed    float64
	owner         moveOwner
	timer         *sim.Timer
	// timedSteps is how many position updates the pending arrival timer
	// stands for.
	timedSteps int
	moveSeq    uint64
	// queue names the queue arrival callbacks run on; set at construction.
	queue QueueSource
	// debug holds the debugMove and debugPath bits a game master toggles.
	debug atomic.Uint32
	// rs is the state only a move request uses, nil until the first one
	// (see routeLocked) and kept from then on, so a creature that never
	// moves does not carry it. It is guarded by mu like the rest, and is
	// never nil while moving.
	rs *routeState
}

// routeState is the part of a CreatureMove that only a move request and
// the walk it starts use. Every field is guarded by the mover's mu.
type routeState struct {
	waypoints []location.Location
	// routeBufs back routed waypoints so a repeated geopath search reuses
	// their storage. waypoints may alias routeBufs[routeBuf] while a new
	// request searches into the other one, which becomes current only when
	// that request commits its route, so a search never overwrites a route
	// still being walked.
	routeBufs [2][]location.Location
	routeBuf  int
	// pawn is the target a pawn walk stops at, nil for a walk to a fixed
	// point; pawnStop is how far short of it the walk stops, its offset for
	// a creature pawn and 0 for any other; pawnTracks marks a tracking pawn
	// walk; pawnGen tells one pawn walk from the next.
	pawn       Pawn
	pawnStop   int
	pawnTracks bool
	// straight marks a walk to a fixed point with path-finding off: it
	// heads straight for its point, and a line that closes ends it blocked.
	straight bool
	pawnGen  uint64
	// updates counts the position updates since the move started and
	// restarts only once the move stops, not when it is retargeted.
	updates int
	// lastUpdate is when the last position update, retarget catch-up or
	// the move start ran on the queue clock. Player movers only.
	lastUpdate time.Time
	// catchUps counts the retarget catch-ups that stepped the mover (see
	// catchUpLocked).
	catchUps uint64
	// debugOut queues the debug events a request produced for the owner,
	// reported once mu is released.
	debugOut []event.Event
	// debugFollowed is, during a follow request, the creature whose
	// position the request heads for.
	debugFollowed headed
}

// routeLocked returns the route state, creating it on the first move
// request. Callers hold mu.
func (m *CreatureMove) routeLocked() *routeState {
	if m.rs == nil {
		m.rs = &routeState{}
	}
	return m.rs
}

// haltLocked marks the mover stopped and drops what is left of its route
// and pawn. Callers hold mu.
func (m *CreatureMove) haltLocked() {
	m.moving = false
	if rs := m.rs; rs != nil {
		rs.waypoints = nil
		rs.pawn = nil
	}
}

const (
	debugMove uint32 = 1 << iota
	debugPath
)

// moveOwner is the controller a CreatureMove reports its movement milestones
// to, each after the move's lock is released.
type moveOwner interface {
	// arrived runs once an accepted move reaches its destination.
	arrived()
	// blocked runs when an in-flight move stops because a geodata path
	// closed and no remaining geopath waypoint can continue the route.
	blocked()
	// segmentAdvanced runs each time a multi-segment move advances to the
	// next queued waypoint, with the newly active segment. It does not run
	// for the first segment (MoveToLocation already returns it) or for the
	// final segment's completion (arrived does).
	segmentAdvanced(event.Move)
	// pawnStepped runs when the arrival timer of a tracking pawn walk steps
	// the walker from from to to, before the walk's milestone.
	pawnStepped(from, to location.Location)
	// knowsPawn reports whether the actor still knows the pawn its walk
	// heads for; the arrival timer ends the walk of a pawn it does not.
	knowsPawn(Pawn) bool
	// mayCatchUp reports whether a request heading for pawn (nil for a
	// fixed point) may run the retarget catch-up of a walk in flight: the
	// actor is visible and knows pawn.
	mayCatchUp(Pawn) bool
	// debugged reports a debug event of a mover whose moves or paths are
	// debugged.
	debugged(event.Event)
}

// ToggleDebug flips the debugging of this mover's moves (or, with path,
// of its routed searches) and reports whether it is now on.
func (m *CreatureMove) ToggleDebug(path bool) bool {
	bit := debugMove
	if path {
		bit = debugPath
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.debug.Load() ^ bit
	m.debug.Store(now)
	if now == 0 && m.rs != nil {
		m.rs.debugOut = nil
	}
	return now&bit != 0
}

// DebugMove reports whether this mover's moves are debugged.
func (m *CreatureMove) DebugMove() bool {
	return m.debug.Load()&debugMove != 0
}

// flushDebug reports the debug events the last request queued to the
// owner. Callers do not hold mu.
func (m *CreatureMove) flushDebug() {
	if m.debug.Load() == 0 {
		return
	}
	m.mu.Lock()
	if m.rs == nil {
		m.mu.Unlock()
		return
	}
	out, owner := m.rs.debugOut, m.owner
	m.rs.debugOut = nil
	m.mu.Unlock()
	if owner == nil {
		return
	}
	for _, ev := range out {
		owner.debugged(ev)
	}
}

// debugStartLocked queues the debug report of a request accepted from
// origin, whose first leg ends at destination: a walk tracking pawn when
// tracks is set, else one heading for the position of pawn or of the
// creature a follow request follows. Callers hold mu.
func (m *CreatureMove) debugStartLocked(origin, destination location.Location, pawn Pawn, tracks bool, offset int) {
	if m.debug.Load()&debugMove == 0 {
		return
	}
	ev := event.MoveDebugStart{
		Origin:      origin,
		Destination: destination,
		Route:       append([]location.Location(nil), m.rs.waypoints...),
		Pawn:        pawn != nil && tracks,
		Offset:      offset,
	}
	followed := m.rs.debugFollowed
	if h, ok := pawn.(headed); ok && !tracks {
		followed = h
	}
	if followed != nil {
		ev.Followed, ev.DestinationHeading = true, followed.Heading()
	}
	m.rs.debugOut = append(m.rs.debugOut, ev)
}

// headed is a creature that faces a heading.
type headed interface {
	Heading() int
}

// NewCreatureMove builds movement state at origin with a non-negative ground
// speed. Zero is a valid, stationary speed (e.g. an immobile scripted NPC) —
// MoveToLocation rejects any actual movement request once speed is zero.
func NewCreatureMove(origin location.Location, speed float64, geo Geo, opts ...Option) (*CreatureMove, error) {
	state := &CreatureMove{}
	if err := state.Init(origin, speed, geo, nil, opts...); err != nil {
		return nil, err
	}
	return state, nil
}

// QueueSource names the queue a mover's arrival callbacks run on: the owning
// actor's, read at each use so an actor whose queue moves (a summon follows
// its owner's) takes its movement along.
type QueueSource interface {
	Queue() *sim.Queue
}

// fixedQueue is the QueueSource of a mover whose queue never changes.
type fixedQueue struct{ q *sim.Queue }

func (f fixedQueue) Queue() *sim.Queue { return f.q }

// Option configures a CreatureMove when NewCreatureMove or Init builds it.
type Option func(*CreatureMove)

// WithQueue runs the mover's arrival callbacks as tasks on q. A move with a
// positive duration needs a queue.
func WithQueue(q *sim.Queue) Option {
	return func(m *CreatureMove) { m.queue = fixedQueue{q: q} }
}

// WithWaterSurface gives the mover the query for the water zone at a
// position: its surface level, and whether the position lies in one. A mover
// standing in a water zone swims, capped at the surface while the floor lies
// deeper than waterDepthMin below it. Without one (or with a nil query) the
// mover stays on the ground, capped at the world max.
func WithWaterSurface(query func(location.Location) (int, bool)) Option {
	return func(m *CreatureMove) { m.water = query }
}

// WithZoneSwim makes a player mover swim only while SetSwimming says so,
// instead of whenever the water query finds it in a water zone. The water
// query then only caps a flying mover at the surface.
func WithZoneSwim() Option {
	return func(m *CreatureMove) { m.zoneSwim = true }
}

// WithCreatureZoneSwim is WithZoneSwim for a mover that is not a player (an
// NPC or a summon): while its zones hold it in water it swims, held at the
// surface of the water zone it stands in when the floor lies deeper than
// waterDepthMin below it.
func WithCreatureZoneSwim() Option {
	return func(m *CreatureMove) { m.zoneSwim, m.capSwimmer = true, true }
}

// Init initializes zero movement state embedded in a live actor, whose
// arrival callbacks run on the queue queue names at each use, configured by
// opts. Do not call it after the state is exposed to callers.
func (m *CreatureMove) Init(origin location.Location, speed float64, geo Geo, queue QueueSource, opts ...Option) error {
	if geo == nil {
		return errors.New("move: nil geodata")
	}
	if speed < 0 || math.IsNaN(speed) || math.IsInf(speed, 0) {
		return errors.New("move: speed must not be negative")
	}
	m.origin = origin
	m.destination = origin
	m.setAccurateLocked(origin)
	m.speed = speed
	m.geo = geo
	m.queue = queue
	for _, opt := range opts {
		opt(m)
	}
	return nil
}

// setAccurateLocked reseeds the accurate position at the cell at. Callers
// hold mu or own the state exclusively.
func (m *CreatureMove) setAccurateLocked(at location.Location) {
	m.accurateX = float64(at.X)
	m.accurateY = float64(at.Y)
	m.accurateZ = float64(at.Z)
}

// Speed returns the speed movement updates currently use.
func (m *CreatureMove) Speed() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.speed
}

// SetSpeed changes the speed used by subsequent movement updates. An
// in-flight leg keeps going from where it stands, its arrival re-timed for
// the distance left at the new speed; at zero speed it stalls without an
// arrival until the speed returns.
func (m *CreatureMove) SetSpeed(speed float64) {
	if !validSpeed(speed) {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.speed == speed {
		return
	}
	m.speed = speed
	m.retimeLocked()
}

// SetSpeeds is SetSpeed for a player's mover, whose moves start slower: the
// first walkStartUpdates position updates of each move advance at
// startSpeed, the rest at speed. The count restarts only once a move stops,
// so retargeting a walk in flight keeps its pace. It also makes the mover
// step by the player rules (see CreatureMove).
func (m *CreatureMove) SetSpeeds(speed, startSpeed float64) {
	if !validSpeed(speed) || !validSpeed(startSpeed) {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.speed == speed && m.hasStartSpeed && m.startSpeed == startSpeed {
		return
	}
	m.speed = speed
	m.startSpeed = startSpeed
	m.hasStartSpeed = true
	m.retimeLocked()
}

// playerStepsLocked reports that the mover steps by the player rules, which
// SetSpeeds opts it into. Callers hold mu.
func (m *CreatureMove) playerStepsLocked() bool {
	return m.hasStartSpeed
}

// nowLocked reads the queue clock, or the zero time with no queue. Callers
// hold mu.
func (m *CreatureMove) nowLocked() time.Time {
	q := m.queueLocked()
	if q == nil {
		return time.Time{}
	}
	return q.Now()
}

// queueLocked returns the queue arrival callbacks run on, nil with none.
// Callers hold mu.
func (m *CreatureMove) queueLocked() *sim.Queue {
	if m.queue == nil {
		return nil
	}
	return m.queue.Queue()
}

// playerPassed is how far a player's position update covering elapsed
// advances at speed: the elapsed whole milliseconds, at least one, of the
// speed per second.
func playerPassed(speed float64, elapsed time.Duration) float64 {
	ms := elapsed.Milliseconds()
	if ms <= 0 {
		ms = 1
	}
	return speed / (1000 / float64(ms))
}

// roundHalfUp rounds v to the nearest integer, halves toward +Inf.
func roundHalfUp(v float64) int {
	return int(math.Floor(v + 0.5))
}

func validSpeed(speed float64) bool {
	return speed >= 0 && !math.IsNaN(speed) && !math.IsInf(speed, 0)
}

// retimeLocked re-times an in-flight leg's arrival for the distance left at
// the current speeds; at zero speed it stalls without an arrival until the
// speed returns. Callers hold mu.
func (m *CreatureMove) retimeLocked() {
	if !m.moving || m.queueLocked() == nil {
		return
	}
	if m.speed == 0 {
		m.rescheduleLocked(0)
		return
	}
	if delay := m.arrivalDelayLocked(); delay > 0 {
		m.rescheduleLocked(delay)
	}
}

// updateSpeedLocked is the speed the current position update advances at.
// Callers count the update first.
func (m *CreatureMove) updateSpeedLocked() float64 {
	if m.hasStartSpeed && m.rs.updates <= walkStartUpdates {
		return m.startSpeed
	}
	return m.speed
}

// travelTicksLocked is how many position updates cover distance from the
// update count reached so far, the remaining start-speed updates first.
// It is NaN or +Inf when the speeds cannot cover it. Callers hold mu.
func (m *CreatureMove) travelTicksLocked(distance float64) float64 {
	var ticks float64
	if m.hasStartSpeed && m.rs.updates < walkStartUpdates {
		startTicks := float64(walkStartUpdates - m.rs.updates)
		startStep := m.startSpeed / 10
		if startStep > 0 && distance <= startTicks*startStep {
			return math.Ceil(distance / startStep)
		}
		ticks = startTicks
		distance -= startTicks * startStep
	}
	return ticks + math.Ceil(distance/(m.speed/10))
}

// arrivalDelayLocked is how long the rest of the active leg takes from the
// accurate position, at least one position update; on the last leg of a
// tracking pawn walk only up to where it stops short of the destination,
// plus the update whose step brings it strictly within the offset of a
// creature pawn, so the timer falls due past the update that ends the walk.
// It is 0 when the leg cannot finish at the current speeds. It records the
// move type the leg is timed with. Callers hold mu.
func (m *CreatureMove) arrivalDelayLocked() time.Duration {
	m.timedType = m.moveTypeLocked()
	distance := m.leftLocked(m.timedType, m.accurateX, m.accurateY)
	var within float64
	if m.onTrackedPawnLegLocked() {
		distance = max(distance-float64(m.rs.pawnStop), 0)
		if m.rs.pawnStop > 0 {
			within = 1
		}
	}
	ticks := m.travelTicksLocked(distance) + within
	if math.IsNaN(ticks) || ticks > maxTravelTicks {
		return 0
	}
	return max(time.Duration(ticks)*PositionUpdateInterval, PositionUpdateInterval)
}

// onLastPawnLegLocked reports that the active leg is the last one of a pawn
// walk, the leg that stops at the pawn. Callers hold mu.
func (m *CreatureMove) onLastPawnLegLocked() bool {
	return m.moving && m.rs.pawn != nil && len(m.rs.waypoints) == 0
}

// onTrackedPawnLegLocked reports that the active leg is the last one of a
// tracking pawn walk, the leg that re-aims at the pawn. Callers hold mu.
func (m *CreatureMove) onTrackedPawnLegLocked() bool {
	return m.onLastPawnLegLocked() && m.rs.pawnTracks
}

// setOwner records the controller this move reports milestones to. With no
// owner (the default) every milestone is a no-op.
func (m *CreatureMove) setOwner(owner moveOwner) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.owner = owner
}

// Queue returns the queue arrival callbacks run on, nil with none.
func (m *CreatureMove) Queue() *sim.Queue {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.queueLocked()
}

// SetFlying records whether the mover flies (a wyvern rider).
func (m *CreatureMove) SetFlying(flying bool) {
	m.mu.Lock()
	m.flying = flying
	m.mu.Unlock()
}

// SetInBoat records whether the mover, a player, rides a boat. A passenger's
// own server-side steps are held at the surface of the water zone it stands
// in, as a flyer's are.
func (m *CreatureMove) SetInBoat(inBoat bool) {
	m.mu.Lock()
	m.inBoat = inBoat
	m.mu.Unlock()
}

// SetSwimming records whether the mover's zones hold it in water, for a mover
// WithZoneSwim or WithCreatureZoneSwim opted in. A leg in flight is re-timed for the distance left
// under the new move type.
func (m *CreatureMove) SetSwimming(swimming bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.swimming == swimming {
		return
	}
	m.swimming = swimming
	if m.moving && m.moveTypeLocked() != m.timedType {
		m.retimeLocked()
	}
}

// MoveType reports how the mover travels from where it stands now.
func (m *CreatureMove) MoveType() MoveType {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moveTypeLocked()
}

// moveTypeLocked is the mover's MoveType at its origin: swimming in a water
// zone (for a WithZoneSwim mover, while SetSwimming says so), else flying
// when SetFlying marks it, else on the ground. Callers hold mu.
func (m *CreatureMove) moveTypeLocked() MoveType {
	if m.zoneSwim {
		return m.flagTypeLocked()
	}
	if m.water != nil {
		if _, ok := m.water(m.origin); ok {
			return MoveSwim
		}
	}
	if m.flying {
		return MoveFly
	}
	return MoveGround
}

// flagTypeLocked is a WithZoneSwim mover's MoveType: swimming while
// SetSwimming says so, else flying when SetFlying marks it, else on the
// ground. Callers hold mu.
func (m *CreatureMove) flagTypeLocked() MoveType {
	switch {
	case m.swimming:
		return MoveSwim
	case m.flying:
		return MoveFly
	}
	return MoveGround
}

// span is the length of the leg (dx, dy, dz) a mover of type t covers: on
// the ground plane for a ground mover, through space otherwise.
func span(t MoveType, dx, dy, dz float64) float64 {
	if t == MoveGround {
		return math.Sqrt(dx*dx + dy*dy)
	}
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

// between is the length of the leg from a to b a mover of type t covers.
func between(t MoveType, a, b location.Location) float64 {
	return span(t, float64(b.X)-float64(a.X), float64(b.Y)-float64(a.Y), float64(b.Z)-float64(a.Z))
}

// leftLocked is how far a mover of type t standing at (x, y) and the
// origin's height has left to the destination. Callers hold mu.
func (m *CreatureMove) leftLocked(t MoveType, x, y float64) float64 {
	return span(t, float64(m.destination.X)-x, float64(m.destination.Y)-y, float64(m.destination.Z)-float64(m.origin.Z))
}

// inRadius reports whether a lies strictly within radius of b as a mover of
// type t measures it: on the ground plane for a ground mover, in 3D
// otherwise.
func inRadius(t MoveType, a, b location.Location, radius int) bool {
	if t == MoveGround {
		return a.In2DRadius(b, radius)
	}
	return a.In3DRadius(b, radius)
}

// CanMoveTo reports whether a straight-line geodata walk from the current
// origin reaches target.
func (m *CreatureMove) CanMoveTo(target location.Location) bool {
	m.mu.Lock()
	origin := m.origin
	geo := m.geo
	m.mu.Unlock()
	return geo.CanMove(origin.X, origin.Y, origin.Z, target.X, target.Y, target.Z)
}

// Position returns the actor's current server-authoritative position.
func (m *CreatureMove) Position() location.Location {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.origin
}

// SetPosition records the actor's current server-authoritative position.
func (m *CreatureMove) SetPosition(position location.Location) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.origin = position
	m.setAccurateLocked(position)
	if m.destination == position {
		// Position reports arrival at the active destination; any queued
		// segments are dropped, since the caller is the authoritative
		// source of position corrections.
		m.haltLocked()
	}
}

// ValidLocation resolves a destination against this creature's movement
// geodata without starting an ordinary move. Movement never initialized with
// geodata applies no correction and returns the destination unchanged.
func (m *CreatureMove) ValidLocation(ox, oy, oz, tx, ty, tz int) location.Location {
	m.mu.Lock()
	geo := m.geo
	m.mu.Unlock()
	if geo == nil {
		return location.Location{X: tx, Y: ty, Z: tz}
	}
	return geo.ValidLocation(ox, oy, oz, tx, ty, tz)
}

// Height is the geodata floor at (x, y) using z as the search hint.
func (m *CreatureMove) Height(x, y, z int) int16 {
	m.mu.Lock()
	geo := m.geo
	m.mu.Unlock()
	return geo.Height(x, y, z)
}

// Walkable reports whether (x, y, z) is open geodata in every direction.
func (m *CreatureMove) Walkable(x, y, z int) bool {
	m.mu.Lock()
	geo := m.geo
	m.mu.Unlock()
	return geo.Walkable(x, y, z)
}

// MoveToLocation is the outcome-free convenience form of
// MoveToLocationWithPathOutcome, retained for tests and embedded movement
// state. Production chase/wander/walker accounting goes through Controller.
func (m *CreatureMove) MoveToLocation(target location.Location) (event.Move, error) {
	catchUp := m.mayCatchUp(nil)
	defer m.flushDebug()
	m.mu.Lock()
	defer m.mu.Unlock()
	ev, _, err := m.moveToLocationLocked(target, nil, 0, false, catchUp, false)
	return ev, err
}

// MoveToLocationWithPathOutcome behaves like MoveToLocation and also reports
// how geodata resolved the route, so callers can count blocked pathfinding
// attempts the same way a successful routed search clears that streak.
func (m *CreatureMove) MoveToLocationWithPathOutcome(target location.Location) (event.Move, pathFindResult, error) {
	catchUp := m.mayCatchUp(nil)
	defer m.flushDebug()
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moveToLocationLocked(target, nil, 0, false, catchUp, false)
}

// followToLocationWithPathOutcome is MoveToLocationWithPathOutcome toward
// target, the position of followed: a debugged walk reports the heading
// followed faces with it.
func (m *CreatureMove) followToLocationWithPathOutcome(target location.Location, followed any) (event.Move, pathFindResult, error) {
	catchUp := m.mayCatchUp(nil)
	defer m.flushDebug()
	m.mu.Lock()
	defer m.mu.Unlock()
	rs := m.routeLocked()
	rs.debugFollowed, _ = followed.(headed)
	defer func() { rs.debugFollowed = nil }()
	return m.moveToLocationLocked(target, nil, 0, false, catchUp, false)
}

// MoveStraightToLocation starts a walk straight for target with
// path-finding off: no route around a closed line, which ends the walk
// blocked on the position update that meets it, its arrival timer included.
func (m *CreatureMove) MoveStraightToLocation(target location.Location) (event.Move, error) {
	catchUp := m.mayCatchUp(nil)
	defer m.flushDebug()
	m.mu.Lock()
	defer m.mu.Unlock()
	ev, _, err := m.moveToLocationLocked(target, nil, 0, false, catchUp, true)
	return ev, err
}

// MoveToPawnWithPathOutcome starts a tracking pawn walk straight toward
// pawn's current position: on its last leg every position update re-aims it
// at where pawn stands then, and the walk ends once within offset of a
// creature pawn (2D on the ground, 3D swimming or flying), or on the point of
// any other pawn. It otherwise reports like MoveToLocationWithPathOutcome.
func (m *CreatureMove) MoveToPawnWithPathOutcome(pawn Pawn, offset int) (event.Move, pathFindResult, error) {
	x, y, z := pawn.Position()
	catchUp := m.mayCatchUp(pawn)
	defer m.flushDebug()
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moveToLocationLocked(location.Location{X: x, Y: y, Z: z}, pawn, offset, true, catchUp, false)
}

// ChasePawnWithPathOutcome starts a chase pawn walk toward pawn's current
// position, routed like MoveToLocationWithPathOutcome: the destination stays
// where pawn stood at the request, and the walk ends on its last leg at the
// first position within offset of where a creature pawn stands then (2D on
// the ground, 3D swimming or flying).
func (m *CreatureMove) ChasePawnWithPathOutcome(pawn Pawn, offset int) (event.Move, pathFindResult, error) {
	x, y, z := pawn.Position()
	catchUp := m.mayCatchUp(pawn)
	defer m.flushDebug()
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moveToLocationLocked(location.Location{X: x, Y: y, Z: z}, pawn, offset, false, catchUp, false)
}

type pathFindResult int

const (
	pathDirect pathFindResult = iota
	pathRouted
	pathFailed
)

// mayCatchUp reports whether a request heading for pawn (nil for a fixed
// point) may run the retarget catch-up of a player's walk in flight (see
// moveOwner.mayCatchUp). It reads the owner's answer without holding mu, as
// that may take other actors' locks.
func (m *CreatureMove) mayCatchUp(pawn Pawn) bool {
	m.mu.Lock()
	owner := m.owner
	retarget := m.moving && m.playerStepsLocked()
	m.mu.Unlock()
	return !retarget || owner == nil || owner.mayCatchUp(pawn)
}

// moveToLocationLocked starts a request toward target. catchUp lets a
// player's walk in flight first run its retarget catch-up; straight makes a
// walk to a fixed point that does not path-find. Callers hold mu.
//
// The requested height is kept as asked: the route search starts from it and
// a direct walk broadcasts it. Only each step and the arrival land a ground
// mover on the floor (see stepLocked and finishLocked).
func (m *CreatureMove) moveToLocationLocked(target location.Location, pawn Pawn, offset int, tracks, catchUp, straight bool) (event.Move, pathFindResult, error) {
	rs := m.routeLocked()
	moveType := m.moveTypeLocked()
	// Retargeting an in-flight walk keeps a mid-route block sticky through
	// the new destination, and the start-speed update count running. Only a
	// fresh request (not currently moving) clears them. A player's walk in
	// flight first advances by the time passed since its last update, unless
	// catchUp holds it where it stands.
	if !m.moving {
		m.routeBlocked = false
		rs.updates = 0
	} else if m.playerStepsLocked() && catchUp {
		m.catchUpLocked()
	}
	if m.playerStepsLocked() {
		rs.lastUpdate = m.nowLocked()
	}

	// Same-cell requests complete on the next movement tick.
	if target.X == m.origin.X && target.Y == m.origin.Y && (moveType == MoveGround || target.Z == m.origin.Z) {
		rs.waypoints = nil
		m.destination = target
		m.setAccurateLocked(m.origin)
		m.setPawnLocked(pawn, offset, tracks)
		rs.straight = straight
		m.moving = true
		m.rescheduleLocked(PositionUpdateInterval)
		m.debugStartLocked(m.origin, target, pawn, tracks, offset)
		return event.Move{Origin: m.origin, Destination: target, Speed: m.speed}, pathDirect, nil
	}

	if m.speed == 0 {
		return event.Move{}, pathDirect, errors.New("move: actor cannot move at zero speed")
	}

	// A tracking pawn walk heads straight for the pawn, and a straight walk
	// for its point: a closed line ends either blocked on the update that
	// meets it, never routed around.
	destination, outcome := target, pathDirect
	var waypoints []location.Location
	if (pawn == nil || !tracks) && !straight {
		destination, waypoints, outcome = m.resolvePathLocked(target)
	}

	distance := between(moveType, m.origin, destination)
	ticks := m.travelTicksLocked(distance)
	if math.IsNaN(ticks) || ticks > maxTravelTicks {
		return event.Move{}, outcome, errors.New("move: duration exceeds limit")
	}
	duration := time.Duration(ticks) * PositionUpdateInterval
	origin := m.origin
	m.setAccurateLocked(origin)
	m.destination = destination
	rs.waypoints = waypoints
	if outcome == pathRouted {
		rs.routeBuf ^= 1
	}
	m.setPawnLocked(pawn, offset, tracks)
	rs.straight = straight
	m.moving = true
	m.rescheduleLocked(m.arrivalDelayLocked())
	m.debugStartLocked(origin, destination, pawn, tracks, offset)

	return event.Move{
		Origin:      origin,
		Destination: destination,
		Speed:       m.speed,
		Duration:    duration,
	}, outcome, nil
}

// setPawnLocked makes the request a pawn walk toward pawn, tracking it when
// tracks, or a walk to a fixed point when pawn is nil. Only a creature pawn
// stops the walk offset short of it. Callers hold mu.
func (m *CreatureMove) setPawnLocked(pawn Pawn, offset int, tracks bool) {
	rs := m.rs
	rs.pawn = pawn
	rs.pawnStop = 0
	if pawn != nil && pawn.Kind().Creature() {
		rs.pawnStop = offset
	}
	rs.pawnTracks = pawn != nil && tracks
	rs.pawnGen++
}

// resolvePathLocked applies the three-tier route resolution a move request
// uses: a straight-line reachability check (tier 1), a routed search around
// the obstacle (tier 2), and a partial-progress last reachable point when
// the route cannot complete (tier 3). The returned destination is the
// first segment to walk; waypoints holds the remaining segments, if any.
//
// origin carries geodata-snapped Z; target carries the requested Z.
//
// A player that swims or flies from the origin takes no routed search: a
// flier's line is open by the fly corridor (a swimmer's by the ground line),
// and a line that is not ends at the last point a flier reaches along it.
// A swimmer's target under every floor of its cell is first raised onto
// that cell's lowest floor (swimFloorLocked), so a click a little under the
// seabed swims to the seabed rather than nowhere.
// Any other mover resolves on the ground whatever its move type.
func (m *CreatureMove) resolvePathLocked(target location.Location) (location.Location, []location.Location, pathFindResult) {
	moveType := MoveGround
	if m.playerStepsLocked() {
		moveType = m.moveTypeLocked()
	}
	var open bool
	if moveType == MoveFly {
		open = m.geo.CanFly(m.origin.X, m.origin.Y, m.origin.Z, flyCorridorHeight, target.X, target.Y, target.Z)
	} else {
		if moveType == MoveSwim {
			if floor, under := m.swimFloorLocked(target); under {
				target.Z = floor
			}
		}
		open = m.geo.CanMove(m.origin.X, m.origin.Y, m.origin.Z, target.X, target.Y, target.Z)
	}
	if open {
		return target, nil, pathDirect
	}
	if moveType != MoveGround {
		fallback := m.geo.ValidFlyLocation(m.origin.X, m.origin.Y, m.origin.Z, flyCorridorHeight, target.X, target.Y, target.Z)
		return fallback, nil, pathFailed
	}

	if path, ok, tr := m.findPathLocked(target); ok && len(path) >= 2 {
		if tr != nil {
			rs := m.routeLocked()
			rs.debugOut = append(rs.debugOut, event.PathDebug{Strokes: debugStrokes(tr)})
		}
		// The pathfinder returns every corner plus the final target cell,
		// omitting the origin. Treat the first entry as the active segment
		// and queue the rest for per-segment advancement.
		return path[0], path[1:], pathRouted
	}

	fallback := m.geo.ValidLocation(m.origin.X, m.origin.Y, m.origin.Z, target.X, target.Y, target.Z)
	return fallback, nil, pathFailed
}

// findPathLocked runs the routed search from origin to target into the
// route buffer the current waypoints do not use, keeping its grown storage
// for the next search. The caller makes that buffer current (routeBuf) only
// when it commits the route. A mover whose paths are debugged searches
// traced, and gets the trace back. Callers hold mu.
func (m *CreatureMove) findPathLocked(target location.Location) ([]location.Location, bool, *engine.Trace) {
	rs := m.routeLocked()
	next := rs.routeBuf ^ 1
	var path []location.Location
	var ok bool
	var tr *engine.Trace
	if g, traced := m.geo.(tracedPathFinder); traced && m.debug.Load()&debugPath != 0 {
		tr = &engine.Trace{}
		var found []location.Location
		found, ok = g.FindPathTraced(m.origin, target, tr)
		path = append(rs.routeBufs[next][:0], found...)
	} else if g, into := m.geo.(pathIntoFinder); into {
		path, ok = g.FindPathInto(rs.routeBufs[next][:0], m.origin, target)
	} else {
		var found []location.Location
		found, ok = m.geo.FindPath(m.origin, target)
		path = append(rs.routeBufs[next][:0], found...)
	}
	rs.routeBufs[next] = path[:0]
	return path, ok, tr
}

// debugStrokes copies the shapes tr drew into debug strokes.
func debugStrokes(tr *engine.Trace) []event.DebugStroke {
	out := make([]event.DebugStroke, len(tr.Strokes))
	for i, s := range tr.Strokes {
		out[i] = event.DebugStroke{
			Label: s.Label, Color: s.Color, LabelColored: s.LabelColored, Line: s.Line,
			X: s.X, Y: s.Y, Z: s.Z, X2: s.X2, Y2: s.Y2, Z2: s.Z2,
		}
	}
	return out
}

// rescheduleLocked cancels any pending arrival timer and, for a positive
// duration, starts a new one that advances origin to destination and fires
// the arrived hook once it elapses. It always advances moveSeq, so an
// arrival callback that already left the timer (Stop lost the race) is
// dropped even when no new timer replaces it. Callers hold mu.
func (m *CreatureMove) rescheduleLocked(duration time.Duration) {
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	m.moveSeq++
	m.timedSteps = int(duration / PositionUpdateInterval)
	if duration <= 0 {
		return
	}
	seq := m.moveSeq
	m.timer = m.queueLocked().After(duration, func() { m.onArrive(seq) })
}

func (m *CreatureMove) onArrive(seq uint64) {
	// Read the pawn's position, and whether the actor still knows it,
	// before taking mu for the leg's end: either may take other actors'
	// locks. Every change to the leg advances moveSeq.
	m.mu.Lock()
	if seq != m.moveSeq || !m.moving {
		m.mu.Unlock()
		return
	}
	var pawn Pawn
	if m.onLastPawnLegLocked() && (m.rs.pawnTracks || m.rs.pawnStop > 0) {
		pawn = m.rs.pawn
	}
	owner := m.owner
	m.mu.Unlock()
	var pawnAt location.Location
	known := true
	if pawn != nil {
		x, y, z := pawn.Position()
		pawnAt = location.Location{X: x, Y: y, Z: z}
		known = owner == nil || owner.knowsPawn(pawn)
	}

	m.mu.Lock()
	if seq != m.moveSeq || !m.moving {
		m.mu.Unlock()
		return
	}
	from, ground := m.origin, m.moveTypeLocked() == MoveGround
	var action func()
	switch {
	case pawn != nil && !known:
		// As the update does (abandonPawnWalk), the walk ends where the
		// actor stands, as an arrival.
		action = m.endLocked()
	case pawn != nil:
		action = m.runOutLegLocked(pawnAt)
	case m.rs.straight:
		// A straight walk's line may close before its point: the timer
		// runs the position updates it stands for, as for a pawn walk.
		action = m.runOutLegLocked(location.Location{})
	default:
		action = m.finishLocked()
	}
	to := m.origin
	m.mu.Unlock()

	// The timer stands for the position updates it ran: a debugged mover
	// reports where they took it.
	if owner != nil && to != from && m.DebugMove() {
		owner.debugged(event.MoveDebugStep{From: from, To: to, Ground: ground})
	}
	if action != nil {
		action()
	}
}

// runOutLegLocked ends the last leg of a pawn walk, or a straight walk,
// whose arrival timer elapsed before a position update ended it, where the
// position updates the timer stands for would: it takes their steps one by one from where the
// actor stands, a tracking walk re-aiming each at pawnAt (where the pawn
// stands now), and ends the walk at the first step within the offset of
// pawnAt (2D on the ground, 3D swimming or flying), or on the leg's end.
// When the steps run out first (a tracking walk whose pawn moved away since
// the timer was armed), the walk goes on from there, re-timed for the rest.
//
// A ground walker reads each step's floor from the height the step before
// it landed on, as the updates do, so a run up stairs over a floor stays on
// the stairs; a step whose line is closed ends the walk blocked where the
// last open step left it, as the update meeting it would. A tracking walk
// turns the walker toward its last step, before the walk's milestone.
// Callers hold mu.
func (m *CreatureMove) runOutLegLocked(pawnAt location.Location) func() {
	moveType, maxZ := m.waterLocked()
	player := m.playerStepsLocked()
	var stepFrom location.Location
	stepped := false
	end := false
	rs := m.rs
	for range max(m.timedSteps, 1) {
		rs.updates++
		if rs.pawnTracks {
			m.destination = pawnAt
		}
		passed := m.updateSpeedLocked() * PositionUpdateInterval.Seconds()
		if player {
			passed = playerPassed(m.updateSpeedLocked(), PositionUpdateInterval)
		}
		next, accurate, reached, open := m.openStepLocked(passed, moveType, maxZ)
		if !open {
			m.routeBlocked = true
			var turn func()
			if stepped {
				turn = m.turnLocked(stepFrom)
			}
			return chain(turn, m.stopBlockedLocked())
		}
		if reached {
			accurate = [3]float64{float64(next.X), float64(next.Y), float64(next.Z)}
		}
		stepFrom, stepped = m.origin, true
		m.accurateX, m.accurateY, m.accurateZ = accurate[0], accurate[1], accurate[2]
		m.origin = next
		if reached || (rs.pawnStop > 0 && inRadius(moveType, next, pawnAt, rs.pawnStop)) {
			end = true
			break
		}
	}
	turn := m.turnLocked(stepFrom)
	if end {
		return chain(turn, m.endLocked())
	}
	if player {
		rs.lastUpdate = m.nowLocked()
	}
	m.retimeLocked()
	return turn
}

// turnLocked is the turn a tracking pawn walk's step from from to the
// origin takes, for the caller to run after unlocking; nil for any other
// walk. Callers hold mu.
func (m *CreatureMove) turnLocked(from location.Location) func() {
	owner := m.owner
	if owner == nil || !m.rs.pawnTracks {
		return nil
	}
	to := m.origin
	return func() { owner.pawnStepped(from, to) }
}

// chain runs first and then second, either of which may be nil.
func chain(first, second func()) func() {
	switch {
	case first == nil:
		return second
	case second == nil:
		return first
	}
	return func() {
		first()
		second()
	}
}

// endLocked stops the move where the actor stands and returns the arrival
// hook for the caller to invoke after unlocking. Callers hold mu.
func (m *CreatureMove) endLocked() func() {
	m.rescheduleLocked(0)
	m.haltLocked()
	return m.arrivalHookLocked()
}

// finishLocked completes the just-elapsed segment and either advances to the
// next queued waypoint or, once the queue is empty, stops the move. It
// returns a callback for the caller to invoke after unlocking: the arrived
// hook when the move is fully done, or the segment-advanced hook (bound to
// the newly active segment's event) when another waypoint remains. Callers
// hold mu.
func (m *CreatureMove) finishLocked() func() {
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	// Snap to the just-completed segment's destination, on the floor there
	// for a ground mover: a leg finished without a step still lands on it.
	if m.moveTypeLocked() == MoveGround {
		m.destination.Z = int(m.geo.Height(m.destination.X, m.destination.Y, m.destination.Z))
	}
	m.destination.Z = min(m.destination.Z, m.maxZLocked())
	m.origin = m.destination
	m.setAccurateLocked(m.destination)

	// Advance through any remaining waypoints. Zero-distance segments are
	// skipped silently; a positive-distance segment becomes the active
	// destination with a freshly scheduled arrival timer. Scheduling a new
	// timer advances moveSeq, so the previous segment's onArrive callback
	// (if still in flight) is ignored.
	rs := m.rs
	for len(rs.waypoints) > 0 {
		next := rs.waypoints[0]
		rs.waypoints = rs.waypoints[1:]
		distance := between(m.moveTypeLocked(), m.origin, next)
		ticks := m.travelTicksLocked(distance)
		if math.IsNaN(ticks) || ticks > maxTravelTicks {
			// Unrepresentable next-segment duration: stop here, drop tail.
			return m.endLocked()
		}
		if ticks <= 0 {
			// Zero-distance segment: snap forward and continue.
			m.destination = next
			m.origin = next
			m.setAccurateLocked(next)
			continue
		}
		m.destination = next
		m.moving = true
		m.rescheduleLocked(m.arrivalDelayLocked())
		ev := m.currentEventLocked()
		owner := m.owner
		if owner == nil {
			return nil
		}
		return func() { owner.segmentAdvanced(ev) }
	}

	return m.endLocked()
}

// UpdatePosition advances one in-flight movement by step and reports the
// current movement event to broadcast. It returns false after the move has
// already stopped or reaches its final destination. Reaching an intermediate
// waypoint — including when the current leg is blocked and a later waypoint
// remains — returns the next segment's event with true.
//
// On the last leg of a pawn walk toward a creature the walk ends at the
// first position within the walk's offset of the pawn's current position (2D
// on the ground, 3D swimming or flying); a walk toward any other pawn runs
// onto its point. A tracking pawn walk first re-aims the leg at that
// position.
//
// The update stands for step of walking, for a player too: the production
// tick (Controller.PositionUpdate) measures a player's step on the queue
// clock instead.
func (m *CreatureMove) UpdatePosition(step time.Duration) (event.Move, bool) {
	u := m.updatePosition(step, false)
	if u.hook != nil {
		u.hook()
	}
	return u.ev, u.moving
}

// positionUpdate is one position update's outcome. hook is the milestone to
// run once the caller has applied the step; pawnStep reports a step of a
// tracking pawn walk, from the cell from to the cell to, the walker turns
// along.
type positionUpdate struct {
	ev     event.Move
	moving bool
	// seq is the walk generation (moveSeq) ev belongs to.
	seq      uint64
	hook     func()
	pawnStep bool
	from, to location.Location
	// debugStep marks a step of a mover whose moves are debugged, ground
	// one on the ground.
	debugStep, ground bool
}

// stepCurrent reports whether u's step still describes the walk: the walk
// it was computed for goes on and the actor still stands where the step
// put it. A teleport that ran since aborted the walk or moved the actor
// elsewhere, and the step must not be synced over it.
func (m *CreatureMove) stepCurrent(u positionUpdate) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moving && m.moveSeq == u.seq && m.origin == u.ev.Origin
}

// updatePosition runs one position update standing for step. With measured,
// a player's update instead stands for the queue-clock time since its last
// update, the move start or a retarget catch-up, less than a millisecond
// counting as one; any other mover's still stands for step.
func (m *CreatureMove) updatePosition(step time.Duration, measured bool) positionUpdate {
	// Read the pawn's position before taking mu: it may take the pawn's
	// own locks.
	m.mu.Lock()
	var pawn Pawn
	var pawnGen uint64
	if m.moving {
		pawn, pawnGen = m.rs.pawn, m.rs.pawnGen
	}
	m.mu.Unlock()
	var pawnAt location.Location
	if pawn != nil {
		x, y, z := pawn.Position()
		pawnAt = location.Location{X: x, Y: y, Z: z}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.moving {
		return positionUpdate{}
	}
	player := m.playerStepsLocked()
	var now time.Time
	if player {
		now = m.nowLocked()
		if measured {
			step = now.Sub(m.rs.lastUpdate)
		}
	}
	if step <= 0 && !(player && measured) {
		return positionUpdate{ev: m.currentEventLocked(), moving: true, seq: m.moveSeq}
	}
	rs := m.rs
	rs.updates++

	lastPawnLeg := pawn != nil && pawnGen == rs.pawnGen && m.onLastPawnLegLocked()
	tracking := lastPawnLeg && rs.pawnTracks
	if tracking {
		m.destination = pawnAt
	}
	var passed float64
	if player {
		passed = playerPassed(m.updateSpeedLocked(), step)
		rs.lastUpdate = now
	} else {
		passed = m.updateSpeedLocked() * step.Seconds()
	}
	moveType, maxZ := m.waterLocked()
	next, nextAccurate, reached, open := m.openStepLocked(passed, moveType, maxZ)
	if !open {
		m.routeBlocked = true
		ok, hook := m.startNextWaypointLocked()
		if !ok {
			return positionUpdate{hook: m.stopBlockedLocked()}
		}
		return positionUpdate{ev: m.currentEventLocked(), moving: true, seq: m.moveSeq, hook: hook}
	}
	u := positionUpdate{pawnStep: tracking, from: m.origin, to: next, debugStep: m.debug.Load()&debugMove != 0, ground: moveType == MoveGround}
	if reached {
		u.hook = m.finishLocked()
		if !m.moving {
			return u
		}
		// Advanced to the next waypoint segment; report it and fire the
		// segment-advanced hook (if any) so the client is told about the new
		// leg the same tick the server itself commits to it.
		u.ev, u.moving, u.seq = m.currentEventLocked(), true, m.moveSeq
		return u
	}

	m.accurateX, m.accurateY, m.accurateZ = nextAccurate[0], nextAccurate[1], nextAccurate[2]
	m.origin = next
	if lastPawnLeg && rs.pawnStop > 0 && inRadius(moveType, next, pawnAt, rs.pawnStop) {
		u.hook = m.endLocked()
		return u
	}
	// The re-aimed leg's arrival moves with the pawn, and a leg whose
	// mover changed move type (a wade from the shore into water) now
	// measures what is left in the other way.
	if tracking || m.moveTypeLocked() != m.timedType {
		m.retimeLocked()
	}
	u.ev, u.moving, u.seq = m.currentEventLocked(), true, m.moveSeq
	return u
}

// openStepLocked is stepLocked followed by the straight-line check a ground
// step must pass from the origin; open is false when that line is closed.
//
// A ground mover left between two layers of a cell, on neither (a swimmer
// risen above its water zone's top under a deck), reads its step's floor a
// little above its own height and may find the upper layer there, which its
// line, starting from the layer nearest its own height, cannot reach. Rather
// than stand stranded, it then steps onto the layer nearest its own height,
// the floor it stands over, when that line is open. A mover standing on a
// layer keeps the closed step. Callers hold mu.
func (m *CreatureMove) openStepLocked(passed float64, moveType MoveType, maxZ int) (next location.Location, accurate [3]float64, reached, open bool) {
	next, accurate, reached = m.stepLocked(passed, moveType, maxZ)
	if moveType != MoveGround || m.geo.CanMove(m.origin.X, m.origin.Y, m.origin.Z, next.X, next.Y, next.Z) {
		return next, accurate, reached, true
	}
	if int(m.geo.Height(m.origin.X, m.origin.Y, m.origin.Z)) == m.origin.Z {
		return next, accurate, reached, false
	}
	floor := next
	floor.Z = min(int(m.geo.Height(next.X, next.Y, m.origin.Z)), maxZ)
	if floor.Z == next.Z || !m.geo.CanMove(m.origin.X, m.origin.Y, m.origin.Z, floor.X, floor.Y, floor.Z) {
		return next, accurate, reached, false
	}
	if !m.playerStepsLocked() {
		accurate[2] = float64(floor.Z)
	}
	if reached {
		// The leg's end snaps to the destination's floor; keep it on this one.
		m.destination.Z = floor.Z
	}
	return floor, accurate, reached, true
}

// stepLocked is where a mover of type moveType advancing passed units
// toward the destination lands, with the accurate position (x, y, z) there;
// reached reports that the step covers the rest of the leg, landing on the
// destination itself. A ground mover snaps the destination to the floor
// capped at maxZ first, and lands on the floor; a swimming or flying one
// measures the leg in 3D and moves its height toward the destination's,
// capped at maxZ, a swimming player raised onto the floor of its cell when
// it lands a little under every floor there (swimFloorLocked). A player measures the step from its current cell and
// rounds the cell it lands on; any other mover measures it from its
// accurate position and truncates. Callers hold mu.
func (m *CreatureMove) stepLocked(passed float64, moveType MoveType, maxZ int) (next location.Location, accurate [3]float64, reached bool) {
	if moveType == MoveGround {
		m.destination.Z = min(int(m.geo.Height(m.destination.X, m.destination.Y, m.destination.Z)), maxZ)
	}
	fromX, fromY := m.accurateX, m.accurateY
	player := m.playerStepsLocked()
	if player {
		fromX, fromY = float64(m.origin.X), float64(m.origin.Y)
	}
	dx := float64(m.destination.X) - fromX
	dy := float64(m.destination.Y) - fromY
	dz := float64(m.destination.Z) - float64(m.origin.Z)
	left := span(moveType, dx, dy, dz)
	if left == 0 || passed >= left {
		next = m.destination
		next.Z = min(next.Z, maxZ)
		return next, [3]float64{m.accurateX, m.accurateY, m.accurateZ}, true
	}
	fraction := passed / left
	accurate = [3]float64{m.accurateX + dx*fraction, m.accurateY + dy*fraction, m.accurateZ + dz*fraction}
	if player {
		next.X, next.Y = roundHalfUp(accurate[0]), roundHalfUp(accurate[1])
	} else {
		next.X, next.Y = int(accurate[0]), int(accurate[1])
	}
	// A player carries its accurate height from one step to the next under
	// every move type, though only a swimming or flying one lands on it: one
	// that wades in mid-leg swims on from the height its ground steps added
	// up. Any other mover steps from the cell it stands on.
	switch {
	case moveType == MoveGround:
		next.Z = min(int(m.geo.Height(next.X, next.Y, m.origin.Z+2*block.CellHeight)), maxZ)
		if !player {
			accurate[2] = float64(next.Z)
		}
	case player:
		next.Z = min(roundHalfUp(accurate[2]), maxZ)
		if moveType == MoveSwim {
			if floor, under := m.swimFloorLocked(next); under && floor-next.Z <= block.CellIgnoreHeight {
				next.Z = floor
				accurate[2] = float64(floor)
			}
		}
	default:
		next.Z = min(m.origin.Z+int(dz*fraction+0.5), maxZ)
		accurate[2] = float64(next.Z)
	}
	return next, accurate, false
}

// swimFloorLocked reports the lowest floor of at's cell, and whether at, a
// swimming player's target or step, lies under every floor there. A layer
// over at, a deck or a pier over the water, is no floor under it. A Geo that
// cannot tell puts no floor under a swimmer. A target under the floor is
// raised onto it, unbounded: the ground line still has to reach it. A step
// is raised only within block.CellIgnoreHeight of the floor, the slope a
// straight swim line cuts under over uneven ground, so a swimmer never ends
// up stranded a little under the seabed (#5650); a step deeper under it lies
// inside terrain the line passes through and keeps its height, never lifted
// onto ground above it. Callers hold mu.
func (m *CreatureMove) swimFloorLocked(at location.Location) (floor int, under bool) {
	f, ok := m.geo.(floorFinder)
	if !ok || f.HasLayerAtOrBelow(at.X, at.Y, at.Z) {
		return 0, false
	}
	return int(m.geo.Height(at.X, at.Y, at.Z)), true
}

// catchUpLocked is the update a player's walk in flight runs before a
// retarget: it advances toward the current destination, without re-aiming a
// pawn walk, by the time passed since the last update, and counts as a
// position update. A closed line leaves the walker in place and the walk
// blocked. Any other catch-up is a step, counted in catchUps even when it
// stays on the same cell. It runs no milestone, even on reaching the
// destination. Callers hold mu.
func (m *CreatureMove) catchUpLocked() {
	elapsed := m.nowLocked().Sub(m.rs.lastUpdate)
	m.rs.updates++
	moveType, maxZ := m.waterLocked()
	next, accurate, _, open := m.openStepLocked(playerPassed(m.updateSpeedLocked(), elapsed), moveType, maxZ)
	if !open {
		m.routeBlocked = true
		return
	}
	m.accurateX, m.accurateY, m.accurateZ = accurate[0], accurate[1], accurate[2]
	m.origin = next
	m.rs.catchUps++
}

// catchUpCount returns how many retarget catch-ups stepped the mover so far.
func (m *CreatureMove) catchUpCount() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rs == nil {
		return 0
	}
	return m.rs.catchUps
}

// abandonPawnWalk is the position update of the pawn walk gen once its pawn
// is no longer known: the actor does not step, and the walk heads for its
// next queued geopath leg from where the actor stands or, with none left,
// ends there as an arrival. It reports false, with no update, when a later
// request (another gen) replaced the walk.
func (m *CreatureMove) abandonPawnWalk(gen uint64) (positionUpdate, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.moving || m.rs.pawn == nil || m.rs.pawnGen != gen {
		return positionUpdate{}, false
	}
	if ok, hook := m.startNextWaypointLocked(); ok {
		return positionUpdate{ev: m.currentEventLocked(), moving: true, seq: m.moveSeq, hook: hook}, true
	}
	return positionUpdate{hook: m.endLocked()}, true
}

// walkingPawn returns the pawn of the pawn walk under way and its gen, or
// nil.
func (m *CreatureMove) walkingPawn() (Pawn, uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.moving {
		return nil, 0
	}
	return m.rs.pawn, m.rs.pawnGen
}

// maxZLocked is the highest a step from the origin may land. Callers hold
// mu.
func (m *CreatureMove) maxZLocked() int {
	_, maxZ := m.waterLocked()
	return maxZ
}

// waterLocked is the mover's MoveType at its origin (moveTypeLocked) and the
// highest a step from there may land: the surface of the water zone the
// mover stands in when the floor lies deeper than waterDepthMin below it,
// else the world max. It queries the water zone once. Callers hold mu.
//
// A WithZoneSwim mover (a player) is held at the surface while it rides a
// boat, swimming or not, and otherwise only while it flies, never while it
// swims: a flyer whose zones do not hold it in water yet stays capped at the
// surface of the water zone it stands in until they do. A WithCreatureZoneSwim mover is held there only
// while it swims.
func (m *CreatureMove) waterLocked() (MoveType, int) {
	if m.zoneSwim {
		moveType := m.flagTypeLocked()
		capped := moveType == MoveFly || m.inBoat
		if m.capSwimmer {
			capped = moveType == MoveSwim
		}
		if capped {
			if surface, ok := m.surfaceCapLocked(); ok {
				return moveType, surface
			}
		}
		return moveType, worldZMax
	}
	if m.water != nil {
		if surface, ok := m.water(m.origin); ok {
			if !m.playerStepsLocked() && int(m.geo.Height(m.origin.X, m.origin.Y, m.origin.Z))-surface < -waterDepthMin {
				return MoveSwim, surface
			}
			return MoveSwim, worldZMax
		}
	}
	if m.flying {
		return MoveFly, worldZMax
	}
	return MoveGround, worldZMax
}

// surfaceCapLocked is the surface of the water zone at the origin when the
// floor there lies deeper than waterDepthMin below it. Callers hold mu.
func (m *CreatureMove) surfaceCapLocked() (int, bool) {
	if m.water == nil {
		return 0, false
	}
	surface, ok := m.water(m.origin)
	if !ok || int(m.geo.Height(m.origin.X, m.origin.Y, m.origin.Z))-surface >= -waterDepthMin {
		return 0, false
	}
	return surface, true
}

func (m *CreatureMove) arrivalHookLocked() func() {
	if m.owner == nil {
		return nil
	}
	if m.routeBlocked {
		return m.owner.blocked
	}
	return m.owner.arrived
}

func (m *CreatureMove) stopBlockedLocked() func() {
	m.rescheduleLocked(0)
	m.haltLocked()
	if m.owner == nil {
		return nil
	}
	return m.owner.blocked
}

// startNextWaypointLocked starts the next queued geopath leg from the
// current cell without snapping onto the blocked destination. One waypoint
// per tick; a dry queue or a non-positive speed reports that the route is
// exhausted. Callers hold mu.
func (m *CreatureMove) startNextWaypointLocked() (ok bool, action func()) {
	rs := m.rs
	if len(rs.waypoints) == 0 || m.speed <= 0 {
		return false, nil
	}
	next := rs.waypoints[0]
	rs.waypoints = rs.waypoints[1:]
	m.setAccurateLocked(m.origin)
	m.destination = next

	distance := between(m.moveTypeLocked(), m.origin, next)
	ticks := m.travelTicksLocked(distance)
	if math.IsNaN(ticks) || ticks > maxTravelTicks {
		m.haltLocked()
		return false, nil
	}
	m.moving = true
	m.rescheduleLocked(m.arrivalDelayLocked())
	ev := m.currentEventLocked()
	owner := m.owner
	if owner == nil {
		return true, nil
	}
	return true, func() { owner.segmentAdvanced(ev) }
}

func (m *CreatureMove) currentEventLocked() event.Move {
	ev := event.Move{
		Origin:      m.origin,
		Destination: m.destination,
		Speed:       m.speed,
	}
	if m.followMode == FollowOffensive {
		ev.FollowTarget = m.followTarget
		ev.FollowOffset = m.followOffset
	}
	return ev
}

// CancelMove stops any pending arrival timer and leaves the actor at its
// current position, without changing follow state.
func (m *CreatureMove) CancelMove() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rescheduleLocked(0)
	m.haltLocked()
}

// Moving reports whether the current request has non-zero ground distance
// still in flight.
func (m *CreatureMove) Moving() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moving
}

// Destination returns the target of the last accepted movement request.
func (m *CreatureMove) Destination() location.Location {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.destination
}

// MovingTo returns the target of the leg in flight — the first geopath
// segment of a routed walk — and whether a walk is in flight at all.
func (m *CreatureMove) MovingTo() (location.Location, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.destination, m.moving
}

// StartFriendlyFollow starts a friendly follow task for targetID.
func (m *CreatureMove) StartFriendlyFollow(targetID int32, offset int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.followMode = FollowFriendly
	m.followTarget = targetID
	m.followOffset = offset
}

// StartOffensiveFollow starts an offensive follow task for targetID.
func (m *CreatureMove) StartOffensiveFollow(targetID int32, offset int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.followMode = FollowOffensive
	m.followTarget = targetID
	m.followOffset = offset
}

// CancelFollow clears any active follow task.
func (m *CreatureMove) CancelFollow() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.followMode = FollowNone
	m.followTarget = 0
	m.followOffset = 0
}

// Following reports whether a follow task is active.
func (m *CreatureMove) Following() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.followMode != FollowNone
}

// FollowMode returns the active follow mode.
func (m *CreatureMove) FollowMode() FollowMode {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.followMode
}

// FollowTarget returns the object id the active follow task follows, or 0.
func (m *CreatureMove) FollowTarget() int32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.followTarget
}

// FollowInterval returns how often the active follow task should be ticked.
func (m *CreatureMove) FollowInterval() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.followIntervalLocked()
}

func (m *CreatureMove) followIntervalLocked() time.Duration {
	switch m.followMode {
	case FollowFriendly:
		return time.Second
	case FollowOffensive:
		return 500 * time.Millisecond
	default:
		return 0
	}
}

// FollowTick reevaluates the active follow target and starts movement when
// the target is still known and outside the collision-adjusted follow range.
// Tests are the only callers. Path-outcome accounting is not applied here;
// production chase goes through Controller.maybeStartFollow.
func (m *CreatureMove) FollowTick(target TargetSnapshot, actorRadius float64) (event.Move, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.followMode == FollowNone || target.ObjectID != m.followTarget || !target.Known {
		return event.Move{}, false, nil
	}
	if m.followMode == FollowFriendly && target.InBoat {
		return event.Move{}, false, nil
	}

	if inRadius(m.moveTypeLocked(), m.origin, target.Position, followRange(m.followOffset, actorRadius, target.CollisionRadius)) {
		return event.Move{}, false, nil
	}

	followMode := m.followMode
	followOffset := m.followOffset
	ev, _, err := m.moveToLocationLocked(target.Position, nil, 0, false, true, false)
	if err != nil {
		return event.Move{}, false, err
	}
	if followMode == FollowOffensive {
		ev.FollowTarget = target.ObjectID
		ev.FollowOffset = followOffset
	}
	return ev, true, nil
}

func followRange(offset int, actorRadius, targetRadius float64) int {
	return int(float64(offset) + actorRadius + targetRadius)
}
