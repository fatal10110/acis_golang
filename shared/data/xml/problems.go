package xml

import "fmt"

// OutOfWorldDoorError is the Err of the RejectedRow LoadDoors reports for a
// door with a corner outside the world.
type OutOfWorldDoorError struct {
	// ID is the door's id.
	ID int
}

func (e *OutOfWorldDoorError) Error() string {
	return fmt.Sprintf("door %d: a corner is outside the world", e.ID)
}

// SkillsNotLoadedError is the Err of the RejectedRow LoadSkillDefinitions
// reports when a <skill> element fails: the skill and every later skill of
// its file are not loaded.
type SkillsNotLoadedError struct {
	// NotLoaded is how many skills of the file were left out, the failed one
	// included.
	NotLoaded int
	// Err is why the skill failed.
	Err error
}

func (e *SkillsNotLoadedError) Error() string {
	return fmt.Sprintf("%d skills not loaded: %v", e.NotLoaded, e.Err)
}

func (e *SkillsNotLoadedError) Unwrap() error { return e.Err }

// SkillLevelNotLoadedError is the Err of the RejectedRow LoadSkillDefinitions
// reports when a level's values do not build: the level and every later
// level of its route are not loaded.
type SkillLevelNotLoadedError struct {
	// Skill is the skill's id and Level the level that failed.
	Skill, Level int
	// NotLoaded is how many levels of the route were left out, the failed
	// one included.
	NotLoaded int
	// Err is why the level failed.
	Err error
}

func (e *SkillLevelNotLoadedError) Error() string {
	return fmt.Sprintf("skill %d level %d (%d levels not loaded): %v", e.Skill, e.Level, e.NotLoaded, e.Err)
}

func (e *SkillLevelNotLoadedError) Unwrap() error { return e.Err }

// UnresolvedSkillValueError is the Err of the UnresolvedValue
// LoadSkillDefinitions reports for a table reference it cannot resolve.
type UnresolvedSkillValueError struct {
	// Skill is the skill's id.
	Skill int
	// Err says which table or row is missing.
	Err error
}

func (e *UnresolvedSkillValueError) Error() string {
	return fmt.Sprintf("skill %d: %v", e.Skill, e.Err)
}

func (e *UnresolvedSkillValueError) Unwrap() error { return e.Err }

// ReplacedRecipeError is the Err of the RejectedRow LoadRecipes reports for a
// recipe row whose id a later row takes.
type ReplacedRecipeError struct {
	// ID is the recipe id both rows have.
	ID int
}

func (e *ReplacedRecipeError) Error() string {
	return fmt.Sprintf("recipe %d: replaced by a later row of the same id", e.ID)
}

// ReplacedMultiSellListError is the Err of the RejectedRow LoadMultiSellLists
// reports for a list whose hash a later file's list takes.
type ReplacedMultiSellListError struct {
	// ID is the hash both file names have.
	ID int32
	// By is the path of the file whose list replaced it.
	By string
}

func (e *ReplacedMultiSellListError) Error() string {
	return fmt.Sprintf("multisell list %d: replaced by %s", e.ID, e.By)
}

// UnknownTerritoryError is the Err of the UnresolvedValue LoadSpawnlist
// reports for a maker naming a territory that is not there.
type UnknownTerritoryError struct {
	// Maker is the maker's name, "?" when it has none.
	Maker string
	// Territory is the name that resolves to nothing.
	Territory string
}

func (e *UnknownTerritoryError) Error() string {
	return fmt.Sprintf("maker %q: territory %q does not exist", e.Maker, e.Territory)
}

// UndefinedDropItemError is the Err of the RejectedRow LoadNPCTemplates
// reports for a drop of an item the item table lacks.
type UndefinedDropItemError struct {
	// NPC is the npc's id, 0 when it is not a decimal number.
	NPC int
	// Item is the undefined item's id.
	Item int32
}

func (e *UndefinedDropItemError) Error() string {
	return fmt.Sprintf("npc %d: drop of undefined item %d", e.NPC, e.Item)
}

// UndefinedNPCSkillError is the Err of the RejectedRow LoadNPCTemplates
// reports for a skill the skill table lacks.
type UndefinedNPCSkillError struct {
	// NPC is the npc's id, 0 when it is not a decimal number.
	NPC int
	// Skill and Level name the undefined skill.
	Skill, Level int
}

func (e *UndefinedNPCSkillError) Error() string {
	return fmt.Sprintf("npc %d: undefined skill %d level %d", e.NPC, e.Skill, e.Level)
}
