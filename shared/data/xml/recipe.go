package xml

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/recipe"
)

type recipeFile struct {
	Recipes []xmlread.Element `xml:"recipe"`
}

var recipeShape = shape{children: map[string]shape{
	"recipe": {attrs: []string{"id", "material", "product", "itemId", "level", "mpConsume", "successRate", "isDwarven", "alias"}},
}}

// LoadRecipes parses recipes.xml and returns recipes keyed by recipe id. A
// later row of an id replaces the earlier one under that id, which is
// reported as a RejectedRow with a ReplacedRecipeError.
func LoadRecipes(path string, opts ...Option) (*recipe.Table, error) {
	o := newOptions(opts)
	var file recipeFile
	if err := o.read(path, &file, recipeShape); err != nil {
		return nil, fmt.Errorf("recipes: %w", err)
	}
	recipes, err := xmlread.BuildAll(path, file.Recipes, buildRecipe)
	if err != nil {
		return nil, err
	}
	seen := make(map[int]bool, len(recipes))
	for _, r := range recipes {
		if seen[r.ID] {
			o.problem(Problem{Kind: RejectedRow, File: path, Element: "list/recipe", Err: &ReplacedRecipeError{ID: r.ID}})
		}
		seen[r.ID] = true
	}
	return recipe.NewTable(recipes), nil
}

// buildRecipe builds one <recipe>. Every attribute is required.
func buildRecipe(a *xmlread.Values) (recipe.Recipe, error) {
	a.Prefix = "recipe"
	id := a.Int("id")
	if err := a.Err(); err != nil {
		return recipe.Recipe{}, err
	}
	a.Prefix = fmt.Sprintf("recipe %d", id)
	rawMaterials := a.Str("material")
	materials, err := recipe.ParseIngredients(rawMaterials)
	if err != nil {
		a.Fail(fmt.Errorf("material %q: %w", rawMaterials, err))
	}
	rawProduct := a.Str("product")
	product, err := recipe.ParseIngredient(rawProduct)
	if err != nil {
		a.Fail(fmt.Errorf("product %q: %w", rawProduct, err))
	}
	r := recipe.Recipe{
		Materials:   materials,
		Product:     product,
		ID:          id,
		ItemID:      a.Int32("itemId"),
		Level:       a.Int("level"),
		MPCost:      a.Int("mpConsume"),
		SuccessRate: a.Int("successRate"),
		Dwarven:     a.Bool("isDwarven"),
		Alias:       a.Str("alias"),
	}
	if err := a.Err(); err != nil {
		return recipe.Recipe{}, err
	}
	return r, nil
}
