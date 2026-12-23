package siege

import "github.com/fatal10110/acis_golang/internal/gameserver/clan"

// MinClanLevel is the clan level a clan needs to register on a siege, which
// is also the level from which its leader holds the siege skills.
func (e *Engine) MinClanLevel() int {
	if e == nil {
		return DefaultConfig().MinClanLevel
	}
	return e.cfg.MinClanLevel
}

// LeadsSiegeClan reports whether the player objectID leads cl and cl has the
// level a clan needs to register on a siege, so the player holds the siege
// skills.
func (e *Engine) LeadsSiegeClan(cl *clan.Clan, objectID int32) bool {
	return cl.IsLeader(objectID) && cl.Level() >= e.MinClanLevel()
}

// Registration reports whether clanID is registered, on any side, on a
// castle's siege and whether the first such siege, in castle order, is in
// progress.
func (e *Engine) Registration(clanID int32) (registered, inProgress bool) {
	if e == nil {
		return false, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.registrationLocked(clanID)
}

// HoldRegistration runs fn with what Registration reports for clanID, every
// siege's registrations held still until fn returns: a clan asking to
// dissolve and the same clan registering cannot both pass (#5145), since
// registering rechecks the dissolution under the same lock
// (canRegisterLocked). fn runs with the engine's lock held and must not
// call back into the sieges.
func (e *Engine) HoldRegistration(clanID int32, fn func(registered, inProgress bool)) {
	if e == nil {
		fn(false, false)
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	fn(e.registrationLocked(clanID))
}

func (e *Engine) registrationLocked(clanID int32) (registered, inProgress bool) {
	for _, s := range e.order {
		if s.sideLocked(clanID) != SideNone {
			return true, s.status == StatusInProgress
		}
	}
	return false, false
}

// Fighting reports whether clanID is registered, on any side, on a siege in
// progress.
func (e *Engine) Fighting(clanID int32) bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, s := range e.order {
		if s.status == StatusInProgress && s.sideLocked(clanID) != SideNone {
			return true
		}
	}
	return false
}

// Opposed reports whether clans a and b stand on opposite sides of a
// castle's siege (Siege.OnOppositeSides).
func (e *Engine) Opposed(a, b int32) bool {
	for _, s := range e.All() {
		if s.OnOppositeSides(a, b) {
			return true
		}
	}
	return false
}

// Unopposed runs join unless clans a and b stand on opposite sides of a
// castle's siege, holding every siege's registrations still until join
// returns, and reports whether it ran: a clan joining an alliance and an
// ally registering on the other side cannot both pass (#5146). join runs
// with the engine's lock held and must not call back into the sieges.
func (e *Engine) Unopposed(a, b int32, join func()) bool {
	if e == nil {
		join()
		return true
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, s := range e.order {
		if s.oppositeLocked(a, b) {
			return false
		}
	}
	join()
	return true
}

// StateOf is the siege state a member of clanID takes as it enters the
// world or joins the clan: the attacker state when the clan attacks a siege
// in progress, the defender state when it owns or defends one, the last
// such siege in castle order deciding, and none otherwise.
func (e *Engine) StateOf(clanID int32) State {
	if e == nil {
		return StateNone
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	state := StateNone
	for _, s := range e.order {
		if s.status != StatusInProgress {
			continue
		}
		switch s.sideLocked(clanID) {
		case SideAttacker:
			state = StateAttacker
		case SideDefender, SideOwner:
			state = StateDefender
		}
	}
	return state
}

// Forget drops clanID's registration from every siege without storing it:
// a destroyed clan, whose rows go with the clan's own.
func (e *Engine) Forget(clanID int32) {
	if e == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, s := range e.order {
		s.removeLocked(clanID)
	}
}
