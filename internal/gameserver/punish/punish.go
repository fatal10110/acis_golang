// Package punish runs the chat bans and jail terms players serve: it applies
// and lifts them, ends a timed one when its time is up, keeps the time left
// across sessions and stores them.
package punish

import (
	"context"
	"math"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/restartpoint"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// releasePoint is where a player leaving jail is sent: Floran village.
var releasePoint = location.Location{X: 17836, Y: 170178, Z: -3507}

// Scatter radii of the jail teleports: a jail entry lands on the exact
// point, a release or a return to jail anywhere within 20.
const (
	entryRadius   = 0
	returnRadius  = 20
	releaseRadius = 20
)

// Store stores a character's chat ban or jail term.
type Store interface {
	SetPunishment(ctx context.Context, objectID int32, level int, timer int64) error
	SetPunishmentAt(ctx context.Context, objectID int32, level int, timer int64, at location.Location) error
	ReplacePunishment(ctx context.Context, objectID int32, expected, level int, timer int64) (int, error)
}

// Rows queues edits of characters' stored rows.
type Rows interface {
	// Edit queues write, an edit of objectID's row named what in the log,
	// behind the saves and edits of it already queued. A write that fails is
	// run again until it lands.
	Edit(objectID int32, what string, write func(context.Context) error)
}

// Olympiad is the Olympiad as a jailed player leaves it.
type Olympiad interface {
	IsRegisteredInComp(objectID int32) bool
	RemoveDisconnectedCompetitor(objectID int32, gameID int)
}

// Player is a player in the world as its punishment acts on it.
type Player interface {
	event.Sink
	ObjectID() int32
	Queue() *sim.Queue
	Punishment() (player.Punishment, int64)
	SetPunishment(kind player.Punishment, minutes int32) player.PunishmentChange
	ReplacePunishment(expected, kind player.Punishment, minutes int32) player.PunishmentChange
	SetPunishmentTimer(ms int64)
	// PunishmentTerm is the player's own Term.
	PunishmentTerm() *Term
	// InJail reports whether the player stands in a jail.
	InJail() bool
	SetIn7sDungeon(in bool)
	OlympiadGameID() int
}

// Term is the running timer of the punishment one player serves. The zero
// value runs none; the player's queue owns it.
type Term struct {
	timer    *sim.Timer
	deadline time.Time
}

// Service applies, ends and stores punishments. A nil Store keeps them in
// memory only; a nil Olympiad holds no competitor. Every method that takes a
// Player runs on that player's queue, but StoreLeaving.
//
// Each part of a change the client is shown is reported to the player as an
// event, in the order the client gets them, and the row is stored last.
type Service struct {
	Store    Store
	Rows     Rows
	Olympiad Olympiad
}

// Punish applies kind to p for minutes, without end when minutes is not
// positive, and stores the result. PunishNone lifts a chat ban or a jail term.
func (s *Service) Punish(p Player, kind player.Punishment, minutes int32) {
	s.apply(p, p.SetPunishment(kind, minutes), minutes)
	s.store(p)
}

// PunishIf is Punish applied only while p serves expected, checked and changed
// in one step (#5129). It reports what changed; nothing is told, moved or
// stored when nothing did.
func (s *Service) PunishIf(p Player, expected, kind player.Punishment, minutes int32) player.PunishmentChange {
	change := p.ReplacePunishment(expected, kind, minutes)
	if change != player.PunishmentKept {
		s.apply(p, change, minutes)
		s.store(p)
	}
	return change
}

// apply runs the steps of change on p; minutes is the term of a punishment
// change started.
func (s *Service) apply(p Player, change player.PunishmentChange, minutes int32) {
	switch change {
	case player.ChatBanLifted:
		stop(p, true)
		p.Emit(event.ChatBanLifted{})
	case player.JailLifted:
		p.Emit(event.JailLeft{})
		stop(p, true)
		release(p)
	case player.ChatBanStarted:
		stop(p, false)
		if minutes > 0 {
			s.arm(p)
		}
		p.Emit(event.ChatBanStarted{Minutes: minutes})
	case player.JailStarted:
		stop(p, false)
		if minutes > 0 {
			s.arm(p)
			p.Emit(event.JailTermStarted{Minutes: minutes})
		}
		if s.Olympiad != nil && s.Olympiad.IsRegisteredInComp(p.ObjectID()) {
			s.Olympiad.RemoveDisconnectedCompetitor(p.ObjectID(), p.OlympiadGameID())
		}
		p.Emit(event.JailEntered{})
		p.SetIn7sDungeon(false)
		// An observer stops watching where it stands first, so that
		// nothing of its watch can take it back out of the jail.
		p.Emit(event.ObservationInterrupted{})
		p.Emit(event.JailMoveRequested{Dest: restartpoint.JailPoint, Radius: entryRadius})
	}
}

// Resume resumes, as p enters the world, the punishment it serves: a timed one
// restarts its timer, with a reminder of the minutes left, and a jailed player
// found outside the jail is taken back. A player found in the jail without a
// jail term, as a jail cleared without moving the character leaves it, is
// released instead (#5128).
func (s *Service) Resume(p Player) {
	kind, timer := p.Punishment()
	if kind != player.PunishNone && timer > 0 {
		s.arm(p)
		p.Emit(event.PunishmentResumed{Punishment: kind.Description(), MinutesLeft: player.PunishmentMinutesLeft(timer)})
	}
	switch {
	case kind == player.PunishJail && !p.InJail():
		p.Emit(event.JailMoveRequested{Dest: restartpoint.JailPoint, Radius: returnRadius})
	case kind != player.PunishJail && p.InJail():
		release(p)
	}
}

// Leave stops p's running timer as p leaves the world and stores the time it
// had left, for the next login to resume: the character save does not carry
// it.
func (s *Service) Leave(p Player) {
	if p.PunishmentTerm().timer == nil {
		return
	}
	stop(p, true)
	s.store(p)
}

// release asks to send p out of the jail.
func release(p Player) {
	p.Emit(event.JailMoveRequested{Dest: releasePoint, Radius: releaseRadius, Release: true})
}

// MoveDue reports whether an event.JailMoveRequested held until p's own
// teleport landed is still to be made: a release, unless p is jailed again or
// out of the jail by then; a move into jail, unless p was released or landed in
// a jail.
func MoveDue(p Player, release bool) bool {
	kind, _ := p.Punishment()
	jailed := kind == player.PunishJail
	return jailed != release && p.InJail() == release
}

// arm lifts p's punishment once its timer has run, counted from now.
func (s *Service) arm(p Player) {
	q, term := p.Queue(), p.PunishmentTerm()
	sim.AssertOwner(q)
	_, timer := p.Punishment()
	delay := time.Duration(math.MaxInt64)
	if timer < int64(delay/time.Millisecond) {
		delay = time.Duration(timer) * time.Millisecond
	}
	term.deadline = q.Now().Add(delay)
	// p's queue closes when it leaves the game, which drops the timer.
	term.timer = q.After(delay, func() { s.Punish(p, player.PunishNone, 0) })
}

// stop cancels p's punishment timer, if one runs; with save, the time that was
// left becomes the punishment's.
func stop(p Player, save bool) {
	q, term := p.Queue(), p.PunishmentTerm()
	sim.AssertOwner(q)
	if term.timer == nil {
		return
	}
	if save {
		p.SetPunishmentTimer(max(0, term.deadline.Sub(q.Now()).Milliseconds()))
	}
	term.timer.Stop()
	term.timer = nil
}
