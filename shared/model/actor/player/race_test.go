package player

import "testing"

func TestRace(t *testing.T) {
	t.Parallel()
	for race, want := range map[Race]struct {
		value  int
		name   string
		breath float64
	}{
		RaceHuman:   {0, "Human", 1},
		RaceElf:     {1, "Elf", 1.5},
		RaceDarkElf: {2, "DarkElf", 1.5},
		RaceOrc:     {3, "Orc", 0.9},
		RaceDwarf:   {4, "Dwarf", 0.8},
		Race(5):     {5, "Race(5)", 1},
	} {
		if int(race) != want.value || race.String() != want.name || race.BreathMultiplier() != want.breath {
			t.Errorf("race %d: got %q breath %v, want value %d %q breath %v",
				int(race), race, race.BreathMultiplier(), want.value, want.name, want.breath)
		}
	}
}
