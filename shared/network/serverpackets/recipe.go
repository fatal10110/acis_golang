package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EncodeRecipeEntry writes one recipe book row: the recipe id and its 1-based
// position.
func EncodeRecipeEntry(w *wire.Writer, recipeID, position int32) {
	w.WriteInt32(recipeID)
	w.WriteInt32(position)
}

// recipeEntries reads an int32 count of recipe book rows.
func (r *reader) recipeEntries() []int32 {
	position := int32(0)
	return rows(r, recipeEntrySize, func() int32 {
		position++
		id := r.ReadInt32()
		r.fixed(position)
		return id
	})
}

// RecipeBookItemList is the recipe book window for one page (Common for the
// common book, else the dwarven): the crafter's max MP and the recipe ids.
// The wire numbers the recipes from 1 in order.
type RecipeBookItemList struct {
	Common  bool
	MaxMP   int32
	Recipes []int32
}

// EncodeRecipeBookItemList writes a RecipeBookItemList payload.
func EncodeRecipeBookItemList(w *wire.Writer, p RecipeBookItemList) {
	EncodeRecipeBookItemListHead(w, p.Common, p.MaxMP, len(p.Recipes))
	for i, id := range p.Recipes {
		EncodeRecipeEntry(w, id, int32(i+1))
	}
}

// EncodeRecipeBookItemListHead writes a RecipeBookItemList up to its rows,
// which the sender then writes with EncodeRecipeEntry.
func EncodeRecipeBookItemListHead(w *wire.Writer, common bool, maxMP int32, rows int) {
	w.WriteUint8(opcode.GameServerRecipeBookItemList)
	w.WriteInt32(wire.BoolInt32(common))
	w.WriteInt32(maxMP)
	w.WriteInt32(int32(rows))
}

// DecodeRecipeBookItemList parses a RecipeBookItemList payload.
func DecodeRecipeBookItemList(payload []byte) (RecipeBookItemList, error) {
	r := newReader("RecipeBookItemList", opcode.GameServerRecipeBookItemList, payload)
	p := RecipeBookItemList{Common: r.flag(), MaxMP: r.ReadInt32()}
	p.Recipes = r.recipeEntries()
	return decoded(&r, p)
}

// RecipeItemMakeInfo is the craft window of one recipe: its page, the
// crafter's current and max MP, and the outcome of the attempt that sent it
// (see the wireconst RecipeMakeInfo values).
type RecipeItemMakeInfo struct {
	RecipeID int32
	Common   bool
	MP       int32
	MaxMP    int32
	Status   int32
}

// EncodeRecipeItemMakeInfo writes a RecipeItemMakeInfo payload.
func EncodeRecipeItemMakeInfo(w *wire.Writer, p RecipeItemMakeInfo) {
	w.WriteUint8(opcode.GameServerRecipeItemMakeInfo)
	w.WriteInt32(p.RecipeID)
	w.WriteInt32(wire.BoolInt32(p.Common))
	w.WriteInt32(p.MP)
	w.WriteInt32(p.MaxMP)
	w.WriteInt32(p.Status)
}

// DecodeRecipeItemMakeInfo parses a RecipeItemMakeInfo payload.
func DecodeRecipeItemMakeInfo(payload []byte) (RecipeItemMakeInfo, error) {
	r := newReader("RecipeItemMakeInfo", opcode.GameServerRecipeItemMakeInfo, payload)
	return decoded(&r, RecipeItemMakeInfo{
		RecipeID: r.ReadInt32(), Common: r.flag(), MP: r.ReadInt32(), MaxMP: r.ReadInt32(), Status: r.ReadInt32(),
	})
}
