package items

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// TestHeldRecipesLandInOrder pins #5734 for the recipe book: a recipe learned
// and one destroyed while the database refuses the rows are kept and land.
func TestHeldRecipesLandInOrder(t *testing.T) {
	t.Parallel()
	srv, objID := bootCraft(t)
	c := srv.Client
	knowSkill(t, srv, objID, modelskill.CreateCommonSkillID)
	knowSkill(t, srv, objID, modelskill.CreateDwarvenSkillID)
	seedRecipes(t, srv, objID, dwarvenRecipeID)
	recipeItem := srv.GiveItem(t, objID, commonRecipeItemID, 1)
	startInWorld(t, c)
	drainUntilQuiet(t, c)

	allow := srv.RefuseWrites(t, "character_recipebook", "INSERT", "DELETE")
	c.Send(clientwire.UseItem(recipeItem, false))
	craftFrames(t, c)
	c.Send(encodeRecipeRequest(clientpackets.OpcodeRequestRecipeBookDestroy, dwarvenRecipeID))
	if frames := craftFrames(t, c); len(frames) == 0 || frames[len(frames)-1][0] != serverpackets.OpcodeRecipeBookItemList {
		t.Fatalf("destroy answer = %x, want the recipe book last", frames)
	}
	srv.RequireHeld(t, 2)
	if got := savedRecipes(t, srv, objID); !slices.Equal(got, []int{dwarvenRecipeID}) {
		t.Fatalf("stored recipes while refused = %v, want %d alone", got, dwarvenRecipeID)
	}

	allow()
	srv.RetryHeldWrites(t)
	srv.RequireHeld(t, 0)
	if got := savedRecipes(t, srv, objID); !slices.Equal(got, []int{commonRecipeID}) {
		t.Fatalf("stored recipes after the retry = %v, want %d alone", got, commonRecipeID)
	}
}
