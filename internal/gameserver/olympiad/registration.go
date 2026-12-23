package olympiad

import (
	"context"
	"slices"
)

// NoblesseGatePass is the item the Olympiad managers pay points out in.
const NoblesseGatePass int32 = 6651

// Applicant is what registration reads of the player asking to compete.
type Applicant struct {
	ObjectID int32
	Name     string
	// BaseClass is the class the player's classed registration and record
	// are kept under.
	BaseClass int
	Noble     bool
	// SubclassActive is set while the player plays one of its subclasses.
	SubclassActive bool
	// CursedWeaponID is the item id of the cursed weapon the player holds,
	// 0 for none.
	CursedWeaponID int32
	// Overweight is set when the player's load is in the third weight band
	// or above, or its inventory is at least 80% full.
	Overweight bool
}

// RegisterResult is the answer to a request to compete.
type RegisterResult int

const (
	// Registered: the player joined the waiting list it asked for.
	Registered RegisterResult = iota
	// RegisterNotInProgress: no competition window is open.
	RegisterNotInProgress
	// RegisterClosing: the window closes in less than ten minutes.
	RegisterClosing
	// RegisterNotNoble: only nobles compete.
	RegisterNotNoble
	// RegisterSubclass: the player plays a subclass.
	RegisterSubclass
	// RegisterCursedWeapon: the player holds the cursed weapon
	// Applicant.CursedWeaponID.
	RegisterCursedWeapon
	// RegisterOverweight: the player carries too much.
	RegisterOverweight
	// RegisterAlreadyNonClassed: the player already waits for a
	// non-classed match.
	RegisterAlreadyNonClassed
	// RegisterAlreadyClassed: the player already waits for a classed match.
	RegisterAlreadyClassed
	// RegisterInMatch: the player competes in a running match.
	RegisterInMatch
	// RegisterNoPoints: the player's record holds no points.
	RegisterNoPoints
)

// UnregisterResult is the answer to a request to leave the waiting list.
type UnregisterResult int

const (
	// Unregistered: the player left the waiting list.
	Unregistered UnregisterResult = iota
	// UnregisterNotInProgress: no competition window is open.
	UnregisterNotInProgress
	// UnregisterNotNoble: only nobles compete.
	UnregisterNotNoble
	// UnregisterNotRegistered: the player waits for no match.
	UnregisterNotRegistered
	// UnregisterInMatch: the player competes in a running match; nothing
	// is said.
	UnregisterInMatch
)

// openWindowMillis is how long a competition window must still run for a
// registration to be taken.
const openWindowMillis = 600000

// Register puts a onto the waiting list of kind: the one of its base class
// for Classed, the shared one for NonClassed. The window must be open and
// run for at least ten more minutes; then a must be a noble on its base
// class, holding no cursed weapon, not overweight, on no waiting list and
// in no match. A noble without a record for the running cycle is given one
// with the starting points, which it keeps even when it is then refused for
// having no points.
func (o *Olympiad) Register(a Applicant, kind GameType) RegisterResult {
	now := o.queue.Now().UnixMilli()
	o.mu.Lock()
	defer o.mu.Unlock()
	switch {
	case o.period != Competition:
		return RegisterNotInProgress
	case o.periodEnd-now < openWindowMillis:
		return RegisterClosing
	case !a.Noble:
		return RegisterNotNoble
	case a.SubclassActive:
		return RegisterSubclass
	case a.CursedWeaponID != 0:
		return RegisterCursedWeapon
	case a.Overweight:
		return RegisterOverweight
	}
	if r, ok := o.registeredLocked(a.ObjectID); ok {
		return r
	}
	if o.inMatchLocked(a.ObjectID) {
		return RegisterInMatch
	}
	n, ok := o.nobles[a.ObjectID]
	if !ok {
		n = Noble{ClassID: a.BaseClass, Name: a.Name, Points: o.cfg.StartPoints}
		o.nobles[a.ObjectID] = n
	}
	if n.Points <= 0 {
		return RegisterNoPoints
	}
	if kind == Classed {
		o.classed[a.BaseClass] = append(o.classed[a.BaseClass], a.ObjectID)
	} else {
		o.nonClassed = append(o.nonClassed, a.ObjectID)
	}
	return Registered
}

