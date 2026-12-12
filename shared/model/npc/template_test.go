package npc

import (
	"sort"
	"testing"
)

func TestKindNames(t *testing.T) {
	if kindCount != 66 {
		t.Fatalf("kind table has %d kinds, want 65", kindCount-1)
	}
	for k := KindUnknown + 1; k < kindCount; k++ {
		if !k.Supported() || k.String() == "" || ParseInstanceKind(k.String()) != k {
			t.Errorf("kind %d: Supported() = %v, name %q parses to %d", k, k.Supported(), k.String(), ParseInstanceKind(k.String()))
		}
	}
	for _, k := range []InstanceKind{KindUnknown, kindCount} {
		if k.Supported() || k.String() != "" {
			t.Errorf("kind %d: Supported() = %v, name %q, want neither", k, k.Supported(), k.String())
		}
	}
}

func TestTemplateKindFollowsTypeChange(t *testing.T) {
	tpl := NewTemplate(Template{ID: 9001, Type: "Monster"}, TemplateSkills{})
	for _, tc := range []struct {
		name string
		want InstanceKind
	}{{"Guard", KindGuard}, {"NotAType", KindUnknown}, {"Monster", KindMonster}} {
		tpl.Type = tc.name
		if got := tpl.Kind(); got != tc.want {
			t.Fatalf("Kind() with Type %q = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestTemplateCompiled: a template NewTemplate built keeps what was compiled
// from it, another one starts empty, and a struct literal keeps nothing.
func TestTemplateCompiled(t *testing.T) {
	built := NewTemplate(Template{ID: 1}, TemplateSkills{})
	if got := built.Compiled(); got != nil {
		t.Fatalf("Compiled() before SetCompiled = %v, want nil", got)
	}
	built.SetCompiled(1)
	built.SetCompiled(2)
	if got := built.Compiled(); got != 2 {
		t.Fatalf("Compiled() = %v, want the last value stored", got)
	}
	if got := NewTemplate(Template{ID: 1}, TemplateSkills{}).Compiled(); got != nil {
		t.Fatalf("Compiled() of another template = %v, want nil", got)
	}
	literal := &Template{ID: 1}
	literal.SetCompiled(1)
	if got := literal.Compiled(); got != nil {
		t.Fatalf("Compiled() of a struct literal = %v, want nil", got)
	}
}

func TestTable_All(t *testing.T) {
	table := NewTable([]*Template{
		{ID: 30, Name: "c"},
		{ID: 10, Name: "a"},
		{ID: 20, Name: "b"},
	})

	all := table.All()
	if len(all) != table.Len() {
		t.Fatalf("All() returned %d templates, Len() = %d", len(all), table.Len())
	}

	var ids []int
	for _, tpl := range all {
		ids = append(ids, tpl.ID)
	}
	if !sort.IntsAreSorted(ids) {
		t.Fatalf("All() not sorted ascending by ID: %v", ids)
	}
	if ids[0] != 10 || ids[len(ids)-1] != 30 {
		t.Fatalf("All() ids = %v, want [10 20 30]", ids)
	}
}
