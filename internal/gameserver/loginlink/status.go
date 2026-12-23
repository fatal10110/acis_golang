package loginlink

import (
	"sync"

	"github.com/fatal10110/acis_golang/internal/link"
)

// Status is what the game server tells the login server about itself
// beyond its registration: the status it is listed under, whether it is
// reserved for game masters, and its player cap. Every change is pushed to
// the login server at once; a later registration advertises the reserved
// flag and the cap as they then are. Its fields are guarded by mu.
type Status struct {
	send func(link.ServerStatus)

	mu         sync.Mutex
	typ        link.ServerType
	gmOnly     bool
	maxPlayers int32
	serverName string
}

// NewStatus returns the status of a server booted reserved for game
// masters when gmOnly, capped at maxPlayers. send pushes a status change to
// the login server, dropping it while unlinked. The listed status starts
// as Auto even on a reserved server; registering advertises the
// reservation on its own.
func NewStatus(gmOnly bool, maxPlayers int32, send func(link.ServerStatus)) *Status {
	return &Status{send: send, typ: link.ServerTypeAuto, gmOnly: gmOnly, maxPlayers: maxPlayers}
}

// Type is the status the server last listed itself under.
func (s *Status) Type() link.ServerType {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.typ
}

// SetType lists the server under t.
func (s *Status) SetType(t link.ServerType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setType(t)
}

func (s *Status) setType(t link.ServerType) {
	s.send(link.ServerStatus{Status: &t})
	s.typ = t
}

// GMOnly reports whether the server is reserved for game masters.
func (s *Status) GMOnly() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gmOnly
}

// SetGMOnly reserves the server for game masters, or opens it to everyone,
// and lists it so.
func (s *Status) SetGMOnly(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if on {
		s.setType(link.ServerTypeGMOnly)
	} else {
		s.setType(link.ServerTypeAuto)
	}
	s.gmOnly = on
}

// MaxPlayers is the server's advertised player cap.
func (s *Status) MaxPlayers() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.maxPlayers
}

// SetMaxPlayers advertises n as the server's player cap.
func (s *Status) SetMaxPlayers(n int32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.send(link.ServerStatus{MaxPlayers: &n})
	s.maxPlayers = n
}

// ServerName is the name the login server last registered the server
// under, empty before the first registration.
func (s *Status) ServerName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.serverName
}

// Registered records the name the login server registered the server
// under.
func (s *Status) Registered(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.serverName = name
}

// Auth returns base advertising the current player cap and reservation, as
// a new registration does. The listed status a registration sends is the
// reservation's, not Type: a server listed down before it lost its link is
// listed open again once it registers anew.
func (s *Status) Auth(base Auth) Auth {
	s.mu.Lock()
	defer s.mu.Unlock()
	base.MaxPlayers = s.maxPlayers
	t := link.ServerTypeAuto
	if s.gmOnly {
		t = link.ServerTypeGMOnly
	}
	base.InitialStatus.Status = &t
	return base
}
