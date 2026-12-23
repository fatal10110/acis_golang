package sevensigns

import (
	"context"
	"errors"
	"testing"
	"time"
)

// bystanders is every collaborator of the period changes, doing nothing.
type bystanders struct{}

func (bystanders) CompetitionBegun()                { /* no festival */ }
func (bystanders) CompetitionEnded(then func())     { then() }
func (bystanders) CycleBegun(_ int, then func())    { then() }
func (bystanders) SaveStatus(context.Context) error { return nil }
func (bystanders) GiveStrifeSkills(then func())     { then() }
func (bystanders) RemoveStrifeSkills(then func())   { then() }
func (bystanders) ExpelFromDungeons(then func())    { then() }
func (bystanders) ResetCertificates()               { /* no castle */ }
func (bystanders) ValidateTaxes(int)                { /* no castle */ }
func (bystanders) SevenSignsChanged()               { /* no NPC group */ }

// wire wires s with c, bystanders standing in for what c leaves out.
func wire(t *testing.T, s *State, c Collaborators) {
	t.Helper()
	if c.Festival == nil {
		c.Festival = bystanders{}
	}
	if c.Online == nil {
		c.Online = bystanders{}
	}
	if c.Castles == nil {
		c.Castles = bystanders{}
	}
	if c.Spawns == nil {
		c.Spawns = bystanders{}
	}
	if err := s.Wire(c); err != nil {
		t.Fatal(err)
	}
}

// loadCounter counts the loads of a store.
type loadCounter struct {
	*recordingStore
	loads int
}

func (s *loadCounter) LoadPlayers(ctx context.Context) ([]PlayerRow, error) {
	s.loads++
	return s.recordingStore.LoadPlayers(ctx)
}

func (s *loadCounter) LoadStatus(ctx context.Context) (StatusRow, bool, error) {
	s.loads++
	return s.recordingStore.LoadStatus(ctx)
}

// A state is wired once, with every collaborator, before it is restored: a
// restore or a save without them fails, touching no row.
func TestWireIsRequiredOnceAndComplete(t *testing.T) {
	ctx := context.Background()
	h := newStateHarness(t, at(2026, time.August, 26, 12, 0, time.UTC))
	store := &loadCounter{recordingStore: h.store}
	s := NewState(store, nil, h.state.log, func() time.Time { return h.current }, nil, nil, func(time.Duration, func()) Timer { return nil })

	unwired := func(when string) {
		t.Helper()
		for name, run := range map[string]func(context.Context) error{"Restore": s.Restore, "Save": s.Save, "SaveStatus": s.SaveStatus} {
			if err := run(ctx); !errors.Is(err, errNotWired) {
				t.Fatalf("%s %s = %v, want %v", name, when, err, errNotWired)
			}
		}
		if store.loads != 0 || len(h.store.saves) != 0 {
			t.Fatalf("%s: %d loads and %d status saves, want none", when, store.loads, len(h.store.saves))
		}
	}
	unwired("before Wire")

	all := Collaborators{Festival: bystanders{}, Online: bystanders{}, Castles: bystanders{}, Spawns: bystanders{}}
	for name, leaveOut := range map[string]func(*Collaborators){
		"festival": func(c *Collaborators) { c.Festival = nil },
		"online":   func(c *Collaborators) { c.Online = nil },
		"castles":  func(c *Collaborators) { c.Castles = nil },
		"spawns":   func(c *Collaborators) { c.Spawns = nil },
	} {
		c := all
		leaveOut(&c)
		if err := s.Wire(c); err == nil {
			t.Fatalf("Wire without %s succeeded", name)
		}
		unwired("after Wire without " + name)
	}

	if err := s.Wire(all); err != nil {
		t.Fatal(err)
	}
	if err := s.Wire(all); err == nil {
		t.Fatal("a second Wire succeeded")
	}
	if err := s.Restore(ctx); err != nil || store.loads != 2 {
		t.Fatalf("Restore = %v after %d loads, want both loads", err, store.loads)
	}
}
