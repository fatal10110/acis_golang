// Package classchange changes what class a player is: which of its classes, the
// base class or a subclass, it plays (Switcher), and the occupation it takes in
// that class or its noblesse (Promoter).
package classchange

import (
	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/craft"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/henna"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// repentYourSinsQuest is the quest every class change ends.
const repentYourSinsQuest = "Q422_RepentYourSins"

// Rows is what is stored for one class of a player: its learned skills and
// saved skill state, its shortcuts and hennas, and, for the base class, the
// recipe book.
type Rows struct {
	Skills    skillstate.ClassSkills
	Shortcuts []shortcut.Shortcut
	Hennas    []henna.Row
	Recipes   []int
}

// Parties keeps the level of each party.
type Parties interface {
	RecalculateLevel(memberID int32)
}

// Journals ends a player's quests.
type Journals interface {
	Exit(c *player.Character, name string, repeatable bool)
}

// Switcher switches players between their classes. A nil Skills, Parties, World
// or Journals leaves that part of a switch out.
type Switcher struct {
	Templates *player.TemplateTable
	Skills    *skillstate.Persistence
	// AutoLearn grants every skill the new class's level makes available.
	AutoLearn bool
	Recipes   *craft.Service
	Hennas    *henna.Table
	Parties   Parties
	World     *world.State
	Clans     *clan.Service
	Sieges    *siege.Engine
	Journals  Journals
	Log       zerolog.Logger
}

// Switch makes class index c's active class, with rows its saved state and bar
// its shortcuts: the worn items' bonuses and the skills of the class left go,
// the effects that do not outlast death end, a servitor and the cubics leave,
// and the new class's skills, hennas, shortcuts, effects and reuse timers come
// in its place, the recipe book with the base class alone; the party's level
// follows the new class's level and the clan's skills come back.
//
// It runs on c's queue. Each part of c's client view is reported to events, c's
// own sink, as soon as the steps it shows are done and before the next step:
// the client is shown the steps in a fixed order, and each report shows c as it
// stands then. A step moved past a report changes what is sent.
func (s Switcher) Switch(c *player.Character, bar *shortcut.List, events event.Sink, index int, rows Rows) {
	classID := c.BaseClassID()
	if index != 0 {
		sub, _ := c.Subclass(index)
		classID = sub.ClassID
	}
	tmpl, ok := s.Templates.Get(classID)
	if !ok {
		s.Log.Error().Int32("object_id", c.ID).Int("class_id", classID).Msg("class change: no template loaded")
		return
	}
	s.leaveClass(c, events, index, tmpl)
	if c.SubclassActive() {
		c.RecipeBook().Clear()
	} else {
		for _, id := range s.Recipes.PutRecipes(c, rows.Recipes) {
			s.Log.Error().Int32("object_id", c.ID).Int("recipe_id", id).Msg("recipe book row names no loaded recipe")
		}
	}
	c.RestoreHennas(rows.Hennas, s.Hennas.Find)
	if s.Skills != nil {
		s.giveSkills(c, events, tmpl, rows.Skills)
	}
	c.ClearDisabledSkills()
	if s.Skills != nil {
		s.Skills.StageClassSkillState(c, rows.Skills)
		s.Skills.ReplayClassEffects(c)
	}
	if c.EffectList().HasHeld() {
		events.Emit(event.EffectIconsChanged{})
	}
	events.Emit(event.EtcStatusChanged{})
	// A class change ends Repent Your Sins, as a quest that may be taken
	// again: its quest window and the loss of its items come here.
	if s.Journals != nil {
		s.Journals.Exit(c, repentYourSinsQuest, true)
	}
	// The new class's maxima bound the current values, and their changes
	// are reported ahead of the refreshes below.
	c.SettleMaxima()
	c.RefreshWeightPenalty()
	c.RefreshExpertisePenalty()
	c.RefreshHennaStats()
	events.Emit(event.HennaListShown{})
	events.Emit(event.CharacterInfoChanged{})
	for _, shotID := range c.AutoSoulShotIDs() {
		events.Emit(event.AutoShotEnded{ItemID: shotID})
		c.SetAutoSoulShot(shotID, false)
	}
	for _, kind := range []item.ShotKind{item.ShotSoul, item.ShotSpirit, item.ShotBlessedSpirit} {
		c.SetChargedShot(kind, false)
	}
	bar.Replace(shortcut.RestoreItemShortcuts(rows.Shortcuts, c.Inventory().SharedReuseGroup))
	events.Emit(event.ShortcutsReplaced{})
	events.Emit(event.ClassSwitched{})
	events.Emit(event.SkillReusesReplaced{})
}

// leaveClass puts class index, played with tmpl, in the place of the class c
// plays and takes away all that went with that class.
func (s Switcher) leaveClass(c *player.Character, events event.Sink, index int, tmpl *player.Template) {
	// A cast begun while the change's rows were written ends here, before
	// the skills it casts from go.
	c.StopCast()
	s.unequipItemStats(c)
	c.ClearSkillReuses()
	c.ClearCharges()
	c.SwitchClass(index, tmpl)
	c.RestoreVitals(tmpl)
	// The party's level follows the level of the class switched to.
	if s.Parties != nil {
		s.Parties.RecalculateLevel(c.ObjectID())
	}
	s.unsummonServitor(c)
	if s.Skills != nil {
		s.Skills.RemoveAllSkills(c)
	}
	c.EffectList().StopAllExceptThoseThatLastThroughDeath()
	events.Emit(event.CharacterInfoChanged{})
	if c.RemoveCubics() {
		events.Emit(event.CubicsChanged{})
	}
}

// giveSkills gives c the skills of its new class, played with tmpl, from saved,
// then the skills it holds outside any class and its worn items' bonuses.
func (s Switcher) giveSkills(c *player.Character, events event.Sink, tmpl *player.Template, saved skillstate.ClassSkills) {
	if err := s.Skills.ApplyClassSkills(c, saved); err != nil {
		s.Log.Error().Err(err).Int32("object_id", c.ID).Msg("class change: restore skills")
	}
	if err := s.Skills.RefreshLevelSkills(c, tmpl, s.AutoLearn); err != nil {
		s.Log.Error().Err(err).Int32("object_id", c.ID).Msg("class change: give skills")
	}
	events.Emit(event.SkillListChanged{})
	// The skills held outside the class come back after that list, which
	// does not show them: a noble's skills, with its skill list and
	// UserInfo; a hero's skills on the base class, which the status takes
	// away on a subclass, with its skill list; then the clan's skills, and a
	// clan leader's siege skills after them.
	if c.IsNoble() {
		if err := s.Skills.GiveNobleSkills(c); err != nil {
			s.Log.Error().Err(err).Int32("object_id", c.ID).Msg("give noble skills")
		}
		events.Emit(event.SkillListChanged{})
		events.Emit(event.UserInfoChanged{})
	}
	if c.IsHero() {
		if err := s.Skills.SetHero(c, true); err != nil {
			s.Log.Error().Err(err).Int32("object_id", c.ID).Msg("give hero skills")
		}
		events.Emit(event.SkillListChanged{})
	}
	if cl, ok := s.Clans.ClanOf(c); ok {
		if err := s.Skills.GiveClanSkills(c, cl, c.PledgeClass()); err != nil {
			s.Log.Error().Err(err).Int32("object_id", c.ID).Msg("clan: grant clan skills")
		}
		if s.Sieges.LeadsSiegeClan(cl, c.ObjectID()) {
			if err := s.Skills.GiveSiegeSkills(c); err != nil {
				s.Log.Error().Err(err).Int32("object_id", c.ID).Msg("give siege skills")
			}
		}
	}
	// The death penalty's passive stats are not a learned skill's: they stay
	// through the change, given back after it.
	if s.equipItemStats(c, c.Inventory()) {
		events.Emit(event.SkillListChanged{})
	}
}

// unequipItemStats takes every worn item's stats, skills and augmentation
// bonus off c.
func (s Switcher) unequipItemStats(c *player.Character) {
	inv := c.Inventory()
	if s.Skills == nil || inv == nil {
		return
	}
	for _, inst := range inv.PaperdollItems() {
		if tmpl, ok := skillstate.WornTemplate(c, inv, inst); ok {
			s.Skills.UnequipItemStats(c, inv, inst, tmpl)
		}
	}
}

// equipItemStats puts every worn item's stats, skills and augmentation bonus
// back on c for its new class, reporting whether they brought skills.
func (s Switcher) equipItemStats(c *player.Character, inv *itemcontainer.Inventory) (skillsChanged bool) {
	if inv == nil {
		return false
	}
	for _, inst := range inv.PaperdollItems() {
		tmpl, ok := skillstate.WornTemplate(c, inv, inst)
		if !ok {
			continue
		}
		skills, _, err := s.Skills.EquipItemStats(c, inst, tmpl)
		if err != nil {
			s.Log.Error().Err(err).Int32("object_id", c.ID).Msg("class change: equip item stats")
		}
		skillsChanged = skillsChanged || skills
	}
	return skillsChanged
}

// unsummonServitor sends c's servitor away; a pet stays.
func (s Switcher) unsummonServitor(c *player.Character) {
	if s.World == nil {
		return
	}
	obj, ok := s.World.Summon(c.ObjectID())
	if !ok {
		return
	}
	if servitor, ok := obj.(*summon.Actor); ok && !servitor.IsPet() {
		servitor.Unsummon()
	}
}
