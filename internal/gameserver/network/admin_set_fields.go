package network

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// adminRespawnDelay is how long //set class and //set sex keep their player
// off the grid before it comes back changed.
const adminRespawnDelay = 4 * time.Second

// adminSetClass answers //set class <id> for target: a value that is no
// number, or the id one past the last class, opens the class list; an id
// outside the classes answers nothing; a reserved id or target's own class
// is refused; any other class is taken through adminRespawn.
func (l *GameClientLink) adminSetClass(gm, target *livePlayer, value string, hasValue bool) {
	id, err := strconv.ParseInt(value, 10, 32)
	if !hasValue || err != nil || id == player.MaxClassID+1 {
		l.sendAdminFile(gm, "charclasses.htm")
		return
	}
	if id < 0 || id > player.MaxClassID {
		return
	}
	classID := int(id)
	onPlayer(gm, target, func() {
		if _, ok := player.ClassLevel(classID); !ok {
			sendText(gm, "You tried to set an invalid class for "+target.CharacterName()+".")
			return
		}
		className := player.ClassName(classID)
		if target.ClassID() == classID {
			sendText(gm, target.CharacterName()+" is already a(n) "+className+".")
			return
		}
		var tmpl *player.Template
		if l.templates != nil {
			tmpl, _ = l.templates.Get(classID)
		}
		if tmpl == nil {
			l.log.Error().Int32("object_id", target.ObjectID()).Int("class_id", classID).Msg("admin: //set class: no template loaded")
			return
		}
		l.adminRespawn(target, func() {
			if l.changeOccupation(target, classID, tmpl) && !target.SubclassActive() {
				l.setLiveBaseClass(target, classID, tmpl)
			}
		}, func() {
			l.storeLive(target)
			// The store reads the new class's maxima: their changes are
			// settled and reported here, ahead of the refreshes below.
			target.SettleMaxima()
			target.RefreshWeightPenalty()
			target.RefreshHennaStats()
			target.SendFrame(serverpackets.FrameHennaInfo(target.HennaSnapshot()))
		}, func() {
			sendText(gm, "You successfully set "+target.CharacterName()+" class to "+className+".")
		})
	})
}

// adminSetSex answers //set sex <male|female|etc> for target, the value
// read case-insensitively: target's own sex is refused, any other is taken
// through adminRespawn and stored.
func (l *GameClientLink) adminSetSex(gm, target *livePlayer, value string, hasValue bool) {
	sex, ok := parseAdminSex(value)
	if !hasValue || !ok {
		sendText(gm, "Usage: //set sex <sex>")
		return
	}
	name := strings.ToUpper(sex.String())
	onPlayer(gm, target, func() {
		if target.Sex() == sex {
			sendText(gm, target.CharacterName()+"'s sex is already defined as "+name+".")
			return
		}
		l.adminRespawn(target, func() { target.SetSex(sex) }, func() {
			l.storeCharacterEdit(target.ObjectID(), "store sex", func(ctx context.Context, s characterEditStore) error {
				return s.SetSex(ctx, target.ObjectID(), byte(sex))
			})
		}, func() {
			sendText(gm, "You successfully set "+target.CharacterName()+" gender to "+name+".")
		})
	})
}

// parseAdminSex reads a sex by its upper-cased name.
func parseAdminSex(value string) (player.Sex, bool) {
	switch strings.ToUpper(value) {
	case "MALE":
		return player.SexMale, true
	case "FEMALE":
		return player.SexFemale, true
	case "ETC":
		return player.SexEtc, true
	}
	return 0, false
}

// adminRespawn takes live, on its queue, off the grid in place drawn held,
// as a decay does: it stops what it does, forgets itself as its
// selection and is told it is gone. After adminRespawnDelay, on its queue
// again, change runs, live comes back on the grid, settle runs, live and
// the players around it see it no longer held, its client is released, and
// done runs. A live that left the world meanwhile drops it all with its
// queue.
func (l *GameClientLink) adminRespawn(live *livePlayer, change, settle, done func()) {
	live.abortAll(false)
	live.StartAbnormalEffect(modelskill.AbnormalHold2)
	live.BroadcastAbnormalEffect()
	if live.Target() == world.Tracked(live) {
		live.forgetTarget(live)
	}
	live.SendFrame(serverpackets.FrameDeleteObject(live.ObjectID(), live.seated()))
	l.leaveGrid(live)
	live.after(adminRespawnDelay, func() {
		if live.detached() {
			return
		}
		change()
		l.rejoinGrid(live)
		settle()
		l.broadcastCharacterInfo(live)
		live.StopAbnormalEffect(modelskill.AbnormalHold2)
		live.BroadcastAbnormalEffect()
		live.SendFrame(serverpackets.FrameActionFailed())
		done()
	})
}

