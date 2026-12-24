package ai

import (
	"encoding/binary"
	"slices"
	"testing"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// takeCPSkillID is a fixture CPDAMPERCENT skill.
const takeCPSkillID = 9303

// TestNPCSkillTellsItsTarget lands a CPDAMPERCENT skill of a hostile and of
// a civilian NPC, each spawned as boot spawns it, on a player: the player's
// status shows the CP loss, then the player reads S1_GAVE_YOU_S2_DMG, once.
// The caster has no client, so the report of its own damage reaches nobody.
func TestNPCSkillTellsItsTarget(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		civilian bool
	}{
		{"hostile", false},
		{"civilian", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			def := modelskill.Definition{
				ID: takeCPSkillID, Level: 1, Activation: modelskill.ActivationActive,
				Target: modelskill.TargetOne, SkillType: "CPDAMPERCENT", Power: 50, HitTime: 500,
			}
			db := sqltest.SharedDB(t)
			table := modelskill.NewTable([]modelskill.Definition{{ID: 248, Level: 3}, {ID: 294, Level: 1}, def})
			skills := skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), table, gamesql.NewCharacterSkillStore(db))
			w := bootWarriorsWith(t, []gameservertest.Option{
				gameservertest.WithSkills(skills), gameservertest.WithNpcSpawnSkills(skills),
			}, warriorTemplate(warriorID, nil), gameservertest.FolkTemplate("Folk", callerFolkID))
			var caster attackable.Combatant
			var queue *sim.Queue
			if tc.civilian {
				n, err := w.srv.NpcSpawns.AddSpawn(callerFolkID, w.at.X+100, w.at.Y, w.at.Z, 0, false, 0)
				if err != nil {
					t.Fatalf("spawn %d: %v", callerFolkID, err)
				}
				f := n.(*npc.Folk)
				caster, queue = f, f.Queue()
			} else {
				h := w.spawn(t, warriorID, 100, 0)
				caster, queue = h, h.Queue()
			}
			w.srv.Settle(t)
			w.srv.ReadQueued(t, w.srv.Client)

			done := make(chan struct{})
			if !queue.Post(func() {
				defer close(done)
				script.NPCOf(caster).CallSkill(script.PlayerOf(w.player), modelskill.Ref{ID: takeCPSkillID, Level: 1})
			}) {
				t.Fatal("the NPC's queue is closed")
			}
			<-done
			w.srv.Settle(t)

			frames := w.srv.ReadQueued(t, w.srv.Client)
			status := slices.IndexFunc(frames, func(f []byte) bool {
				return f[0] == serverpackets.OpcodeStatusUpdate && int32(binary.LittleEndian.Uint32(f[1:5])) == w.player.ObjectID()
			})
			var messages []int32
			told := -1
			for i, f := range frames {
				if f[0] == serverpackets.OpcodeSystemMessage {
					messages = append(messages, int32(binary.LittleEndian.Uint32(f[1:5])))
					told = i
				}
			}
			if !slices.Equal(messages, []int32{serverpackets.SystemMessageS1GaveYouS2Dmg}) {
				t.Fatalf("system messages = %v, want S1_GAVE_YOU_S2_DMG alone", messages)
			}
			if status < 0 || status > told {
				t.Fatalf("player StatusUpdate at %d, S1_GAVE_YOU_S2_DMG at %d; want the status first", status, told)
			}
		})
	}
}