// registeredLocked reports which waiting list objectID is on, whatever
// class that list is kept under, as the refusal a second registration gets.
// A player is on at most one list: registering refuses a second one, and a
// base class that moves leaves the list (ChangeClass, #5116).
func (o *Olympiad) registeredLocked(objectID int32) (RegisterResult, bool) {
	if slices.Contains(o.nonClassed, objectID) {
		return RegisterAlreadyNonClassed, true
	}
	for _, list := range o.classed {
		if slices.Contains(list, objectID) {
			return RegisterAlreadyClassed, true
		}
	}
	return 0, false
}

// inMatchLocked reports whether objectID competes in a stadium's match.
func (o *Olympiad) inMatchLocked(objectID int32) bool {
	return o.games != nil && o.games.inMatch(objectID)
}

// Unregister takes the player objectID off the waiting list it is on. The
// window must be open and the player a noble on a waiting list and in no
// match.
func (o *Olympiad) Unregister(objectID int32, noble bool) UnregisterResult {
	o.mu.Lock()
	defer o.mu.Unlock()
	switch {
	case o.period != Competition:
		return UnregisterNotInProgress
	case !noble:
		return UnregisterNotNoble
	}
	if _, ok := o.registeredLocked(objectID); !ok {
		return UnregisterNotRegistered
	}
	if o.inMatchLocked(objectID) {
		return UnregisterInMatch
	}
	o.removeLocked(objectID)
	return Unregistered
}

// IsRegistered reports whether the player objectID is on a waiting list.
func (o *Olympiad) IsRegistered(objectID int32) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	_, ok := o.registeredLocked(objectID)
	return ok
}

// IsRegisteredInComp reports whether the player objectID is on a waiting
// list or competes in a running match.
func (o *Olympiad) IsRegisteredInComp(objectID int32) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if _, ok := o.registeredLocked(objectID); ok {
		return true
	}
	return o.period == Competition && o.inMatchLocked(objectID)
}

// RemoveDisconnectedCompetitor records, as the player objectID leaves the
// world or is jailed, that it left the match of stadium gameID once that
// match brought its competitors in, then takes it off the waiting list it
// is on.
func (o *Olympiad) RemoveDisconnectedCompetitor(objectID int32, gameID int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if s, ok := o.Stadium(gameID); ok && s.GameStarted() {
		if g := s.Game(); g != nil {
			g.Disconnect(objectID)
		}
	}
	o.removeLocked(objectID)
}

// ChangeClass follows the player objectID's base class moving to
// baseClass: the player leaves the waiting list it is on, whichever class
// that list is kept under, and its record for the running cycle, if it has
// one, counts for baseClass from now on, the record's row saved at once so
// the hero election and the class ranking read the new class. It reports
// whether the player left a waiting list. A player competing in a match is
// on no list; its match goes on. Diverges, owner-approved, from keeping the
// registration and the record under the class held when registering
// (#5116).
func (o *Olympiad) ChangeClass(objectID int32, baseClass int) bool {
	o.order.Lock()
	defer o.order.Unlock()
	o.mu.Lock()
	left := o.removeLocked(objectID)
	n, ok := o.nobles[objectID]
	moved := ok && n.ClassID != baseClass
	if moved {
		n.ClassID = baseClass
		o.nobles[objectID] = n
	}
	o.mu.Unlock()
	if moved {
		saved := map[int32]Noble{objectID: n}
		o.write("save noble class", func(ctx context.Context, st Store) error { return st.SaveNobles(ctx, saved) })
	}
	return left
}

