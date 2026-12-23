package sevensigns

import "errors"

// Collaborators is what the period changes act on beyond the state itself.
// Every one is required.
type Collaborators struct {
	Festival Festival
	Online   Online
	Castles  Castles
	Spawns   Spawns
}

var errNotWired = errors.New("seven signs: not wired")

// Wire hands the state what its period changes act on. It must be called
// once, before Restore, which refuses a state without its collaborators.
// They come after construction because the festival and the players online
// are themselves built over the state.
func (s *State) Wire(c Collaborators) error {
	switch {
	case c.Festival == nil:
		return errors.New("seven signs: no festival to wire")
	case c.Online == nil:
		return errors.New("seven signs: no players online to wire")
	case c.Castles == nil:
		return errors.New("seven signs: no castles to wire")
	case c.Spawns == nil:
		return errors.New("seven signs: no spawns to wire")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.wired != nil {
		return errors.New("seven signs: already wired")
	}
	s.wired = &c
	return nil
}

// collaborators returns what Wire handed over.
func (s *State) collaborators() (*Collaborators, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.wired == nil {
		return nil, errNotWired
	}
	return s.wired, nil
}
