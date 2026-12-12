package xml

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/spawn"
)

// spawnlistProblems loads doc as a one-file spawnlist and returns the table
// and what the load reported, with File cleared.
func spawnlistProblems(t *testing.T, doc string) (*spawn.Table, []Problem) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "19_21.xml")
	writeXMLFixture(t, path, doc)
	var got []Problem
	table, err := LoadSpawnlist(dir, 1, OnProblem(func(p Problem) {
		if p.File != path {
			t.Errorf("problem file = %q, want %q", p.File, path)
		}
		p.File = ""
		got = append(got, p)
	}))
	if err != nil {
		t.Fatalf("LoadSpawnlist: %v", err)
	}
	return table, got
}

// A territory that cannot be triangulated is left out and reported, and so is
// each reference a maker makes to a territory that is not in the table. A
// group of names is reported for the first missing one only.
func TestLoadSpawnlistReportsSkippedAndMissingTerritories(t *testing.T) {
	t.Parallel()
	table, got := spawnlistProblems(t, `<list>
	<territory name="bad" minZ="0" maxZ="1">`+unbuildableTerritoryNodes()+`</territory>
	<territory name="a" minZ="0" maxZ="1"><node x="0" y="0"/><node x="1" y="0"/><node x="1" y="1"/></territory>
	<npcmaker name="maker" territory="a;bad;other" ban="gone" maximumNpcs="1"><npc id="1" total="1"/></npcmaker>
</list>`)
	maker, ok := table.Maker("maker")
	if !ok || table.TerritoryCount() != 1 || len(maker.Territories) != 0 || len(maker.BannedTerritories) != 0 {
		t.Fatalf("table has %d territories, maker %+v", table.TerritoryCount(), maker)
	}
	if len(got) != 3 {
		t.Fatalf("problems = %v, want 3", got)
	}
	if p := got[0]; p.Kind != RejectedRow || p.Element != "list/territory" || !errors.Is(p.Err, spawn.ErrTerritoryBuild) {
		t.Errorf("problem 0 = %v", p)
	}
	for i, want := range []UnknownTerritoryError{{Maker: "maker", Territory: "bad"}, {Maker: "maker", Territory: "gone"}} {
		p := got[i+1]
		var unknown *UnknownTerritoryError
		if p.Kind != UnresolvedValue || p.Element != "list/npcmaker" || !errors.As(p.Err, &unknown) || *unknown != want {
			t.Errorf("problem %d = %v, want %v", i+1, p, &want)
		}
	}
}

// Without unknown names a load still reports the rows it could not take whole.
func TestLoadSpawnlistWithoutUnknownNames(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "19_21.xml"), `<list><extra/>
	<territory name="a" minZ="0" maxZ="1" shape="x"><node x="0" y="0"/><node x="1" y="0"/><node x="1" y="1"/></territory>
	<npcmaker name="maker" territory="gone" maximumNpcs="1"/>
</list>`)
	var got []ProblemKind
	if _, err := LoadSpawnlist(dir, 1, WithoutUnknownNames(), OnProblem(func(p Problem) { got = append(got, p.Kind) })); err != nil {
		t.Fatalf("LoadSpawnlist: %v", err)
	}
	if !slices.Equal(got, []ProblemKind{UnresolvedValue}) {
		t.Fatalf("problem kinds = %v, want only the unresolved territory", got)
	}
}
