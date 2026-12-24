package pets

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// These tests pin the whole frame sequence of one cast, start to finish, for
// each way a cast is driven. Reference: CreatureCast.doCast
// (CreatureCast.java:102-169: initial MP, MagicSkillUse, USE_S1 without an
// item, gauge), onMagicLaunch (:171-236: recheck, one target resolution,
// MagicSkillLaunched) and onMagicHitTimer (:242-294: final MP, a player's
// summon targets republished, then the skill), after PlayableCast.doCast
// (PlayableCast.java:46-63) took a carrying item.

const (
	orderPotionID    = 1060 // an ItemSkills potion carrying orderPotionSkill
	orderPotionSkill = 2031
	orderCastTime    = time.Second
)

// The system messages of a cast, as frameNames names them.
var (
	useS1   = fmt.Sprintf("SystemMessage %d", serverpackets.SystemMessageUseS1)
	cantSee = fmt.Sprintf("SystemMessage %d", serverpackets.SystemMessageCantSeeTarget)
)

// orderBuff is a costed buff on one target in sight of its caster, whose
// effect shows an icon and so sends frames of its own when it lands.
func orderBuff(id modelskill.ID) modelskill.Definition {
	return modelskill.Definition{
		ID: id, Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetOne,
		SkillType: "BUFF", CastRange: 600, Radius: 150,
		StaticHitTime: true, HitTime: 500, StaticReuse: true,
		MPInitialConsume: 1, MPConsume: 2,
		Effects: []modelskill.EffectTemplate{{Name: "Buff", Time: 60, Icon: true}},
	}
}

// bootOrderCaster brings the owner in knowing petBuffSkill and holding
// orderPotionID, with the wolf out and targeted.
func bootOrderCaster(t *testing.T, geo *sightGeo) (h *petWorld, pet *summon.Actor, potion int32) {
	t.Helper()
	db := sqltest.SharedDB(t)
	skills := skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), modelskill.NewTable([]modelskill.Definition{
		{
			ID: summonCreatureID, Level: 1, Activation: modelskill.ActivationActive, Target: modelskill.TargetSelf,
			SkillType: "SUMMON_CREATURE", StaticHitTime: true, StaticReuse: true,
		},
		orderBuff(petBuffSkill), orderBuff(orderPotionSkill),
	}), gamesql.NewCharacterSkillStore(db))
	srv := bootPets(t, gameservertest.WithSkills(skills), gameservertest.WithGeo(geo))
	ownerID := srv.SoleObjectID(t)
	h = &petWorld{srv: srv, client: srv.Client, ownerID: ownerID, collarID: srv.GiveItem(t, ownerID, wolfCollarID, 1), seeded: map[int32][]int32{}}
	potion = srv.GiveItem(t, ownerID, orderPotionID, 5)
	if err := srv.KnownSkills.SetKnownSkill(context.Background(), ownerID, 0, petBuffSkill, 1); err != nil {
		t.Fatalf("seed known skill %d: %v", petBuffSkill, err)
	}
	startInWorld(t, srv.Client)
	pet, _ = h.spawnWolf(t)
	selectPet(t, h.client, pet)
	drainUntilQuiet(t, h.client)
	return h, pet, potion
}

// frameNames names each of frames by its packet and, where it has one, the
// object or system message it is about.
func frameNames(t *testing.T, frames [][]byte, objects map[int32]string) []string {
	t.Helper()
	names := map[byte]string{
		serverpackets.OpcodeStatusUpdate:       "StatusUpdate",
		serverpackets.OpcodeMagicSkillUse:      "MagicSkillUse",
		serverpackets.OpcodeMagicSkillLaunched: "MagicSkillLaunched",
		serverpackets.OpcodeMagicSkillCanceled: "MagicSkillCanceled",
	}
	out := make([]string, 0, len(frames))
	for _, frame := range frames {
		r := wire.NewReader(frame[1:])
		switch op := frame[0]; op {
		case serverpackets.OpcodeSystemMessage:
			out = append(out, fmt.Sprintf("SystemMessage %d", r.ReadInt32()))
		case serverpackets.OpcodeSetupGauge:
			out = append(out, "SetupGauge")
		case serverpackets.OpcodeActionFailed:
			out = append(out, "ActionFailed")
		case serverpackets.OpcodePetStatusUpdate:
			out = append(out, "PetStatusUpdate")
		case serverpackets.OpcodePartySpelled:
			out = append(out, "PartySpelled")
		case serverpackets.OpcodeExtended:
			if sub := r.ReadUint16(); sub != serverpackets.OpcodeExUseSharedGroupItem {
				out = append(out, fmt.Sprintf("extended %#x", sub))
				continue
			}
			out = append(out, "ExUseSharedGroupItem")
		case serverpackets.OpcodeMagicSkillLaunched:
			caster := r.ReadInt32()
			r.ReadInt32()
			r.ReadInt32()
			name := "MagicSkillLaunched " + objects[caster] + " on"
			for range r.ReadInt32() {
				name += " " + objects[r.ReadInt32()]
			}
			out = append(out, name)
		default:
			if name, ok := names[op]; ok {
				out = append(out, name+" "+objects[r.ReadInt32()])
				continue
			}
			out = append(out, fmt.Sprintf("%#x", op))
		}
	}
	return out
}

