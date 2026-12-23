package clan

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"

// SetEvents has every reputation change reported to sink, as an
// event.ClanReputationChanged. Call it before the service is in use.
//
// The service emits with no clan lock held, on the goroutine that made the
// change, once everything else the operation changes is applied.
func (s *Service) SetEvents(sink event.Sink) { s.events = sink }

// TakeReputation takes points from cl's reputation score and reports the
// change, actorID naming the member whose action took them, or 0. It
// returns false, reporting nothing, when there is no change: a clan below
// level 5 neither gains nor loses reputation.
func (s *Service) TakeReputation(cl *Clan, points int, actorID int32) bool {
	return s.AddReputation(cl, -points, actorID)
}

// AddReputation adds points to cl's reputation score and reports the
// change, actorID naming the member whose action earned them, or 0. It
// returns false, reporting nothing, when there is no change: a clan below
// level 5 neither gains nor loses reputation.
func (s *Service) AddReputation(cl *Clan, points int, actorID int32) bool {
	change, changed := s.AddReputationDeferred(cl, points, actorID)
	if changed {
		s.report(change)
	}
	return changed
}

// TakeReputationDeferred is TakeReputation for a caller that shows the
// change at a later point of its own sequence: nothing is reported, and the
// caller hands the returned change to whatever shows it.
func (s *Service) TakeReputationDeferred(cl *Clan, points int, actorID int32) (event.ClanReputationChanged, bool) {
	return s.AddReputationDeferred(cl, -points, actorID)
}

// AddReputationDeferred is AddReputation for a caller that shows the change
// at a later point of its own sequence: nothing is reported, and the caller
// hands the returned change to whatever shows it.
func (s *Service) AddReputationDeferred(cl *Clan, points int, actorID int32) (event.ClanReputationChanged, bool) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	change, changed := s.addReputationLocked(cl, points)
	change.ActorID = actorID
	return change, changed
}

// report emits change. No clan lock may be held: the sink reads the clan.
func (s *Service) report(change event.ClanReputationChanged) {
	if s.events != nil {
		s.events.Emit(change)
	}
}
