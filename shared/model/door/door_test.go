package door_test

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/door"
)

func TestKindSpellings(t *testing.T) {
	for spelling, want := range map[string]door.Kind{"DOOR": door.KindDoor, "WALL": door.KindWall} {
		got, err := door.ParseKind(spelling)
		if err != nil || got != want || got.String() != spelling {
			t.Errorf("ParseKind(%q) = %v, %v; want %d spelled the same", spelling, got, err, want)
		}
	}
	if _, err := door.ParseKind("door"); err == nil || err.Error() != `door: unknown type "door"` {
		t.Errorf("ParseKind(door) error = %v", err)
	}
	if got := door.Kind(7).String(); got != "Kind(7)" {
		t.Errorf("Kind(7).String() = %q", got)
	}
}

func TestOpenKindSpellings(t *testing.T) {
	for spelling, want := range map[string]door.OpenKind{
		"CLICK": door.OpenClick,
		"TIME":  door.OpenTime,
		"SKILL": door.OpenSkill,
		"NPC":   door.OpenNPC,
	} {
		got, err := door.ParseOpenKind(spelling)
		if err != nil || got != want || got.String() != spelling {
			t.Errorf("ParseOpenKind(%q) = %v, %v; want %d spelled the same", spelling, got, err, want)
		}
	}
	if _, err := door.ParseOpenKind("click"); err == nil || err.Error() != `door: unknown openType "click"` {
		t.Errorf("ParseOpenKind(click) error = %v", err)
	}
	if got := door.OpenKind(9).String(); got != "OpenKind(9)" {
		t.Errorf("OpenKind(9).String() = %q", got)
	}
}

func TestTableKeepsFileOrder(t *testing.T) {
	first, second := &door.Template{ID: 2}, &door.Template{ID: 1}
	table, err := door.NewTable([]*door.Template{first, second})
	if err != nil {
		t.Fatal(err)
	}
	if got := table.All(); !slices.Equal(got, []*door.Template{first, second}) || table.Len() != 2 {
		t.Errorf("All() = %v, Len() = %d; want both templates in file order", got, table.Len())
	}
	if got, ok := table.Get(1); !ok || got != second {
		t.Errorf("Get(1) = %v, %t", got, ok)
	}
	if _, ok := table.Get(3); ok {
		t.Error("Get(3) found a template that was never added")
	}
}

func TestNewTableRejects(t *testing.T) {
	for want, templates := range map[string][]*door.Template{
		"door: nil template":            {nil},
		"door: duplicate template id 4": {{ID: 4}, {ID: 4}},
	} {
		if _, err := door.NewTable(templates); err == nil || err.Error() != want {
			t.Errorf("NewTable error = %v, want %q", err, want)
		}
	}
}

func TestNilTableIsEmpty(t *testing.T) {
	var table *door.Table
	if _, ok := table.Get(1); ok || table.Len() != 0 || table.All() != nil {
		t.Error("a nil table is not empty")
	}
}