func requireFrameNames(t *testing.T, frames [][]byte, objects map[int32]string, want []string) {
	t.Helper()
	if got := frameNames(t, frames, objects); !slices.Equal(got, want) {
		t.Fatalf("frames =\n%q\nwant\n%q", got, want)
	}
}

// TestPlayerCastFrameOrder casts the same buff on the wolf from the skill bar
// and from a potion.
func TestPlayerCastFrameOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		item  bool
		blind bool
		want  []string
	}{
		{name: "skill", want: []string{
			"StatusUpdate owner", "MagicSkillUse owner", useS1, "SetupGauge",
			"MagicSkillLaunched owner on pet", "StatusUpdate owner", "PetStatusUpdate", "PartySpelled",
		}},
		{name: "item", item: true, want: []string{
			"ExUseSharedGroupItem", "StatusUpdate owner", "MagicSkillUse owner", "SetupGauge",
			"MagicSkillLaunched owner on pet", "StatusUpdate owner", "PetStatusUpdate", "PartySpelled",
		}},
		{name: "skill refused at launch", blind: true, want: []string{
			"StatusUpdate owner", "MagicSkillUse owner", useS1, "SetupGauge",
			cantSee, "MagicSkillCanceled owner", "ActionFailed",
		}},
		{name: "item refused at launch", item: true, blind: true, want: []string{
			"ExUseSharedGroupItem", "StatusUpdate owner", "MagicSkillUse owner", "SetupGauge",
			cantSee, "MagicSkillCanceled owner", "ActionFailed",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			geo := &sightGeo{}
			h, pet, potion := bootOrderCaster(t, geo)

			if tc.item {
				h.client.Send(clientwire.UseItem(potion, false))
			} else {
				h.client.Send(encodeRequestMagicSkillUse(petBuffSkill))
			}
			frames := readUntilOpcode(t, h.client, serverpackets.OpcodeSetupGauge, "cast start")
			geo.blind.Store(tc.blind)
			h.srv.Advance(t, orderCastTime)
			frames = append(frames, drainFrames(t, h.client)...)

			requireFrameNames(t, frames, map[int32]string{h.ownerID: "owner", pet.ObjectID(): "pet"}, tc.want)
		})
	}
}

// TestMonsterCastFrameOrder has a monster cast the buff on the wolf.
func TestMonsterCastFrameOrder(t *testing.T) {
	t.Parallel()
	h, pet, _ := bootOrderCaster(t, &sightGeo{})
	caster, aiCtl := h.srv.SpawnCastingHostileNPC(t, &npc.Template{
		ID: 100, TemplateID: 100, Type: "Monster", Level: 1, HPMax: 1_000_000, MPMax: 100, PAtk: 10,
		AtkSpd: 300, RunSpeed: 120, WalkSpeed: 60, CollisionRadius: 8, CollisionHeight: 20,
	}, modelskill.NewTable([]modelskill.Definition{orderBuff(petBuffSkill)}))
	drainUntilQuiet(t, h.client)

	if !caster.Queue().Post(func() { aiCtl.Cast(pet, modelskill.Ref{ID: petBuffSkill, Level: 1}) }) {
		t.Fatal("post monster cast: queue closed")
	}
	h.srv.Advance(t, orderCastTime)

	requireFrameNames(t, drainFrames(t, h.client), map[int32]string{caster.ObjectID(): "monster", pet.ObjectID(): "pet"},
		[]string{"MagicSkillUse monster", "MagicSkillLaunched monster on pet", "PartySpelled"})
}

// TestPetCastFrameOrder has the wolf cast on the monster its owner targets,
// paid at its hit and refused at its launch.
func TestPetCastFrameOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		blind bool
		want  []string
	}{
		{name: "paid", want: []string{
			"PetStatusUpdate", "MagicSkillUse pet", useS1, "ActionFailed",
			"MagicSkillLaunched pet on monster", "PetStatusUpdate",
		}},
		{name: "refused at launch", blind: true, want: []string{
			"PetStatusUpdate", "MagicSkillUse pet", useS1, "ActionFailed",
			cantSee, "MagicSkillCanceled pet",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			strike := wolfStrike()
			strike.SkillType = "DUMMY" // rolls nothing and reports nothing
			strike.Radius = 150
			strike.MPInitialConsume, strike.MPConsume = 1, 2
			geo := &sightGeo{}
			h, pet, hostile := bootWolfStrikerWith(t, strike, gameservertest.WithGeo(geo))

			h.client.Send(encodeRequestActionUse(wolfStrikeAction, false))
			frames := readUntilOpcode(t, h.client, serverpackets.OpcodeActionFailed, "strike ActionFailed")
			geo.blind.Store(tc.blind)
			h.srv.Advance(t, wolfStrikeLaunch+orderCastTime)
			frames = append(frames, drainFrames(t, h.client)...)
			// The monster enters its stance on its own queue, so where that
			// frame falls says nothing about the cast.
			frames = slices.DeleteFunc(frames, func(f []byte) bool { return f[0] == serverpackets.OpcodeAutoAttackStart })

			requireFrameNames(t, frames, map[int32]string{h.ownerID: "owner", pet.ObjectID(): "pet", hostile.ObjectID(): "monster"}, tc.want)
		})
	}
}
