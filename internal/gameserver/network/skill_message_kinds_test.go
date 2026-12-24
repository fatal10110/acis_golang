package network

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	handlerskill "github.com/fatal10110/acis_golang/internal/gameserver/handler/skill"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// unknownSkillMessage is a kind of skill message the sender has no case for.
type unknownSkillMessage struct{ handlerskill.Message }

func TestSendSkillHandlerResultLogsUnknownMessage(t *testing.T) {
	var log bytes.Buffer
	frames := &testsupport.FrameCapture{}
	live := newTestLivePlayer(t, 1, frames)
	l := newBareGameClientLink(t, GameClientLinkConfig{World: world.New(), Log: zerolog.New(&log)})

	l.sendSkillHandlerResult(live, actorcast.EffectResult{Messages: []handlerskill.Message{
		unknownSkillMessage{}, handlerskill.AttackFailedMessage{},
	}})

	if got := log.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, "unknownSkillMessage") {
		t.Fatalf("log = %q, want one entry naming the unknown kind", got)
	}
	got := frames.Frames()
	if len(got) != 1 {
		t.Fatalf("frame count = %d, want the known message alone", len(got))
	}
	assertStaticSystemMessageFrame(t, got[0], serverpackets.SystemMessageAttackFailed)
}

// TestChanceMessagesReachOnlyThePlayerCaster pins who hears of a refused or
// activated proc: the player casting it, never a summon's owner, and nobody
// for an NPC. None of them is an unknown kind.
func TestChanceMessagesReachOnlyThePlayerCaster(t *testing.T) {
	def := &modelskill.Definition{ID: 5, Level: 2}
	messages := []handlerskill.Message{
		handlerskill.ChanceWeaponNotAllowed{Skill: def},
		handlerskill.WeaponSkillActivated{Skill: def},
		handlerskill.ChanceConditionFailed{Skill: def, Clause: modelskill.ConditionClause{MessageID: serverpackets.SystemMessageInvalidTarget}},
	}
	var log bytes.Buffer
	frames := &testsupport.FrameCapture{}
	state := world.New()
	live := newTestLivePlayer(t, 1, frames)
	state.AddPlayer(live)
	l := newBareGameClientLink(t, GameClientLinkConfig{World: state, Log: zerolog.New(&log)})
	servitor, err := summon.NewServitor(summon.ServitorConfig{
		ObjectID:       2,
		Owner:          live,
		NPCID:          1,
		OwnerInventory: live.Inventory(),
		Stats:          summon.CombatStats{MaxHP: 100, MaxMP: 100},
	})
	if err != nil {
		t.Fatalf("NewServitor() error: %v", err)
	}

	l.sendSkillHandlerResult(nil, actorcast.EffectResult{Messages: messages})
	l.sendSummonSkillResult(servitor, actorcast.EffectResult{Messages: messages})
	if got := frames.Frames(); len(got) != 0 {
		t.Fatalf("frame count = %d, want none for an NPC's or a summon's proc", len(got))
	}

	l.sendSkillHandlerResult(live, actorcast.EffectResult{Messages: messages})
	got := frames.Frames()
	if len(got) != 3 {
		t.Fatalf("frame count = %d, want one per message", len(got))
	}
	for i, id := range []int{serverpackets.SystemMessageS1CannotBeUsed, serverpackets.SystemMessageS1HasBeenActivated, serverpackets.SystemMessageInvalidTarget} {
		assertSystemMessageIDFrame(t, got[i], id)
	}
	if log.Len() != 0 {
		t.Fatalf("log = %q, want none", log.String())
	}
}