// removeLocked takes objectID off the waiting list it is on and reports
// whether it was on one. A class keeps its (possibly empty) list.
func (o *Olympiad) removeLocked(objectID int32) bool {
	if i := slices.Index(o.nonClassed, objectID); i >= 0 {
		o.nonClassed = slices.Delete(o.nonClassed, i, i+1)
		return true
	}
	for class, list := range o.classed {
		if i := slices.Index(list, objectID); i >= 0 {
			o.classed[class] = slices.Delete(list, i, i+1)
			return true
		}
	}
	return false
}

// WaitingList returns the sizes the Olympiad manager shows: classed is the
// number of classes anyone registered for since the lists were last
// cleared, whether or not they still hold a registration, and nonClassed
// the registrations for non-classed matches.
func (o *Olympiad) WaitingList() (classed, nonClassed int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.classed), len(o.nonClassed)
}

// Points returns objectID's points for the running cycle, 0 without a
// record.
func (o *Olympiad) Points(objectID int32) int {
	n, _ := o.Noble(objectID)
	return n.Points
}

// The points a noble trades for Noblesse Gate Passes: at most
// maxPassPoints count, and fewer than minPassPoints count as none.
const (
	maxPassPoints = 1000
	minPassPoints = 50
)

// Passes trades objectID's points for Noblesse Gate Passes during the
// validation period after an Olympiad's end, once a cycle: its points, at
// most maxPassPoints and none below minPassPoints, plus HeroPoints for a hero (hero set), times GPPerPoint. The
// record is then marked rewarded with no points, whatever it paid, and
// stored before Passes returns, so a second claim pays nothing even across
// a restart. Without a record, outside the validation period or once
// rewarded it pays 0 and changes nothing.
//
// The claim's row lands before Passes returns what to pay, so the passes a
// caller creates on it, written later by the item persistence, can never
// reach the database ahead of it (#3454): a crash in between loses the
// passes, never leaves them claimable again. A claim whose row did not
// land by the end of ctx pays nothing and is put back unclaimed, with the
// error, and is not tried again: a claim held like the other writes would
// store the record as rewarded with nothing paid. Should the row land after
// all, the noble's next claim pays it. While an older write is held the claim
// waits behind it, so the older record never lands over a paid claim.
func (o *Olympiad) Passes(ctx context.Context, objectID int32, hero bool) (int, error) {
	o.order.Lock()
	o.mu.Lock()
	n, ok := o.nobles[objectID]
	if o.period != Validation || !ok || n.Rewarded {
		o.mu.Unlock()
		o.order.Unlock()
		return 0, nil
	}
	points := min(maxPassPoints, n.Points)
	if points < minPassPoints {
		points = 0
	}
	if hero {
		points += o.cfg.HeroPoints
	}
	claimed := n
	claimed.Rewarded, claimed.Points = true, 0
	o.nobles[objectID] = claimed
	o.mu.Unlock()
	saved := map[int32]Noble{objectID: claimed}
	landed := o.writeLanded(ctx, "save noblesse pass claim", func(ctx context.Context, st Store) error { return st.SaveNobles(ctx, saved) })
	o.order.Unlock()

	if err := awaitLanded(ctx, landed); err != nil {
		o.order.Lock()
		o.mu.Lock()
		if cur, ok := o.nobles[objectID]; ok && cur == claimed {
			o.nobles[objectID] = n
		}
		o.mu.Unlock()
		o.order.Unlock()
		return 0, err
	}
	return points * o.cfg.GPPerPoint, nil
}

// ClassLeaders returns the names of the month's best ten of classID with at
// least MinMatches matches, by points, then matches, then wins, read from
// the month's standings.
func (o *Olympiad) ClassLeaders(ctx context.Context, classID int) ([]string, error) {
	return o.store.ClassLeaders(ctx, classID, o.cfg.MinMatches)
}
