package admin

import "sync"

// GM is an online game master as a GMList holds it. Members are told apart
// with ==, so a GM is a comparable value, its player's pointer as a rule.
type GM interface {
	// CharacterName is the name the list shows.
	CharacterName() string
}

// GMList is the roster of online game masters. Each member is listed or
// hidden: a hidden GM is still a member, but only another GM sees it. The
// zero value is an empty list ready to use; mu guards members, which keeps
// registration order.
type GMList struct {
	mu      sync.Mutex
	members []GMEntry
}

// GMEntry is one member of a GMList.
type GMEntry struct {
	Player GM
	Hidden bool
}

// Add makes p a member, hidden or listed. A member already present keeps
// its place and takes the new hidden state.
func (l *GMList) Add(p GM, hidden bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.members {
		if l.members[i].Player == p {
			l.members[i].Hidden = hidden
			return
		}
	}
	l.members = append(l.members, GMEntry{Player: p, Hidden: hidden})
}

// Remove drops p from the list; absent, it does nothing.
func (l *GMList) Remove(p GM) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.members {
		if l.members[i].Player == p {
			l.members = append(l.members[:i], l.members[i+1:]...)
			return
		}
	}
}

// Toggle flips member p between hidden and listed and returns its new
// hidden state. ok is false, and nothing changes, when p is not a member.
func (l *GMList) Toggle(p GM) (hidden, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.members {
		if l.members[i].Player == p {
			l.members[i].Hidden = !l.members[i].Hidden
			return l.members[i].Hidden, true
		}
	}
	return false, false
}

// Contains reports whether p is a member, hidden or not.
func (l *GMList) Contains(p GM) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, m := range l.members {
		if m.Player == p {
			return true
		}
	}
	return false
}

// Entries returns a snapshot of the members, the hidden ones only when
// includeHidden is set.
func (l *GMList) Entries(includeHidden bool) []GMEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]GMEntry, 0, len(l.members))
	for _, m := range l.members {
		if includeHidden || !m.Hidden {
			out = append(out, m)
		}
	}
	return out
}

// Online reports whether any member is online, counting hidden ones only
// when includeHidden is set.
func (l *GMList) Online(includeHidden bool) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, m := range l.members {
		if includeHidden || !m.Hidden {
			return true
		}
	}
	return false
}
