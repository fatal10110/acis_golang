package combat

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TestHostileNPCHitByNPCFightsBack (Npc.reduceCurrentHp, Guard.onAttacked):
// a hostile NPC another one hits holds that NPC itself as its attacker, its
// attacked hook sees an NPC, and a behavior that turns on whoever hit it, as
// a town guard's does, swings back and takes HP. It holds for the live
// population's NPCs and for both fixtures that attack.
func TestHostileNPCHitByNPCFightsBack(t *testing.T) {
	t.Parallel()
	const attackerID, victimID = 20050, 20051
	template := func(id int) *npc.Template {
		tmpl := gameservertest.AttackingHostileTemplate()
		tmpl.ID, tmpl.TemplateID, tmpl.CanMove, tmpl.BaseAttackRange = id, id, true, 40
		return tmpl
	}
	for _, tc := range []struct {
		name  string
		spawn func(*testing.T, *gameservertest.Server, int, location.Location) *npc.Hostile
	}{
		{"population", func(t *testing.T, srv *gameservertest.Server, id int, at location.Location) *npc.Hostile {
			n, err := srv.NpcSpawns.AddSpawn(int32(id), at.X, at.Y, at.Z, 0, false, 0)
			if err != nil {
				t.Fatalf("spawn npc %d: %v", id, err)
			}
			return n.(*npc.Hostile)
		}},
		{"stationary fixture", func(t *testing.T, srv *gameservertest.Server, id int, at location.Location) *npc.Hostile {
			return srv.SpawnAttackingHostileNPCTemplate(t, template(id), at).Hostile
		}},
		{"moving fixture", func(t *testing.T, srv *gameservertest.Server, id int, at location.Location) *npc.Hostile {
			return srv.SpawnMovingHostileNPCTemplate(t, template(id), at, at)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var (
				mu   sync.Mutex
				seen []string
			)
			behavior := func() script.Script {
				return script.Script{Behavior: true, NPCs: []int32{victimID}, Hooks: script.Hooks{
					OnAttacked: func(_ *script.Script, e script.Attacked) {
						mu.Lock()
						seen = append(seen, fmt.Sprintf("%T:%d", e.Attacker, e.Attacker.ObjectID()))
						mu.Unlock()
						e.NPC.AddAttackDesire(e.Attacker, 2000)
					},
				}}
			}
			srv := gameservertest.Boot(t,
				gameservertest.WithCharacter("Newbie", 5, 0),
				gameservertest.WithWantChars(1),
				gameservertest.WithNPCs(npc.NewTable([]*npc.Template{template(attackerID), template(victimID)})),
				gameservertest.WithNpcSpawns(nil),
				gameservertest.WithNPCScripts(map[int32]script.NPCKind{victimID: script.KindHostile},
					[]script.Listing{{Path: "ai.Recorder"}}, script.Catalog{"ai.Recorder": behavior}),
			)
			startInWorld(t, srv.Client)
			attacker := tc.spawn(t, srv, attackerID, location.Location{X: hostileX, Y: hostileY, Z: hostileZ})
			victim := tc.spawn(t, srv, victimID, location.Location{X: hostileX + 30, Y: hostileY, Z: hostileZ})
			for _, h := range []*npc.Hostile{attacker, victim} {
				// A zero roll always lands.
				onHostileQueue(t, h, func() { h.SetRollSource(func(int) int { return 0 }) })
			}

			onHostileQueue(t, attacker, func() { attacker.AddAttackDesire(victim, 100) })
			srv.AdvanceUntil(t, "the attacker's hit", func() bool { return victim.CurrentHP() < victim.MaxHP() })
			srv.AdvanceUntil(t, "the victim's hit back", func() bool { return attacker.CurrentHP() < attacker.MaxHP() })

			if got := victim.LastAttacker(); got != attackable.Combatant(attacker) {
				t.Errorf("victim's last attacker = %T, want the attacking NPC itself", got)
			}
			var hated attackable.Threat
			onHostileQueue(t, victim, func() { hated, _ = victim.AI().Threats().MostHated() })
			if hated.Attacker != attackable.Combatant(attacker) {
				t.Errorf("victim's most hated = %T, want the attacking NPC itself", hated.Attacker)
			}
			mu.Lock()
			defer mu.Unlock()
			want := fmt.Sprintf("*script.NPC:%d", attacker.ObjectID())
			if len(seen) == 0 || slices.ContainsFunc(seen, func(s string) bool { return s != want }) {
				t.Errorf("attacked hooks saw %q, want only %q", seen, want)
			}
		})
	}
}
