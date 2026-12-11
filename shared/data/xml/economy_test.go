package xml

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadEconomyData(t *testing.T) {
	t.Parallel()
	xmlDir := datapackPath(t, filepath.Join("data", "xml"))

	t.Run("recipes", func(t *testing.T) {
		table, err := LoadRecipes(filepath.Join(xmlDir, "recipes.xml"))
		if err != nil {
			t.Fatalf("LoadRecipes error: %v", err)
		}
		if got, want := table.Len(), 871; got != want {
			t.Fatalf("Len() = %d, want %d", got, want)
		}
		r, ok := table.Find(1)
		if !ok {
			t.Fatal("recipe 1 not loaded")
		}
		if r.Alias != "mk_wooden_arrow" || r.ItemID != 1666 || r.Level != 1 || r.MPCost != 30 || r.SuccessRate != 100 || !r.Dwarven {
			t.Fatalf("recipe 1 = %+v", r)
		}
		if len(r.Materials) != 2 || r.Materials[0].ItemID != 1864 || r.Materials[0].Count != 4 || r.Product.ItemID != 17 || r.Product.Count != 500 {
			t.Fatalf("recipe 1 ingredients/product = %+v / %+v", r.Materials, r.Product)
		}
		if byItem, ok := table.FindByItemID(1666); !ok || byItem.ID != 1 {
			t.Fatalf("FindByItemID(1666) = %+v, %v", byItem, ok)
		}
	})

	t.Run("buylists", func(t *testing.T) {
		table, err := LoadBuyLists(filepath.Join(xmlDir, "buyLists.xml"), nil)
		if err != nil {
			t.Fatalf("LoadBuyLists error: %v", err)
		}
		if got, want := table.Len(), 663; got != want {
			t.Fatalf("Len() = %d, want %d", got, want)
		}
		// 17925 <product> elements, one of them (in list 335421) repeating an
		// item id already in its list: a repeat replaces the earlier product
		// in place.
		if got, want := table.ProductCount(), 17924; got != want {
			t.Fatalf("ProductCount() = %d, want %d", got, want)
		}
		if gm, ok := table.Find(300531); !ok || len(gm.Products) != 42 || gm.Products[34].ItemID != 7684 || gm.Products[41].ItemID != 7725 {
			t.Fatalf("buylist 300531 = %+v, %v; want 42 products, item 7684 kept at its first position 34", gm, ok)
		}
		list, ok := table.Find(1)
		if !ok {
			t.Fatal("buylist 1 not loaded")
		}
		if list.NPCID != 30001 || !list.AllowsNPC(30001) || len(list.Products) != 23 {
			t.Fatalf("buylist 1 = %+v", list)
		}
		product, ok := list.FindProduct(1)
		if !ok {
			t.Fatal("buylist 1 product 1 not loaded")
		}
		if product.Price != 883 || product.LimitedStock() || product.MaxCount != -1 || product.RestockDelayMillis != -60000 {
			t.Fatalf("buylist 1 product 1 = %+v", product)
		}
	})

	t.Run("hennas", func(t *testing.T) {
		table, err := LoadHennas(filepath.Join(xmlDir, "hennas.xml"))
		if err != nil {
			t.Fatalf("LoadHennas error: %v", err)
		}
		if got, want := table.Len(), 180; got != want {
			t.Fatalf("Len() = %d, want %d", got, want)
		}
		h, ok := table.Find(1)
		if !ok {
			t.Fatal("henna 1 not loaded")
		}
		if h.DyeID != 4445 || h.DrawPrice != 37000 || h.STR != 1 || h.CON != -3 || h.RemovePrice() != 7400 || !h.UsableByClass(1) {
			t.Fatalf("henna 1 = %+v", h)
		}
		if len(h.Classes) != 18 {
			t.Fatalf("henna 1 class count = %d, want 18", len(h.Classes))
		}
	})
}

// A product naming an item with no loaded template fails the load, naming
// the buylist and the item.
func TestLoadBuyListsDanglingItem(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "buyLists.xml")
	content := `<list><buyList id="7" npcId="30001"><product id="57" price="1"/><product id="99999" price="1"/></buyList></list>`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadBuyLists(path, itemTableWithIDs(57))
	if err == nil {
		t.Fatal("LoadBuyLists with a product naming no item template = nil error")
	}
	if msg := err.Error(); !strings.Contains(msg, "buylist 7") || !strings.Contains(msg, "item 99999") {
		t.Fatalf("LoadBuyLists error = %q, want it to name buylist 7 and item 99999", msg)
	}
	if _, err := LoadBuyLists(path, itemTableWithIDs(57, 99999)); err != nil {
		t.Fatalf("LoadBuyLists with every template loaded: %v", err)
	}
}

func TestLoadEconomyDataErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	cases := []struct {
		name    string
		file    string
		content string
		load    func(string) error
	}{
		{
			name:    "recipe missing isDwarven",
			file:    "recipes.xml",
			content: `<list><recipe alias="x" id="1" material="1-1" product="2-1" itemId="3" level="1" mpConsume="1" successRate="100"/></list>`,
			load: func(path string) error {
				_, err := LoadRecipes(path)
				return err
			},
		},
		{
			name:    "buylist missing npcId",
			file:    "buyLists.xml",
			content: `<list><buyList id="1"><product id="1"/></buyList></list>`,
			load: func(path string) error {
				_, err := LoadBuyLists(path, nil)
				return err
			},
		},
		{
			name:    "henna missing classes",
			file:    "hennas.xml",
			content: `<list><henna symbolId="1" dyeId="4445"/></list>`,
			load: func(path string) error {
				_, err := LoadHennas(path)
				return err
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(dir, c.file)
			writeXMLFixture(t, path, c.content)
			if err := c.load(path); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}
