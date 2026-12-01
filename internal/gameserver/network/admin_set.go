package network

import (
	"context"
	"strconv"

	"github.com/fatal10110/acis_golang/internal/commons/textfmt"
	"github.com/fatal10110/acis_golang/internal/commons/wire"
	handleradmin "github.com/fatal10110/acis_golang/internal/gameserver/handler/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
)

// characterEditStore stores the character fields admin commands change at
// once rather than with the character's next save.
type characterEditStore interface {
	SetNoble(ctx context.Context, objectID int32, noble bool) error
	SetSex(ctx context.Context, objectID int32, sex byte) error
	SetName(ctx context.Context, objectID int32, name string) error
	// NameTaken reports whether a character, online or not, is named name,
	// matched case-insensitively.
	NameTaken(ctx context.Context, name string) (bool, error)
}

// adminSet answers //set <field> [value] for gm's selection, gm itself
// without one. //set access is adminSetAccess; the other fields change a
// selected player and tell gm, and a selection that is no player answers
// nothing on purpose: a chat command leaves no client action
// pending. A missing or malformed value answers the field's usage.
// //set access is refused to a game master without the rights to
// admin_set_access, or admin_set while the table does not list it.
// //set name and //set title also name a selected NPC; see
// admin_set_fields.go.
func (l *GameClientLink) adminSet(gm *livePlayer, line string) {
	args := handleradmin.Args(line)
	if len(args) == 0 {
		sendText(gm, "Usage: //set <access|class|color|exp|karma|level>")
		sendText(gm, "Usage: //set <name|noble|rec|sex|sp|tcolor|title>")
		return
	}
	field, values := args[0], args[1:]
	value, hasValue := "", len(values) > 0
	if hasValue {
		value = values[0]
	}
	if field == "access" {
		// //set access answers to its own command word, not to admin_set
		// alone (parity exception #5155).
		if !l.admin.HasAccessOr(adminSetAccessCommand, "admin_set", gm.accessLevel()) {
			sendText(gm, adminChatEntry.refusal)
			l.log.Warn().Str("player", gm.CharacterName()).Str("command", adminSetAccessCommand).Msg("admin: " + adminChatEntry.logText)
			return
		}
		l.adminSetAccess(gm, values)
		return
	}
	target, isPlayer := adminSelectedPlayer(gm)
	edit := func(fn func()) {
		if isPlayer {
			onPlayer(gm, target, fn)
		}
	}
	switch field {
	case "class":
		if isPlayer {
			l.adminSetClass(gm, target, value, hasValue)
		}
	case "sex":
		if isPlayer {
			l.adminSetSex(gm, target, value, hasValue)
		}
	case "name":
		l.adminSetName(gm, value, hasValue)
	case "color":
		edit(func() {
			color, err := textfmt.DecodeInt32("0x" + value)
			if !hasValue || err != nil {
				sendText(gm, "Usage: //set color <number>")
				return
			}
			target.SetColors(color, target.TitleColor())
			l.broadcastCharacterInfo(target)
			sendText(gm, "You successfully set color name of "+target.CharacterName()+".")
		})
	case "tcolor":
		edit(func() {
			// The color is read from the 17th character of the command on,
			// the space before the value included, which no hexadecimal
			// number parses: the usage answers every time.
			color, ok := int32(0), false
			if len(line) >= len("admin_set tcolor") {
				var err error
				color, err = textfmt.DecodeInt32("0x" + line[len("admin_set tcolor"):])
				ok = err == nil
			}
			if !ok {
				sendText(gm, "Usage: //set tcolor <number>")
				return
			}
			target.SetColors(target.NameColor(), color)
			l.broadcastCharacterInfo(target)
			sendText(gm, "You successfully set title color name of "+target.CharacterName()+".")
		})
	case "exp":
		edit(func() {
			exp, err := strconv.ParseInt(value, 10, 64)
			if !hasValue || err != nil {
				sendText(gm, "Usage: //set exp <number>")
				return
			}
			l.setExp(target, exp)
			l.broadcastCharacterInfo(target)
			sendText(gm, "You successfully set "+target.CharacterName()+"'s XP to "+strconv.FormatInt(exp, 10)+".")
		})
	case "karma":
		edit(func() {
			karma, ok := textfmt.ParseInt32(value)
			if !ok {
				sendText(gm, "Usage: //set karma <number>")
				return
			}
			if karma < 0 {
				sendText(gm, "The karma value must be greater or equal to 0.")
				return
			}
			target.SetKarma(int(karma))
			sendText(gm, "You successfully set "+target.CharacterName()+"'s karma to "+strconv.Itoa(int(karma))+".")
		})
	case "level":
		edit(func() {
			level, ok := textfmt.ParseInt32(value)
			if !ok {
				sendText(gm, "Usage: //set level <number>")
				return
			}
			if l.levels == nil {
				sendText(gm, "Invalid used level for //set level.")
				return
			}
			row, ok := l.levels.Level(int(level))
			if !ok {
				sendText(gm, "Invalid used level for //set level.")
				return
			}
			l.setExp(target, row.RequiredExpToLevelUp)
			sendText(gm, "You successfully set "+target.CharacterName()+"'s level to "+strconv.Itoa(int(level))+".")
		})
	case "noble":
		edit(func() {
			l.toggleNoble(target)
			sendText(gm, "You have modified "+target.CharacterName()+"'s noble status.")
		})
	case "rec":
		edit(func() {
			rec, ok := textfmt.ParseInt32(value)
			if !ok {
				sendText(gm, "Usage: //set rec <number>")
				return
			}
			target.SetRecommendationsHave(int(rec))
			l.broadcastCharacterInfo(target)
			sendText(gm, "You successfully set "+target.CharacterName()+" to "+strconv.Itoa(int(rec))+".")
		})
	case "sp":
		edit(func() {
			sp, ok := textfmt.ParseInt32(value)
			if !ok {
				sendText(gm, "Usage: //set sp <number>")
				return
			}
			l.setSP(target, sp)
			l.broadcastCharacterInfo(target)
			sendText(gm, "You successfully set "+target.CharacterName()+"'s SP to "+strconv.Itoa(int(sp))+".")
		})
	case "title":
		l.adminSetTitle(gm, value, hasValue)
	default:
		sendText(gm, "Usage: //set access|class|color|exp|karma")
		sendText(gm, "Usage: //set level|name|rec|sex|sp|tcolor|title")
	}
}

