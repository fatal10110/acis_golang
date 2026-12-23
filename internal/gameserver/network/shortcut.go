package network

import (
	"context"
	"errors"

	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// registerShortcut handles shortcut registration: it accepts only
// well-formed items, actions, macros, recipes, and learned
// skills, and silently rejects everything else (bad page range, unknown type,
// or a skill-shortcut for a skill the player doesn't have). Shortcuts are a
// client-side UI convenience with no server-authoritative action lock — a
// rejected registration can't freeze client input the way the silent-drop bug
// class behind #829 freezes it, and the specified handler stays silent on
// every rejection path — so this is left intentionally silent instead of
// patched with ActionFailed the way the action-locked handlers in #873 were.
func (l *GameClientLink) registerShortcut(live *livePlayer, req clientpackets.RequestShortCutReg) {
	if live == nil {
		return
	}
	sc, ok := shortcut.NewRegistration(req.Slot, req.Page, shortcut.Type(req.Type), req.ID, req.CharacterType, func(id int32) int {
		return live.SkillLevel(int(id))
	})
	if !ok {
		return
	}
	// An item shortcut carries its etc item's shared reuse group from the
	// start, so the bar shows a cooldown shared with the group without a
	// relog.
	if sc.Type == shortcut.Item {
		if group, held := l.itemSharedReuseGroup(live.Inventory(), sc.ID); held {
			sc.SharedReuseGroup = group
		}
	}
	live.SendFrame(serverpackets.FrameShortCutRegister(l.serverShortcut(live, sc)))
	// An item no longer held, a recipe the book lacks or a macro the list
	// lacks still shows on the bar for this session, but is neither kept nor
	// saved: ShortCutRegister is answered before the integrity check drops
	// the entry.
	switch {
	case sc.Type == shortcut.Item && live.Inventory().ItemByObjectID(sc.ID) == nil:
		return
	case sc.Type == shortcut.Recipe && !live.RecipeBook().Has(int(sc.ID)):
		return
	case sc.Type == shortcut.Macro && !live.macros.Has(sc.ID):
		return
	}
	live.shortcuts.Register(sc)
	l.saveShortcut(live, sc, "register shortcut")
}

// deleteShortcut ignores a delete on a page outside the valid range, or for
// a slot the player has nothing in: it returns nothing. Same reasoning as
// registerShortcut above — silent rejection is intentional parity for a UI
// packet that doesn't lock client input.
func (l *GameClientLink) deleteShortcut(live *livePlayer, req clientpackets.RequestShortCutDel) {
	if live == nil || !shortcut.ValidDeletePage(req.Page) {
		return
	}
	sc, ok := live.shortcuts.Delete(req.Slot, req.Page)
	if !ok {
		return
	}
	l.shortcutDeleted(live, sc)
}

// deleteTargetShortcuts removes every shortcut of type typ pointing at id,
// as the bar loses an item that left the inventory or a recipe that left
// the book. It runs on live's queue.
func (l *GameClientLink) deleteTargetShortcuts(live *livePlayer, typ shortcut.Type, id int32) {
	if live.shortcuts == nil {
		return
	}
	for _, sc := range live.shortcuts.DeleteTarget(typ, id) {
		l.shortcutDeleted(live, sc)
	}
}

// shortcutDeleted finishes the deletion of sc, already taken off live's
// bar: it drops the row and tells the client. Deleting the shortcut of a
// shot still held also turns that shot's automatic use off. Every deletion
// then re-announces each shot still on automatic use.
func (l *GameClientLink) shortcutDeleted(live *livePlayer, sc shortcut.Shortcut) {
	if l.belongings.shortcuts != nil {
		slot, page, classIndex := sc.Slot, sc.Page, live.ClassIndex()
		l.holdRowWrite(live.ObjectID(), "delete shortcut", func(ctx context.Context, ownerID int32) error {
			return l.belongings.shortcuts.Delete(ctx, ownerID, classIndex, slot, page)
		})
	}
	if sc.Type == shortcut.Item {
		if inv := live.Inventory(); inv != nil {
			if inst := inv.ItemByObjectID(sc.ID); inst != nil && isShotItem(inv.Templates(), inst.TemplateID) && live.RemoveAutoSoulShot(inst.TemplateID) {
				live.SendFrame(serverpackets.FrameExAutoSoulShot(inst.TemplateID, false))
			}
		}
	}
	live.SendFrame(serverpackets.FrameShortCutDelete(sc.Slot, sc.Page))
	for _, shotID := range live.AutoSoulShotIDs() {
		live.SendFrame(serverpackets.FrameExAutoSoulShot(shotID, true))
	}
}

// isShotItem reports whether templateID is a soulshot, spiritshot or
// beast shot.
func isShotItem(templates *item.Table, templateID int32) bool {
	tmpl, ok := templates.Get(templateID)
	return ok && tmpl.EtcItem != nil && tmpl.EtcItem.Type == item.EtcItemShot
}

// refreshSkillShortcuts re-points every shortcut slot bound to skillID at its
// new level and resends each one, as a skill grant that refreshes shortcuts
// does: the reward-skill grant and the manual learn-a-skill acquisition both
// refresh them, so a skill upgrade there must not leave the shortcut bar
// showing the previous level.
func (l *GameClientLink) refreshSkillShortcuts(live *livePlayer, skillID, level int32) {
	if live == nil || live.shortcuts == nil {
		return
	}
	updated := live.shortcuts.RefreshSkillLevel(skillID, level)
	for _, sc := range updated {
		l.saveShortcut(live, sc, "refresh skill shortcut")
		live.SendFrame(serverpackets.FrameShortCutRegister(l.serverShortcut(live, sc)))
	}
}

// saveShortcut queues one shortcut row's write on the owner's persistence
// lane, held until it lands (holdRowWrite): the shortcut is registered in
// memory and ShortCutRegister sent first, so the client's reply never depends
// on the row landing. The write replaces the slot's row, so running it again
// leaves the same one. A row the columns cannot take is logged and given up:
// a client can name one at will, and held it would keep every later write of
// the character waiting until shutdown.
func (l *GameClientLink) saveShortcut(live *livePlayer, sc shortcut.Shortcut, op string) {
	if l.belongings.shortcuts == nil {
		return
	}
	classIndex := live.ClassIndex()
	l.holdRowWrite(live.ObjectID(), op, func(ctx context.Context, ownerID int32) error {
		err := l.belongings.shortcuts.Save(ctx, ownerID, classIndex, sc)
		if errors.Is(err, shortcut.ErrRowRefused) {
			l.log.Error().Err(err).Int32("object_id", ownerID).Msg(op + ": row given up")
			return nil
		}
		return err
	})
}

func (l *GameClientLink) serverShortcutList(live *livePlayer, shortcuts []shortcut.Shortcut) []serverpackets.Shortcut {
	out := make([]serverpackets.Shortcut, 0, len(shortcuts))
	for _, sc := range shortcuts {
		out = append(out, l.serverShortcut(live, sc))
	}
	return out
}

// itemSharedReuseGroup returns the shared reuse group of the item inv holds
// under objectID: its etc item's group, or -1 for any other item. held is
// false when inv holds no such item.
func (l *GameClientLink) itemSharedReuseGroup(inv *itemcontainer.Inventory, objectID int32) (group int32, held bool) {
	if inv == nil {
		return 0, false
	}
	inst := inv.ItemByObjectID(objectID)
	if inst == nil {
		return 0, false
	}
	tmpl, ok := l.itemTemplates.Get(inst.TemplateID)
	if !ok || tmpl.EtcItem == nil {
		return -1, true
	}
	return tmpl.EtcItem.SharedReuseGroup, true
}

// serverShortcut builds live's wire entry of sc. An item shortcut on an
// augmented weapon or armor piece carries its augmentation id; one on an
// etc item carries the reuse of the item's first skill.
func (l *GameClientLink) serverShortcut(live *livePlayer, sc shortcut.Shortcut) serverpackets.Shortcut {
	out := serverpackets.Shortcut{
		Slot:             sc.Slot,
		Page:             sc.Page,
		ID:               sc.ID,
		Type:             serverShortcutType(sc.Type),
		CharacterType:    sc.CharacterType,
		Level:            sc.Level,
		SharedReuseGroup: sc.SharedReuseGroup,
	}
	inv := live.Inventory()
	if sc.Type != shortcut.Item || inv == nil {
		return out
	}
	inst := inv.ItemByObjectID(sc.ID)
	if inst == nil {
		return out
	}
	tmpl, ok := inv.Templates().Get(inst.TemplateID)
	if !ok {
		return out
	}
	if tmpl.Kind != item.KindEtcItem {
		if aug, ok := inst.AugmentationValue(); ok {
			out.AugmentationID = aug.Attributes
		}
		return out
	}
	out.RemainingSeconds, out.ReuseSeconds = l.itemSkillReuse(live, tmpl.AttachedSkills)
	return out
}

// itemSkillReuse returns the whole seconds live's reuse timer for the first
// of an etc item's skills has left, and that skill's reuse delay in whole
// seconds. Both are zero when the item casts no skill or no timer was
// recorded for it; a timer that ran out still reports the delay.
func (l *GameClientLink) itemSkillReuse(live *livePlayer, skills []item.SkillRef) (remaining, reuse int32) {
	if l.skills == nil || len(skills) == 0 {
		return 0, 0
	}
	def, ok := l.skills.Definition(modelskill.Ref{ID: modelskill.ID(skills[0].ID), Level: int(skills[0].Level)})
	if !ok {
		return 0, 0
	}
	left, ok := live.SkillReuseRemaining(actorcast.ReuseKey(def), live.Now())
	if !ok {
		return 0, 0
	}
	return int32(left.Milliseconds() / 1000), int32(def.ReuseDelay / 1000)
}

func serverShortcutType(typ shortcut.Type) serverpackets.ShortcutType {
	switch typ {
	case shortcut.Item:
		return serverpackets.ShortcutItem
	case shortcut.Skill:
		return serverpackets.ShortcutSkill
	case shortcut.Action:
		return serverpackets.ShortcutAction
	case shortcut.Macro:
		return serverpackets.ShortcutMacro
	case shortcut.Recipe:
		return serverpackets.ShortcutRecipe
	default:
		return serverpackets.ShortcutNone
	}
}
