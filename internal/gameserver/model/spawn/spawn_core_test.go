package spawn

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/model/location"
)

// ---- from respawn_test.go ----
func TestCalculateRespawnDelayNoRespawnWhenDelayIsZero(t *testing.T) {
	entry := Entry{RespawnDelay: 0, RespawnRandom: 5 * time.Second}
	if got := CalculateRespawnDelay(entry); got != 0 {
		t.Fatalf("CalculateRespawnDelay() = %v, want 0", got)
	}
}

func TestCalculateRespawnDelayNoRandomReturnsDelay(t *testing.T) {
	entry := Entry{RespawnDelay: 30 * time.Second, RespawnRandom: 0}
	if got := CalculateRespawnDelay(entry); got != 30*time.Second {
		t.Fatalf("CalculateRespawnDelay() = %v, want 30s", got)
	}
}

func TestCalculateRespawnDelayStaysWithinBounds(t *testing.T) {
	entry := Entry{RespawnDelay: 30 * time.Second, RespawnRandom: 10 * time.Second}
	min, max := 20*time.Second, 40*time.Second

	for i := 0; i < 500; i++ {
		got := CalculateRespawnDelay(entry)
		if got < min || got > max {
			t.Fatalf("CalculateRespawnDelay() = %v, want within [%v, %v]", got, min, max)
		}
	}
}

func TestCalculateRespawnDelayClampsRandomToDelay(t *testing.T) {
	// RespawnRandom larger than RespawnDelay must clamp so the result never
	// goes negative, matching the reference implementation's guarantee.
	entry := Entry{RespawnDelay: 5 * time.Second, RespawnRandom: 50 * time.Second}

	for i := 0; i < 500; i++ {
		got := CalculateRespawnDelay(entry)
		if got < 0 || got > 10*time.Second {
			t.Fatalf("CalculateRespawnDelay() = %v, want within [0, 10s]", got)
		}
	}
}

// ---- from state_test.go ----
func TestStateLifecycle(t *testing.T) {
	now := time.UnixMilli(1_000)
	state := NewState("boss_1")

	if state.Status != StatusUninitialized {
		t.Fatalf("new state status = %d, want %d", state.Status, StatusUninitialized)
	}

	loc := location.Location{X: 10, Y: 20, Z: 30}
	if kept := state.CheckAlive(loc, 40, 500, 200, now); kept {
		t.Fatal("CheckAlive() for uninitialized state = true, want false")
	}
	if state.Status != StatusAlive || state.CurrentHP != 500 || state.CurrentMP != 200 || state.Location != loc || state.Heading != 40 || state.RespawnTime != 0 {
		t.Fatalf("state after CheckAlive() = %+v", state)
	}

	state.SetRespawn(2*time.Second, now)
	if state.Status != StatusDead || state.CurrentHP != 0 || state.CurrentMP != 0 || state.Location != (location.Location{}) || state.Heading != 0 {
		t.Fatalf("state after SetRespawn() = %+v", state)
	}
	if state.RespawnTime != 3_000 {
		t.Fatalf("RespawnTime = %d, want 3000", state.RespawnTime)
	}
	if !state.Dead(now.Add(1999 * time.Millisecond)) {
		t.Fatal("Dead() before respawn time = false, want true")
	}
	if state.Dead(now.Add(2 * time.Second)) {
		t.Fatal("Dead() at respawn time = true, want false")
	}

	state.CancelRespawn()
	if state.RespawnTime != 1 {
		t.Fatalf("CancelRespawn() respawn time = %d, want 1", state.RespawnTime)
	}
}

func TestStateCheckAliveRestoresExistingRow(t *testing.T) {
	now := time.UnixMilli(1_000)
	state := &State{
		Name:      "queen_ant",
		Status:    StatusAlive,
		CurrentHP: 123,
		CurrentMP: 45,
		Location:  location.Location{X: 1, Y: 2, Z: 3},
		Heading:   4,
	}

	if kept := state.CheckAlive(location.Location{X: 10, Y: 20, Z: 30}, 40, 500, 200, now); !kept {
		t.Fatal("CheckAlive() for persisted alive state = false, want true")
	}
	if state.CurrentHP != 123 || state.CurrentMP != 45 || state.Location != (location.Location{X: 1, Y: 2, Z: 3}) || state.Heading != 4 {
		t.Fatalf("persisted alive state was overwritten: %+v", state)
	}
}

func TestStateSetStatsSkipsDeadRows(t *testing.T) {
	state := &State{
		Name:        "dead_boss",
		Status:      StatusDead,
		RespawnTime: 9_000,
	}

	state.SetStats(10, 20, location.Location{X: 1, Y: 2, Z: 3}, 4)
	if state.CurrentHP != 0 || state.CurrentMP != 0 || state.Location != (location.Location{}) || state.Heading != 0 || state.RespawnTime != 9_000 {
		t.Fatalf("dead state changed after SetStats(): %+v", state)
	}
}