// storeLive saves live's character row, position, subclasses and skill state at once,
// on its persistence lane, as an autosave does.
func (l *GameClientLink) storeLive(live *livePlayer) {
	if l.roster == nil {
		return
	}
	charState := live.saveState()
	var skillState skillstate.SaveState
	if l.skills != nil {
		skillState = l.skills.SaveState(live.Character)
	}
	roster, skills, worker, log := l.roster, l.skills, l.persist, l.log
	if !worker.Enqueue(live.ObjectID(), func() {
		worker.WriteHeld(charState.ID)
		ctx, cancel := context.WithTimeout(context.Background(), autosaveSaveTimeout)
		defer cancel()
		if err := roster.Save(ctx, charState); err != nil {
			log.Error().Err(err).Int32("object_id", charState.ID).Msg("admin: store player")
		}
		if skills == nil {
			return
		}
		if err := saveSkillState(ctx, worker, skills, charState.ID, skillState); err != nil {
			log.Error().Err(err).Int32("object_id", charState.ID).Msg("admin: store skill state")
		}
	}) {
		log.Error().Int32("object_id", live.ObjectID()).Msg("admin: store player: persistence closed")
	}
}

// adminSetName answers //set name <name>: a selected player is renamed,
// see adminRenamePlayer; a selected NPC takes the name and the players
// around it see it; anything else is the wrong target.
func (l *GameClientLink) adminSetName(gm *livePlayer, name string, hasName bool) {
	if !hasName {
		sendText(gm, "Usage: //set name <name>")
		return
	}
	if target, isPlayer := adminSelectedPlayer(gm); isPlayer {
		l.adminRenamePlayer(gm, target, name)
		return
	}
	selected := gm.Target()
	inst, info, ok := adminNPC(selected)
	if !ok {
		gm.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageInvalidTarget))
		return
	}
	inst.SetName(name)
	l.broadcastNPCInfo(selected, info)
	sendText(gm, "You successfully set your target's name to "+inst.Name()+".")
}

// adminRenamePlayer renames target to name for gm. A name that is not 1
// to 16 ASCII letters or digits, an NPC's name or a character's, online
// or not, or one a character creation is taking, is refused with
// INCORRECT_NAME_TRY_AGAIN. Otherwise target takes the name, is found by it
// from then on, shows it to itself and the players around it, and is
// stored before gm is told. The name is checked and stored on gm's
// connection goroutine, off every queue (deferLookup).
func (l *GameClientLink) adminRenamePlayer(gm, target *livePlayer, name string) {
	if !shortNamePattern.MatchString(name) || l.npcNamed(name) {
		gm.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageIncorrectNameTryAgain))
		return
	}
	gm.deferLookup(func(ctx context.Context) {
		if !l.renamePlayer(ctx, gm, target, name) {
			onLive(gm, func() {
				gm.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageIncorrectNameTryAgain))
			})
		}
	})
}

// reserveName holds name against character creation and other renames
// until release is called, reporting false when one of them holds it. A
// link with no roster creates no characters, so it holds nothing.
func (l *GameClientLink) reserveName(name string) (release func(), ok bool) {
	if l.roster == nil {
		return func() {}, true
	}
	return l.roster.ReserveName(name)
}

// npcNamed reports whether an NPC template is named name, matched
// case-insensitively.
func (l *GameClientLink) npcNamed(name string) bool {
	if l.npcs == nil {
		return false
	}
	_, ok := l.npcs.GetByName(name)
	return ok
}

