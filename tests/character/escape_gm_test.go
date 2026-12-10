package character

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/wire"
	xmldata "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// bootGameMasterUnstuck boots one game master in the world with the shipped
// escape skills. A zone covering the world is a boss zone the game master was
// let into when inBossZone.
func bootGameMasterUnstuck(t *testing.T, inBossZone bool) (*gameservertest.Server, int32) {
	t.Helper()
	data, err := xmldata.LoadAdminData(datapack.Path(t, "data", "xml"))
	if err != nil {
		t.Fatalf("load admin data: %v", err)
	}
	opts := []gameservertest.Option{
		gameservertest.WithCharacter("Newbie", 5, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithSkills(escapeSkills(t)),
		gameservertest.WithAdmin(data),
	}
	var boss *zone.Boss
	if inBossZone {
		form, err := zone.NewCuboid(-1000000, 1000000, -1000000, 1000000, -100000, 100000)
		if err != nil {
			t.Fatalf("build zone form: %v", err)
		}
		boss = zone.NewBoss(1, form)
		boss.InvadeWindow = 10 * time.Minute
		zones := zone.NewIndex()
		zones.Add(boss)
		opts = append(opts, gameservertest.WithZones(zones))
	}
	srv := gameservertest.Boot(t, opts...)
	objID := srv.SoleObjectID(t)
	if _, err := srv.DB.ExecContext(context.Background(), "UPDATE characters SET accesslevel = ? WHERE obj_Id = ?", lingerGMLevel, objID); err != nil {
		t.Fatalf("set access level: %v", err)
	}
	if boss != nil {
		boss.AllowEntry(objID, time.Minute)
	}
	enterWorld(t, srv.Client)
	drainQuiet(t, srv.Client)
	return srv, objID
}

// TestEscapeCommandAsGameMaster pins /unstuck (Escape.useUserCommand) for a
// game master: the cast of Escape: 1 second (2100) with neither the voice line
// nor the five-minute notice. The refusals bind a game master too: in a boss
// zone it is told to petition (1043) and nothing is cast.
func TestEscapeCommandAsGameMaster(t *testing.T) {
	t.Parallel()
	t.Run("instant escape", func(t *testing.T) {
		t.Parallel()
		srv, objID := bootGameMasterUnstuck(t, false)
		frames := userCommandFrames(t, srv.Client, cmdEscape)
		i := slices.IndexFunc(frames, func(f []byte) bool { return f[0] == serverpackets.OpcodeMagicSkillUse })
		if i < 0 {
			t.Fatalf("GM /unstuck = %x, want a MagicSkillUse", opcodes(frames))
		}
		r := wire.NewReader(frames[i][1:])
		caster, target, skill, level := r.ReadInt32(), r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
		if caster != objID || target != objID || skill != 2100 || level != 1 {
			t.Fatalf("MagicSkillUse = caster %d target %d skill %d/%d, want %d on itself, 2100/1", caster, target, skill, level, objID)
		}
		for _, f := range frames {
			if f[0] == serverpackets.OpcodePlaySound {
				t.Fatalf("GM /unstuck = %x, want no PlaySound", opcodes(frames))
			}
			if f[0] == serverpackets.OpcodeSystemMessage && parseSystemMessage(t, f).id == serverpackets.SystemMessageStuckTransportInFiveMinutes {
				t.Fatal("GM /unstuck sent the five-minute notice (809)")
			}
		}
	})
	t.Run("boss zone", func(t *testing.T) {
		t.Parallel()
		srv, _ := bootGameMasterUnstuck(t, true)
		frames := userCommandFrames(t, srv.Client, cmdEscape)
		if len(frames) != 1 || parseSystemMessage(t, frames[0]).id != serverpackets.SystemMessageNoUnstuckPleaseSendPetition {
			t.Fatalf("GM /unstuck in a boss zone = %x, want only 1043", opcodes(frames))
		}
	})
}
