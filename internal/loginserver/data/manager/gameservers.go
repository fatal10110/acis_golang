package manager

import (
	"bytes"
	"cmp"
	"net"
	"slices"
	"sync"

	"github.com/fatal10110/acis_golang/internal/link"
)

// ServerEntry is a game server's registration state: its auth key, whether
// it currently holds a live link connection, and the status it last
// reported.
type ServerEntry struct {
	ID         int
	HexID      []byte
	Authed     bool
	Host       string
	ConnIP     net.IP
	Port       uint16
	MaxPlayers int32
	Status     link.ServerType
	ShowClock  bool
	Brackets   bool
	TestServer bool
	Pvp        bool
	AgeLimit   int32
}

// ServerRegistry tracks every game server known to this login server —
// seeded from the database at boot, updated as game servers connect over
// the link — plus the accounts each currently reports online and the
// server each account was last admitted to with valid session keys.
//
// mu guards servers, online and admitted.
type ServerRegistry struct {
	mu       sync.RWMutex
	servers  map[int]ServerEntry
	online   map[int]map[string]struct{}
	admitted map[string]int
}

// NewServerRegistry returns an empty ServerRegistry.
func NewServerRegistry() *ServerRegistry {
	return &ServerRegistry{
		servers:  make(map[int]ServerEntry),
		online:   make(map[int]map[string]struct{}),
		admitted: make(map[string]int),
	}
}

// Load seeds the registry with previously-registered servers (id -> hex
// auth key), as read from the database at boot. Entries start offline.
func (r *ServerRegistry) Load(known map[int][]byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, hexID := range known {
		r.servers[id] = ServerEntry{ID: id, HexID: hexID, Status: link.ServerTypeDown}
	}
}

// Get returns a snapshot of the entry at id.
func (r *ServerRegistry) Get(id int) (ServerEntry, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.servers[id]
	return e, ok
}

// All returns a snapshot of every registered server in ascending id order,
// the order the client's server list shows them in.
func (r *ServerRegistry) All() []ServerEntry {
	r.mu.RLock()
	out := make([]ServerEntry, 0, len(r.servers))
	for _, e := range r.servers {
		out = append(out, e)
	}
	r.mu.RUnlock()
	slices.SortFunc(out, func(a, b ServerEntry) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// Register creates an offline entry at id with hexID, failing if id is
// already registered.
func (r *ServerRegistry) Register(id int, hexID []byte) (ServerEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.servers[id]; exists {
		return ServerEntry{}, false
	}
	e := ServerEntry{ID: id, HexID: hexID, Status: link.ServerTypeDown}
	r.servers[id] = e
	return e, true
}

// RegisterFirst creates an offline entry with hexID at the first id in
// candidateIDs not already registered, failing if none is free.
func (r *ServerRegistry) RegisterFirst(candidateIDs []int, hexID []byte) (ServerEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range candidateIDs {
		if _, exists := r.servers[id]; !exists {
			e := ServerEntry{ID: id, HexID: hexID, Status: link.ServerTypeDown}
			r.servers[id] = e
			return e, true
		}
	}
	return ServerEntry{}, false
}

// Unregister removes the offline entry at id if it still carries hexID, so
// a registration that could not be stored leaves no entry behind. An entry
// another connection has authed in the meantime is kept.
func (r *ServerRegistry) Unregister(id int, hexID []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e, ok := r.servers[id]; ok && !e.Authed && bytes.Equal(e.HexID, hexID) {
		delete(r.servers, id)
	}
}

// MarkOnline marks the entry at id authed with the given connection
// details, failing if id is not registered. connIP records the IP the game
// server connected from, so local clients can be pointed at it directly.
func (r *ServerRegistry) MarkOnline(id int, host string, connIP net.IP, port uint16, maxPlayers int32) (ServerEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.servers[id]
	if !ok || e.Authed {
		return ServerEntry{}, false
	}
	e.Authed = true
	e.Host = host
	e.ConnIP = connIP
	e.Port = port
	e.MaxPlayers = maxPlayers
	r.servers[id] = e
	return e, true
}

// MarkOffline marks the entry at id as disconnected and clears its online
// account set and its admissions, e.g. once its link connection drops.
func (r *ServerRegistry) MarkOffline(id int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.servers[id]
	if !ok {
		return
	}
	e.Authed = false
	e.Port = 0
	e.Status = link.ServerTypeDown
	r.servers[id] = e
	delete(r.online, id)
	for account, admittedOn := range r.admitted {
		if admittedOn == id {
			delete(r.admitted, account)
		}
	}
}

// ApplyStatus applies the attributes status carries (nil fields left
// unchanged) to the entry at id, failing if id is not registered.
func (r *ServerRegistry) ApplyStatus(id int, status link.ServerStatus) (ServerEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.servers[id]
	if !ok {
		return ServerEntry{}, false
	}
	if status.Status != nil {
		e.Status = *status.Status
	}
	if status.ShowClock != nil {
		e.ShowClock = *status.ShowClock
	}
	if status.ShowBrackets != nil {
		e.Brackets = *status.ShowBrackets
	}
	if status.AgeLimit != nil {
		e.AgeLimit = *status.AgeLimit
	}
	if status.TestServer != nil {
		e.TestServer = *status.TestServer
	}
	if status.Pvp != nil {
		e.Pvp = *status.Pvp
	}
	if status.MaxPlayers != nil {
		e.MaxPlayers = *status.MaxPlayers
	}
	r.servers[id] = e
	return e, true
}

// AddOnlineAccount records account as online on server id.
func (r *ServerRegistry) AddOnlineAccount(id int, account string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	set, ok := r.online[id]
	if !ok {
		set = make(map[string]struct{})
		r.online[id] = set
	}
	set[account] = struct{}{}
}

// RemoveOnlineAccount removes account from server id's online set and
// drops its admission when server id holds it.
func (r *ServerRegistry) RemoveOnlineAccount(id int, account string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.online[id], account)
	if r.admitted[account] == id {
		delete(r.admitted, account)
	}
}

// AdmitAccount records that server id admitted account with session keys
// this login server issued for it, replacing any earlier admission.
func (r *ServerRegistry) AdmitAccount(id int, account string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.admitted[account] = id
}

// AdmittedOn reports whether account's latest admission is held by server id.
// Unlike the online roster, which a linked server fills with any name it
// reports, an admission needs session keys the client got for that server.
func (r *ServerRegistry) AdmittedOn(id int, account string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	admittedOn, ok := r.admitted[account]
	return ok && admittedOn == id
}

// HeldElsewhere reports whether a server other than id holds account: it
// has the account's latest admission, or it is linked and reports the
// account online.
func (r *ServerRegistry) HeldElsewhere(id int, account string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if admittedOn, ok := r.admitted[account]; ok && admittedOn != id {
		return true
	}
	for other, e := range r.servers {
		if other == id || !e.Authed {
			continue
		}
		if _, online := r.online[other][account]; online {
			return true
		}
	}
	return false
}

// OnlineAccountCount returns how many accounts server id currently reports
// online.
func (r *ServerRegistry) OnlineAccountCount(id int) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.online[id])
}

// AccountServerID returns the id of the linked game server that currently
// reports account online, scanning every authed server's roster. It reports
// false when no linked server holds the account.
func (r *ServerRegistry) AccountServerID(account string) (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for id, e := range r.servers {
		if !e.Authed {
			continue
		}
		if _, online := r.online[id][account]; online {
			return id, true
		}
	}
	return 0, false
}