// characterNamed reports whether a character is named name. A lookup that
// cannot answer is logged and counts as named, so the rename is refused.
func (l *GameClientLink) characterNamed(ctx context.Context, name string) bool {
	if l.characterEdits == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, characterLookupTimeout)
	defer cancel()
	taken, err := l.characterEdits.NameTaken(ctx, name)
	if err != nil {
		l.log.Error().Err(err).Str("name", name).Msg("admin: //set name: check name")
		return true
	}
	return taken
}

// renamePlayer names target name for gm, here on gm's connection goroutine
// under ctx: target's name index entry changes on its queue, then its
// stored name here, then its clan roster row and what it shows on its
// queue, which tells gm. It reports false when the name is refused: one a
// character has, one another online player holds, or one it cannot store,
// which target takes back. The name is held from before the check until
// the rename is over, so no character creation takes it in between. A
// target leaving the world before it takes the name drops the rename
// unrun.
func (l *GameClientLink) renamePlayer(ctx context.Context, gm, target *livePlayer, name string) bool {
	release, ok := l.reserveName(name)
	if !ok {
		return false
	}
	defer release()
	if l.characterNamed(ctx, name) {
		return false
	}
	var old string
	reindexed, ran := false, false
	onQueue(target.Queue(), func() {
		if target.detached() {
			return
		}
		ran = true
		old = target.CharacterName()
		reindexed = l.reindexPlayer(target, name)
	})
	switch {
	case !ran:
		return true
	case !reindexed:
		return false
	}
	if !l.storeName(ctx, target.ObjectID(), name) {
		onQueue(target.Queue(), func() {
			if !target.detached() && !l.reindexPlayer(target, old) {
				l.log.Error().Int32("object_id", target.ObjectID()).Str("name", old).Msg("admin: //set name: take back name")
			}
		})
		return false
	}
	// Stored, the name is target's even when it left meanwhile.
	onQueue(target.Queue(), func() {
		if cl, ok := l.clanService().ClanOf(target.Character); ok {
			cl.RefreshName(target.ObjectID(), name)
		}
		if !target.detached() {
			l.broadcastCharacterInfo(target)
			l.storeLive(target)
		}
		sendText(gm, "You successfully set your target's name to "+name+".")
	})
	return true
}

// reindexPlayer names live name together with its name index entry,
// refusing a name another online player holds.
func (l *GameClientLink) reindexPlayer(live *livePlayer, name string) bool {
	rename := func() { live.SetName(name) }
	if l.world == nil {
		rename()
		return true
	}
	return l.world.RenamePlayer(live.ObjectID(), name, rename)
}

// storeName writes objectID's stored name now rather than on its
// persistence lane: character creation looks names up in the database, so
// the name is taken there before the rename is reported. No save queued on
// the lane writes the name, so none can undo it. A failed write is logged
// and reported.
func (l *GameClientLink) storeName(ctx context.Context, objectID int32, name string) bool {
	if l.characterEdits == nil {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, characterWriteTimeout)
	defer cancel()
	if err := l.characterEdits.SetName(ctx, objectID, name); err != nil {
		l.log.Error().Err(err).Int32("object_id", objectID).Str("name", name).Msg("admin: //set name: store name")
		return false
	}
	return true
}

// adminNPC resolves obj as an NPC: its instance, whose name and title an
// admin may change, and its NpcInfo view.
func adminNPC(obj world.Tracked) (*npc.Instance, func() serverpackets.NPCInfoSnapshot, bool) {
	switch o := obj.(type) {
	case *npc.Folk:
		return o.Instance, o.NPCInfoSnapshot, true
	case *npc.Hostile:
		return o.Instance, o.NPCInfoSnapshot, true
	case *npc.Decoration:
		return o.Instance, o.NPCInfoSnapshot, true
	}
	return nil, nil, false
}

// broadcastNPCInfo shows every player that knows obj its NpcInfo again.
func (l *GameClientLink) broadcastNPCInfo(obj world.Tracked, info func() serverpackets.NPCInfoSnapshot) {
	if l.world == nil {
		return
	}
	broadcastFrame(func() wire.Frame {
		s := info()
		l.addNPCLevel(obj, &s)
		l.addNPCCrest(obj, &s)
		return serverpackets.FrameNPCInfo(s)
	}, func(send func(frameReceiver)) {
		for o := range l.world.KnownPlayers(obj) {
			if receiver, ok := o.(frameReceiver); ok {
				send(receiver)
			}
		}
	})
}
