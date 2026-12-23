package clan

import (
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestSealOfRulerDismountsFormerLord has the lord of Gludio Castle ride a
// wyvern as the founder's Seal of Ruler takes the castle (Castle.engrave,
// setOwner, Siege.midVictory): the lord hears the engraving, then is
// dismounted, then takes its new siege state. It neither sees Knights'
// clan header nor hears the victory music, which the founder does.
func TestSealOfRulerDismountsFormerLord(t *testing.T) {
	t.Parallel()
	w := engraveWorld(t)
	gludio, artifactID := gludioSiege(t, w)
	gludio.Start()
	startInWorld(t, w.leader)
	startInWorld(t, w.member)
	obj, ok := w.srv.State.Player(w.memberID)
	if !ok {
		t.Fatal("the lord is not in the world")
	}
	lord, ok := obj.(interface {
		Mount(npcID, controlItemID int32) bool
		MountType() int32
	})
	if !ok || !lord.Mount(wyvernNPCID, 1) || lord.MountType() != player.MountTypeWyvern {
		t.Fatal("the lord does not ride a wyvern")
	}
	drainFrames(t, w.leader)
	w.leader.Send(encodeAction(artifactID, w.at))
	drainFrames(t, w.leader)
	w.leader.Send(encodeRequestMagicSkillUse(sealOfRulerID))
	drainFrames(t, w.leader)
	drainFrames(t, w.member)

	w.srv.Advance(t, 181*time.Second)
	if got := gludio.Castle().OwnerID(); got != knightsClanID {
		t.Fatalf("Gludio owner = %#x, want Knights", got)
	}
	if got := lord.MountType(); got != 0 {
		t.Fatalf("the former lord's mount type = %d, want none", got)
	}
	frames := drainFrames(t, w.member)
	ops := opcodes(frames)
	notice := slices.IndexFunc(frames, func(f []byte) bool {
		if f[0] != serverpackets.OpcodeSystemMessage {
			return false
		}
		id, _ := sysMsg(t, f)
		return id == siege.MsgClanEngravedRuler
	})
	ride := slices.IndexFunc(frames, func(f []byte) bool {
		if f[0] != serverpackets.OpcodeRide {
			return false
		}
		r := wire.NewReader(f[1:])
		return r.ReadInt32() == w.memberID && r.ReadInt32() == 0
	})
	if notice < 0 || ride < notice {
		t.Fatalf("the former lord got %x: engraving at %d, dismount at %d; want the engraving first", ops, notice, ride)
	}
	if ops[len(ops)-1] != serverpackets.OpcodeUserInfo {
		t.Fatalf("the former lord got %x, want its siege state's UserInfo last", ops)
	}
	if slices.Contains(ops, serverpackets.OpcodePledgeShowInfoUpdate) || slices.Contains(ops, serverpackets.OpcodePlaySound) {
		t.Fatalf("the former lord got %x, want neither the clan header nor the music", ops)
	}
	founder := opcodes(drainFrames(t, w.leader))
	if header := slices.Index(founder, serverpackets.OpcodePledgeShowInfoUpdate); header < 0 || header+1 >= len(founder) || founder[header+1] != serverpackets.OpcodePlaySound {
		t.Fatalf("the founder got %x, want the clan header, then the music", founder)
	}
}
