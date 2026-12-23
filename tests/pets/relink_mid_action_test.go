package pets

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/formulas"
)

// Reference: Player.restore (Player.java:4145-4151) relinks a pet that
// stayed in the world with setSummon(pet) and pet.setOwner(player) only. A
// swing's hit and finish and a cast's launch, hit and finish are tasks of
// the pet's own, not of its owner's session, so whatever the pet was doing
// goes on. aCis revision in the outer repo.

const (
	// slowWolfAtkSpd makes a wolf's swing outlast its owner's login on the
	// wall clock too.
	slowWolfAtkSpd = 150
	// relinkStrikeHitTime does the same for its strike.
	relinkStrikeHitTime = 2000
)

// TestRelinkCarriesThePetsAction: a pet revived while its owner was away is
// in the middle of a swing or a cast on a monster when the owner logs back
// in. The action lands once, when it would have without the login, and ends:
// the pet then turns to the monster its owner has ordered it onto meanwhile.
// The queue the pet left holds no timer.
func TestRelinkCarriesThePetsAction(t *testing.T) {
	t.Parallel()
	for _, action := range []struct {
		name string
		cast bool
		// toHit is how long the action still has to its hit when the owner
		// logs in, negative once it has landed.
		toHit time.Duration
	}{
		{"swing before its hit", false, 1400 * time.Millisecond},
		{"swing between its hit and its finish", false, -100 * time.Millisecond},
		{"cast before its launch", true, 1900 * time.Millisecond},
		{"cast between its launch and its hit", true, 200 * time.Millisecond},
	} {
		for exec, opts := range map[string][]gameservertest.Option{
			"inline": nil,
			"pool":   {gameservertest.WithRealPool()},
		} {
			t.Run(action.name+"/"+exec, func(t *testing.T) {
				t.Parallel()
				strike := wolfStrike()
				strike.HitTime, strike.Power = relinkStrikeHitTime, 10
				template := penaltyWolfTemplate()
				template.AtkSpd = slowWolfAtkSpd
				template.Skills = map[int]int{wolfStrikeSkill: 1}
				o := leaveWolfDead(t, append([]gameservertest.Option{
					gameservertest.WithNPCs(npc.NewTable([]*npc.Template{template, treeTemplate()})),
					gameservertest.WithSkills(petSkillTable(t, strike)),
				}, opts...)...)
				wolf, corpse := o.wolf, o.wolf.Queue()
				o.npcResurrects(t)

				x, y, z := wolf.Position()
				target := o.srv.SpawnHostileNPCAt(t, location.Location{X: x + 30, Y: y, Z: z})
				nextAt := location.Location{X: x - 30, Y: y, Z: z}
				next := o.srv.SpawnHostileNPCAt(t, nextAt)
				full := target.CurrentHP()
				inFlight := wolf.IsAttackingNow
				if action.cast {
					inFlight = wolf.CastingNow
				}
				drainUntilQuiet(t, o.observer)

				var started time.Time
				runOn(t, corpse, func() {
					wolf.SetRollSource(landNoCrit())
					if action.cast {
						wolf.AI().TryToCast(target, modelskill.Ref{ID: wolfStrikeSkill, Level: 1}, true, false)
					} else {
						wolf.AttackTarget(target)
					}
					started = corpse.Now()
				})
				if !inFlight() {
					t.Fatal("the pet did not start its action")
				}
				hitAt := relinkStrikeHitTime * time.Millisecond
				if !action.cast {
					step, _ := formulas.SwingTiming(formulas.TimeBetweenAttacks(wolf.AttackSpeed()), false)
					hitAt = time.Duration(step) * time.Millisecond
				}
				o.srv.Advance(t, hitAt-action.toHit)

				o.relogIn(t)
				o.srv.Settle(t)
				if wolf.OwnerLeft() || wolf.Queue() != o.srv.PlayerQueue(t, o.ownerID) {
					t.Fatal("the pet does not run on its owner's new session")
				}
				assertQueueDone(t, "the corpse's queue", corpse)
				// The driven clock stood still for the login. The wall clock
				// did not, and a slow login may have seen the action end.
				onTime := o.srv.DrivesClock()
				if landed := target.CurrentHP() < full; onTime && (!inFlight() || landed != (action.toHit < 0)) {
					t.Fatalf("after the login: in flight = %v, landed = %v", inFlight(), landed)
				}

				o.commandAt(t, next.ObjectID(), nextAt, petAttackAction, false)
				o.srv.AdvanceUntil(t, "the action landing on the monster", func() bool { return target.CurrentHP() < full })
				if took := wolf.Now().Sub(started); onTime && action.toHit > 0 && (took < hitAt || took > hitAt+20*time.Millisecond) {
					t.Fatalf("the action landed %v after its start, want %v", took, hitAt)
				}
				landed := target.CurrentHP()

				o.srv.AdvanceUntil(t, "the pet hitting the monster it was ordered onto next", func() bool {
					return next.CurrentHP() < next.MaxHP()
				})
				if got := target.CurrentHP(); got != landed {
					t.Fatalf("first monster's HP went from %v to %v after the hit, want one hit", landed, got)
				}
				if action.cast {
					frames := drainFrames(t, o.observer)
					if got := frameCount(frames, serverpackets.OpcodeMagicSkillLaunched, wolf.ObjectID()); got != 1 {
						t.Fatalf("observer saw the pet's strike launch %d times, want once", got)
					}
				}
			})
		}
	}
}
