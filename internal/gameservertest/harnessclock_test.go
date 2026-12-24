package gameservertest

import (
	"reflect"
	"testing"
	"time"
)

// TestSubsystemClocksAllFollowTheHarnessClock fails for a clock Boot leaves
// unset or on the wall clock: every one moves by exactly what the driven
// clock moved, but for the respawns', which also moves by the wall time that
// passed.
func TestSubsystemClocksAllFollowTheHarnessClock(t *testing.T) {
	const step = 36 * time.Hour
	clock := newHarnessClock(t, false, time.Time{})
	if clock.inline == nil {
		t.Skip("the real pool has no driven clock")
	}
	clocks := reflect.ValueOf(subsystemClocks(clock, newTaskClocks(clock)))
	read := func(i int) time.Time {
		now := clocks.Field(i).Interface().(func() time.Time)
		if now == nil {
			t.Fatalf("%s has no clock", clocks.Type().Field(i).Name)
		}
		return now()
	}
	before := make([]time.Time, clocks.NumField())
	for i := range before {
		before[i] = read(i)
	}
	clock.inline.Advance(step)
	for i, at := range before {
		name, moved := clocks.Type().Field(i).Name, read(i).Sub(at)
		if name == "Respawn" {
			if moved < step {
				t.Errorf("%s moved %v, want at least %v", name, moved, step)
			}
			continue
		}
		if !at.Equal(BootTime()) || moved != step {
			t.Errorf("%s read %v then moved %v, want %v then %v", name, at, moved, BootTime(), step)
		}
	}
}

// TestPoolSubsystemClocksReadTheWallClock pins that on the real pool every
// subsystem reads the wall clock, however long ago the server booted. Only
// the clocks the harness moves alone stand still, at the boot instant.
func TestPoolSubsystemClocksReadTheWallClock(t *testing.T) {
	clock := newHarnessClock(t, true, time.Time{})
	clock.start = clock.start.Add(-time.Hour)
	clocks := reflect.ValueOf(subsystemClocks(clock, newTaskClocks(clock)))
	for i := range clocks.NumField() {
		name := clocks.Type().Field(i).Name
		before := time.Now()
		got := clocks.Field(i).Interface().(func() time.Time)()
		switch name {
		case "Autosave", "DoorTimers", "DoorRegen":
			if !got.Equal(clock.start) {
				t.Errorf("%s reads %v, want the boot instant %v", name, got, clock.start)
			}
		default:
			if got.Before(before) || got.After(time.Now()) {
				t.Errorf("%s reads %v, want the wall clock (%v)", name, got, before)
			}
		}
	}
}

// TestOwnClockLeadsTheHarnessClock pins a task clock the harness moves
// alone: it keeps its lead as the harness clock moves on, and moves nothing
// else.
func TestOwnClockLeadsTheHarnessClock(t *testing.T) {
	clock := newHarnessClock(t, false, time.Time{})
	if clock.inline == nil {
		t.Skip("the real pool has no driven clock")
	}
	own := clock.own()
	own.Advance(time.Minute)
	if got := clock.Now(); !got.Equal(BootTime()) {
		t.Fatalf("the harness clock reads %v after its own clock moved, want %v", got, BootTime())
	}
	clock.inline.Advance(time.Hour)
	if got, want := own.Now(), clock.Now().Add(time.Minute); !got.Equal(want) {
		t.Fatalf("own clock reads %v, want %v", got, want)
	}
}

// TestDrivenClockStartsOnAFixedDay pins that a Boot's calendar never depends
// on the day the tests run, that it lies ahead of the wall clock (see
// drivenStart), and that WithDrivenClockStart replaces it.
func TestDrivenClockStartsOnAFixedDay(t *testing.T) {
	t.Parallel()
	srv := Boot(t)
	if !srv.DrivesClock() {
		t.Skip("the real pool has no driven clock")
	}
	want := time.Date(2036, time.January, 9, 14, 0, 0, 0, time.Local)
	if got := srv.Now(); !got.Equal(want) || got.Weekday() != time.Wednesday || srv.gameClock.IsNight() {
		t.Fatalf("clock starts at %v (%v, night %v), want %v, a Wednesday by day", got, got.Weekday(), srv.gameClock.IsNight(), want)
	}
	if !want.After(time.Now()) {
		t.Fatalf("the wall clock has passed %v: move drivenStart ahead of it", want)
	}
	start := time.Date(2025, time.June, 1, 3, 0, 0, 0, time.UTC)
	if got := Boot(t, WithDrivenClockStart(start)).Now(); !got.Equal(start) {
		t.Fatalf("WithDrivenClockStart: clock starts at %v, want %v", got, start)
	}
}
