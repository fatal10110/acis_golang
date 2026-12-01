package admin

import "testing"

// TestHasAccessOrFallsBackWhileUndefined pins the access check of a command
// split out of another (#5155): the table's own entry decides once it has
// one, the command it came from until then.
func TestHasAccessOrFallsBackWhileUndefined(t *testing.T) {
	levels := []AccessLevel{
		{Level: 0, Name: "User"},
		{Level: 5, Name: "Event GM", ChildLevel: 0, IsGM: true},
		{Level: 7, Name: "Admin", ChildLevel: 6, IsGM: true},
		{Level: 6, Name: "Support", ChildLevel: 5, IsGM: true},
	}
	without, err := NewData(levels, []Command{{Name: "admin_set", AccessLevel: 5}})
	if err != nil {
		t.Fatalf("NewData() error: %v", err)
	}
	with, err := NewData(levels, []Command{{Name: "admin_set", AccessLevel: 5}, {Name: "admin_set_access", AccessLevel: 7}})
	if err != nil {
		t.Fatalf("NewData() error: %v", err)
	}
	eventGM, admin := without.Resolve(5), without.Resolve(7)
	for _, tc := range []struct {
		name   string
		data   *Data
		access AccessLevel
		want   bool
	}{
		{"undefined, fallback level", without, eventGM, true},
		{"undefined, fallback child level", without, admin, true},
		{"undefined, below the fallback", without, without.Resolve(0), false},
		{"defined, below its own level", with, eventGM, false},
		{"defined, its own level", with, admin, true},
	} {
		if got := tc.data.HasAccessOr("admin_set_access", "admin_set", tc.access); got != tc.want {
			t.Errorf("%s: HasAccessOr = %t, want %t", tc.name, got, tc.want)
		}
	}
	var nilData *Data
	if nilData.HasAccessOr("admin_set_access", "admin_set", admin) {
		t.Error("nil table: HasAccessOr = true, want false")
	}
}

// TestCoversComparesLevels pins the access hierarchy (#5155): a level no
// higher than the caller's own is covered, a higher one is not.
func TestCoversComparesLevels(t *testing.T) {
	gm := AccessLevel{Level: 5}
	for level, want := range map[int]bool{-1: true, 0: true, 5: true, 6: false, 8: false} {
		if got := gm.Covers(level); got != want {
			t.Errorf("Covers(%d) = %t, want %t", level, got, want)
		}
	}
}
