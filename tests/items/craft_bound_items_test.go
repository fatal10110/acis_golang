package items

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/recipe"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// TestCraftTakesItemsTheOwnerCannotDestroy registers a recipe item and
// crafts from a quest material, neither of which its owner may destroy, as
// the Amber Bead recipe (item 3025, material 3137) has them: both are used up
// all the same, with the usual answers, and their rows are deleted.
func TestCraftTakesItemsTheOwnerCannotDestroy(t *testing.T) {
	t.Parallel()
	const (
		beadRecipeID   = 316
		beadRecipeItem = 3025
		amberLumpID    = 3137
	)
	templates := item.NewTable(append(slices.Clone(craftItemTemplates().All()),
		&item.Template{
			ID: beadRecipeItem, Name: "Recipe: Amber Bead", Kind: item.KindEtcItem, Duration: -1, Stackable: true,
			EtcItem: &item.EtcItemDetail{Type: item.EtcItemRecipe, Handler: "Recipes"},
		},
		&item.Template{
			ID: amberLumpID, Name: "Amber Lump", Kind: item.KindEtcItem, Duration: -1, Stackable: true,
			EtcItem: &item.EtcItemDetail{Type: item.EtcItemQuest},
		},
	))
	table := recipe.NewTable([]recipe.Recipe{{
		ID: beadRecipeID, ItemID: beadRecipeItem, Level: 1, SuccessRate: 100,
		Materials: []recipe.Ingredient{{ItemID: amberLumpID, Count: 1}},
		Product:   recipe.Ingredient{ItemID: commonProductID, Count: 5},
	}})
	srv, objID := bootCraft(t, gameservertest.WithItemTemplates(templates), gameservertest.WithRecipes(table))
	c := srv.Client
	knowSkill(t, srv, objID, modelskill.CreateCommonSkillID)
	scroll := srv.GiveItem(t, objID, beadRecipeItem, 1)
	lump := srv.GiveItem(t, objID, amberLumpID, 1)
	startInWorld(t, c)

	c.Send(clientwire.UseItem(scroll, false))
	assertSysMsg(t, c.Read(), serverpackets.SystemMessageS1Added, itemNameParam(beadRecipeItem))
	if _, _, ids := recipeBookList(t, c.Read()); !slices.Equal(ids, []int32{beadRecipeID}) {
		t.Fatalf("book after register = %v, want [%d]", ids, beadRecipeID)
	}
	barrier(t, c)

	c.Send(encodeRecipeRequest(clientpackets.OpcodeRequestRecipeItemMakeSelf, beadRecipeID))
	frames := craftFrames(t, c)
	requireFrames(t, frames, 3)
	assertSysMsg(t, frames[0], serverpackets.SystemMessageS1Disappeared, itemNameParam(amberLumpID))
	assertSysMsg(t, frames[1], serverpackets.SystemMessageEarnedS2S1S, itemNameParam(commonProductID), numberParam(5))
	if got := recipeMakeInfo(t, frames[2]); got[4] != 1 {
		t.Fatalf("RecipeItemMakeInfo status = %d, want 1", got[4])
	}
	srv.InventoryUpdates.Tick()
	srv.FlushItems(t)
	assertItemGone(t, srv, objID, scroll)
	assertItemGone(t, srv, objID, lump)
	if inst := mustFindItemByTemplate(t, srv, objID, commonProductID); inst.Count != 5 {
		t.Fatalf("product count = %d, want 5", inst.Count)
	}
}
