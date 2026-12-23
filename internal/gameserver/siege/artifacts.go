package siege

import (
	"slices"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// Engrave records that cl engraved the ruler on artifactID, one of the
// besieged castle's placed artifacts: the attackers, then the owner and the
// defenders, are told. Once every artifact of the castle carries cl's
// ruler, all of them are wiped and cl takes the castle, unless it owns one
// already: the notifier is told of it (event.CastleSeized), then the siege
// turns to its new owner (MidVictory). An artifact not placed for the
// castle records nothing and tells no one, nor does an engraving landing
// once the siege is over.
//
// The castle changes hands under the same hold that saw the siege under
// way, so the siege's end decides wholly before the engraving, refusing
// it, or wholly after, with the new owner (#5142).
func (s *Siege) Engrave(cl *clan.Clan, artifactID int32) {
	artifacts := s.castle.ArtifactIDs()
	if cl == nil || !slices.Contains(artifacts, artifactID) {
		return
	}
	taken := false
	s.runLifecycle(func(fx *sim.Effects) {
		if s.status != StatusInProgress {
			return
		}
		if s.engraved == nil {
			s.engraved = map[int32]int32{}
		}
		s.engraved[artifactID] = cl.ID()
		s.tellLocked(fx, Message{ID: MsgClanEngravedRuler, Text: cl.Name()}, SideAttacker, SideDefender)
		if slices.ContainsFunc(artifacts, func(id int32) bool { return s.engraved[id] != cl.ID() }) {
			return
		}
		clear(s.engraved)
		var seized event.CastleSeized
		if seized, taken = s.seize(cl); !taken {
			return
		}
		if n := s.e.notify; n != nil {
			fx.Add(func() { n.Emit(seized) })
		}
	})
	if taken {
		s.MidVictory()
	}
}

// GiveCastle gives the castle to cl whether or not its siege is under way,
// reporting false, nothing changed, when cl already owns one. witness is
// told of it (event.CastleSeized) on the caller's goroutine, so a caller
// running a player's queue can show that player the change ahead of what it
// sends next. A siege under way then turns to its new owner (MidVictory).
func (s *Siege) GiveCastle(cl *clan.Clan, witness event.Sink) bool {
	seized, ok := s.seize(cl)
	if !ok {
		return false
	}
	witness.Emit(seized)
	s.MidVictory()
	return true
}

// seize makes cl the castle's owner and returns the event telling of it,
// false when cl already owns a castle. The castle's locks are taken after
// the engine's, so it may run with the engine's lock held.
func (s *Siege) seize(cl *clan.Clan) (event.CastleSeized, bool) {
	former, ok := s.e.castles.SetOwner(s.castle, cl)
	if !ok {
		return event.CastleSeized{}, false
	}
	seized := event.CastleSeized{ClanID: cl.ID()}
	if former != nil {
		seized.FormerLeaderID = former.LeaderID()
	}
	return seized, true
}

// Tell tells m to the members of the clans on each of sides in turn:
// SideAttacker for the attackers, SideDefender for the owner and the
// defenders.
func (s *Siege) Tell(m Message, sides ...Side) {
	var fx sim.Effects
	s.e.mu.Lock()
	s.tellLocked(&fx, m, sides...)
	s.e.mu.Unlock()
	fx.Run()
}
