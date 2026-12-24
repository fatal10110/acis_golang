// Package access changes the access level a player plays under: the rights,
// looks and game-master listing that follow it, the window a game master gives
// its level up for, and what is stored.
package access

import (
	"math"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// Rights is the access level one player plays under. The player's queue writes
// it; Level and Rank may be read from any goroutine.
type Rights struct {
	level atomic.Pointer[admin.AccessLevel]
	// rank is the access level the access hierarchy ranks the player by.
	rank atomic.Pointer[int]
	// window is the open window the player gave its level up for, nil for
	// none; read and written on the player's queue only.
	window *window
}

// window is the access level given back when a window ends, and the timer that
// ends it.
type window struct {
	level int
	timer *sim.Timer
}

// Level is the access level played under.
func (r *Rights) Level() admin.AccessLevel {
	if a := r.level.Load(); a != nil {
		return *a
	}
	return admin.AccessLevel{}
}

// Rank is the access level the access hierarchy ranks the player by: the level
// it plays under, or the one an open window gives back, so dropping to the user
// level for a while opens the player to no lower game master.
func (r *Rights) Rank() int {
	if rank := r.rank.Load(); rank != nil {
		return *rank
	}
	return r.Level().Level
}

// Grant makes level the access level played under and ranked by.
func (r *Rights) Grant(level admin.AccessLevel) { r.publish(level, level.Level) }

func (r *Rights) publish(level admin.AccessLevel, rank int) {
	r.rank.Store(&rank)
	r.level.Store(&level)
}

// closeWindow ends the open window, if there is one, without its restore.
func (r *Rights) closeWindow() {
	if r.window == nil {
		return
	}
	if r.window.timer != nil {
		r.window.timer.Stop()
	}
	r.window = nil
}

// Player is a player in the world as an access-level change acts on it. It is
// the player's identity in the game-master list too.
type Player interface {
	event.Sink
	admin.GM
	ObjectID() int32
	Queue() *sim.Queue
	// AccessRights is the player's own Rights.
	AccessRights() *Rights
	Title() string
	SetTitle(title string)
	SetColors(name, title int32)
	SetCanGiveDamage(v bool)
	SetSeesInvisible(v bool)
}

// Service changes access levels. Table holds the levels, GMs the online game
// masters; a nil Store keeps the changes in memory only. Every method that
// takes a Player runs on that player's queue, but StoreLeaving.
type Service struct {
	Table *admin.Data
	GMs   *admin.GMList
	Store Store
	Rows  Rows
	Log   zerolog.Logger
}

// Outcome is what an access-level change does to the session of its player.
type Outcome uint8

const (
	// Stays leaves the player in the world.
	Stays Outcome = iota
	// Banned bars the player from the game: it is disconnected.
	Banned
	// LostGM took a game master's status away: the player is disconnected, so
	// that its next session starts without the hiding, invulnerability,
	// movement modes and speed the game master had on (#5122).
	LostGM
)

// Set moves p to the access level level reads as and reports what becomes of
// its session. The damage permission, title, colors and game-master list
// follow, then p and its observers are shown the change
// (event.CharacterInfoChanged). The level and title reach the character row
// with p's next save.
//
// Any change ends a window still open, so its restore never undoes a later
// change (#5123).
func (s *Service) Set(p Player, level int) Outcome {
	rights := p.AccessRights()
	wasGM := rights.Level().IsGM
	s.set(p, level, nil)
	switch {
	case level < 0:
		return Banned
	case wasGM && !rights.Level().IsGM:
		return LostGM
	}
	return Stays
}

// set is Set ranking p at *rank rather than at the level it gives, when rank is
// not nil.
func (s *Service) set(p Player, level int, rank *int) {
	rights := p.AccessRights()
	rights.closeWindow()
	access := s.resolve(p, level)
	ranked := access.Level
	if rank != nil {
		ranked = *rank
	}
	rights.publish(access, ranked)
	p.SetCanGiveDamage(access.GiveDamage)
	p.SetSeesInvisible(access.IsGM)
	show(p, level, access)
	if access.IsGM {
		// A GM already listed keeps its hidden state.
		if !s.GMs.Contains(p) {
			s.GMs.Add(p, false)
		}
	} else {
		s.GMs.Remove(p)
	}
	p.Emit(event.CharacterInfoChanged{})
}

// StandDown drops p to the user level and returns the level it had, for
// RestoreAfter to give back. The access hierarchy keeps ranking p at that level
// (parity exception #5155).
func (s *Service) StandDown(p Player) (previous int) {
	previous = p.AccessRights().Level().Level
	s.set(p, 0, &previous)
	return previous
}

// RestoreAfter opens a window that gives p level back once minutes have passed,
// which event.AccessRestored reports. Any other access-level change in the
// window wins over it, and p leaving in the window is stored at level
// (LeaveState), as p's queue closes and drops the timer (#5123).
func (s *Service) RestoreAfter(p Player, level int, minutes int32) {
	delay := time.Duration(math.MaxInt64)
	if int64(minutes) < int64(delay/time.Minute) {
		delay = time.Duration(minutes) * time.Minute
	}
	rights := p.AccessRights()
	open := &window{level: level}
	rights.window = open
	timer := p.Queue().After(delay, func() {
		if rights.window != open {
			return
		}
		rights.window = nil
		s.Set(p, level)
		p.Emit(event.AccessRestored{})
	})
	if rights.window == open {
		open.timer = timer
	}
}

// LeaveState gives st, the logout save of p leaving inside a window, the access
// level and title the window would have given back, so the character never stays
// at the user level (#5123).
func (s *Service) LeaveState(p Player, st *player.SaveState) {
	rights := p.AccessRights()
	open := rights.window
	if open == nil {
		return
	}
	rights.closeWindow()
	access := s.resolve(p, open.level)
	st.AccessLevel = access.Level
	if open.level > 0 {
		st.Title = player.CutTitle(access.Name)
	}
}

// Restore gives c, a character just read from its row, the title and colors its
// stored access level shows.
func (s *Service) Restore(c *player.Character) {
	show(c, c.AccessLevel, s.resolve(c, c.AccessLevel))
}

// resolve returns the access level the character c plays under once given
// level, logging a level the table does not define, which reads as the user
// level, and the master level.
func (s *Service) resolve(c admin.GM, level int) admin.AccessLevel {
	return s.Table.Grant(level, c.CharacterName(), s.Log)
}

// show gives c what playing under access at level shows: a level above 0 takes
// the access level's name as title, even a level the table does not define and
// so reads as the user level, and the access level colors the name and title.
func show(c interface {
	SetTitle(title string)
	SetColors(name, title int32)
}, level int, access admin.AccessLevel,
) {
	if level > 0 {
		c.SetTitle(player.CutTitle(access.Name))
	}
	c.SetColors(access.Colors())
}