// setExp brings live's experience to exp, on live's queue: a gain is
// earned and a loss taken away, each telling live as a reward or a loss
// does. The difference wraps as 64-bit arithmetic does, and a wrapped loss
// takes nothing away.
func (l *GameClientLink) setExp(live *livePlayer, exp int64) {
	switch cur := live.ProgressionValues().Exp; {
	case cur < exp:
		live.AddExpAndSp(exp-cur, 0)
	case cur > exp:
		live.RemoveExpAndSp(l.levels, live.Template(), cur-exp, 0)
	}
}

// setSP brings live's SP to sp as setExp brings its experience, the
// difference wrapping as 32-bit arithmetic does.
func (l *GameClientLink) setSP(live *livePlayer, sp int32) {
	switch cur := int32(live.ProgressionValues().SP); {
	case cur < sp:
		live.AddExpAndSp(0, int(sp-cur))
	case cur > sp:
		live.RemoveExpAndSp(l.levels, live.Template(), 0, int(cur-sp))
	}
}

// adminSetTitle answers //set title <title>: a selected player, gm itself
// without one, takes the title's first word, and it and the players around
// it see it. A selected NPC takes the word untrimmed.
func (l *GameClientLink) adminSetTitle(gm *livePlayer, title string, hasTitle bool) {
	if !hasTitle {
		sendText(gm, "Usage: //set title <title>")
		return
	}
	target, ok := adminSelectedPlayer(gm)
	if !ok {
		if inst, info, isNPC := adminNPC(gm.Target()); isNPC {
			inst.SetTitle(title)
			l.broadcastNPCInfo(gm.Target(), info)
			sendText(gm, "You successfully set your target's title to "+inst.Title()+".")
			return
		}
		gm.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageInvalidTarget))
		return
	}
	onPlayer(gm, target, func() {
		title := player.CutTitle(title)
		target.SetTitle(title)
		l.broadcastTitleInfo(target)
		sendText(gm, "You successfully set your target's title to "+title+".")
	})
}

// broadcastTitleInfo shows live its new title in its UserInfo, then shows
// it and every player around it the title over its head.
func (l *GameClientLink) broadcastTitleInfo(live *livePlayer) {
	live.SendFrame(serverpackets.FrameUserInfo(l.userInfoSnapshot(live)))
	id, title := live.ObjectID(), live.Title()
	l.broadcastLiveFrame(live, func() wire.Frame { return serverpackets.FrameTitleUpdate(id, title) })
}

// toggleNoble makes live a noble, or no longer one, on live's queue: the
// noble skills come or go with it, live gets its new skill list and
// UserInfo, and the status is stored at once.
func (l *GameClientLink) toggleNoble(live *livePlayer) {
	noble := !live.IsNoble()
	if noble {
		if l.skills != nil {
			if err := l.skills.GrantTransientSkills(live.Character, modelskill.NobleSkills()); err != nil {
				l.log.Error().Err(err).Int32("object_id", live.ObjectID()).Msg("admin: give noble skills")
			}
		}
	} else if l.skills != nil {
		for _, ref := range modelskill.NobleSkills() {
			l.removeLiveSkill(live, int(ref.ID), false)
		}
	}
	live.SetNoble(noble)
	live.SendFrame(serverpackets.FrameSkillList(skillListEntries(live.Character, l.skills)))
	live.SendFrame(serverpackets.FrameUserInfo(l.userInfoSnapshot(live)))
	l.storeCharacterEdit(live.ObjectID(), "store noble", func(ctx context.Context, s characterEditStore) error {
		return s.SetNoble(ctx, live.ObjectID(), noble)
	})
}

// storeCharacterEdit runs write on objectID's persistence lane, ahead of
// any save its logout queues after; what fails is logged under what.
func (l *GameClientLink) storeCharacterEdit(objectID int32, what string, write func(context.Context, characterEditStore) error) {
	if l.characterEdits == nil {
		return
	}
	store := l.characterEdits
	l.enqueueCharacterWrite(objectID, what, func(ctx context.Context) error { return write(ctx, store) }, nil)
}

// enqueueCharacterWrite runs write on objectID's persistence lane, ahead of
// any save its logout queues after, under characterWriteTimeout. A failed
// write is logged under what, a closed lane as well; either then runs
// failed, when given.
func (l *GameClientLink) enqueueCharacterWrite(objectID int32, what string, write func(context.Context) error, failed func()) {
	log, held := l.log, l.charSaves
	if !l.persist.Enqueue(objectID, func() {
		// A save an earlier session's end could not land goes first, so
		// its later retry cannot undo this write.
		held.WriteAhead(objectID)
		ctx, cancel := context.WithTimeout(context.Background(), characterWriteTimeout)
		defer cancel()
		if err := write(ctx); err != nil {
			log.Error().Err(err).Int32("object_id", objectID).Msg(what)
			if failed != nil {
				failed()
			}
		}
	}) {
		log.Error().Int32("object_id", objectID).Msg(what + ": persistence closed")
		if failed != nil {
			failed()
		}
	}
}
