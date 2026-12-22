package xml

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestLoadRecipesReportsReplacedID(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "recipes.xml")
	row := func(id, itemID, alias string) string {
		return `<recipe id="` + id + `" material="1864-4" product="17-500" itemId="` + itemID +
			`" level="1" mpConsume="30" successRate="100" isDwarven="true" alias="` + alias + `"/>`
	}
	// Id 1 appears three times; recipes 2 and 3 share a recipe item, which
	// is no duplicate id.
	writeXMLFixture(t, path, "<list>"+row("1", "10", "first")+row("2", "20", "a")+row("1", "11", "second")+
		row("3", "20", "b")+row("1", "12", "third")+"</list>")

	var got []Problem
	table, err := LoadRecipes(path, collectProblems(&got), WithoutUnknownNames())
	if err != nil {
		t.Fatal(err)
	}
	if r, ok := table.Find(1); !ok || r.Alias != "third" || table.Len() != 3 {
		t.Fatalf("Find(1) = %+v, %v with Len() = %d, want the last row and 3 recipes", r, ok, table.Len())
	}
	if len(got) != 2 {
		t.Fatalf("problems = %v, want one per replaced row", got)
	}
	for _, p := range got {
		var replaced *ReplacedRecipeError
		if p.Kind != RejectedRow || p.File != path || p.Element != "list/recipe" || !errors.As(p.Err, &replaced) || replaced.ID != 1 {
			t.Fatalf("problem = %v, want a rejected row for recipe 1", p)
		}
	}
}

func TestLoadRecipesDatapackReplacesNone(t *testing.T) {
	t.Parallel()
	var got []Problem
	if _, err := LoadRecipes(datapackPath(t, filepath.Join("data", "xml", "recipes.xml")), collectProblems(&got), WithoutUnknownNames()); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("problems = %v, want none", got)
	}
}
