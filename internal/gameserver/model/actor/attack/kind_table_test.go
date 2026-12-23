package attack

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// tableNPC is an attacker that logs, in order, every call its controller
// makes on it into timingActor.events, next to the events tableSink adds.
// It is a hostile NPC, or a civilian one with folk set.
type tableNPC struct {
	timingActor
	folk  bool
	miss  bool
	peace bool
}

func (a *tableNPC) Attackable() bool  { return !a.folk }
func (a *tableNPC) InPeaceZone() bool { return a.peace }
func (a *tableNPC) SetChargedShot(item.ShotKind, bool) {
	a.events = append(a.events, "discharge")
}

func (a *tableNPC) MakeAttackHit(target attackable.Combatant, _ bool) Hit {
	a.events = append(a.events, fmt.Sprintf("hit%d", target.ObjectID()))
	return Hit{Damage: 1, Miss: a.miss}
}

// tablePlayable adds what a player and a summon share.
type tablePlayable struct {
	tableNPC
	cursed bool // a raid curse blocks its hit
}

func (a *tablePlayable) Attackable() bool { return false }
func (a *tablePlayable) TestCursesOnAttack(attackable.Combatant) bool {
	a.events = append(a.events, "curse")
	return a.cursed
}

func (a *tablePlayable) NotePvPAttack(attackable.Combatant) {
	a.events = append(a.events, "note")
}

type tableSummon struct {
	tablePlayable
	owner attackable.Combatant
}

func (*tableSummon) Kind() actor.Kind                      { return actor.KindSummon }
func (a *tableSummon) Owner() (attackable.Combatant, bool) { return a.owner, true }

type tablePlayer struct {
	tablePlayable
	noArrows bool
	mpCost   int
}

func (*tablePlayer) Kind() actor.Kind             { return actor.KindPlayer }
func (a *tablePlayer) CheckAndEquipArrows() bool  { return !a.noArrows }
func (a *tablePlayer) WeaponMPConsume() int       { return a.mpCost }
func (a *tablePlayer) MP() int                    { return 1 }
func (a *tablePlayer) ClientActionFailed()        {}
func (a *tablePlayer) ConsumeBowShot()            { a.events = append(a.events, "consume") }
func (a *tablePlayer) NotifyBowDraw(int)          { a.events = append(a.events, "draw") }
func (a *tablePlayer) ClearRecentFakeDeath()      { a.events = append(a.events, "clearFake") }
func (a *tablePlayer) BroadcastStatus()           { a.events = append(a.events, "status") }
func (a *tablePlayer) CursedWeaponEquipped() bool { return true }
func (a *tablePlayer) IsHero() bool               { return false }

// targetSpec is what a case sets of a target.
type targetSpec struct {
	kind      actor.Kind
	raid      bool
	peace     bool // it stands in a peace zone
	fake      bool // it fakes death
	forceOnly bool // it is attackable only with force
}

// tableTarget is a hit target that logs what reaches it.
type tableTarget struct {
	reflectTarget
	targetSpec
}

func (t *tableTarget) AttackableWithoutForceBy(target.Actor) bool { return !t.forceOnly }
func (t *tableTarget) Kind() actor.Kind                           { return t.kind }
func (t *tableTarget) RaidRelated() bool                          { return t.raid }
func (t *tableTarget) InPeaceZone() bool                          { return t.peace }
func (t *tableTarget) FakeDeath() bool                            { return t.fake }
func (t *tableTarget) CursedWeaponEquipped() bool                 { return false }
func (t *tableTarget) SetCP(float64)                              { *t.events = append(*t.events, "cp0") }

func (t *tableTarget) BroadcastStatus()          { *t.events = append(*t.events, "targetStatus") }
func (t *tableTarget) BreakCastOnDamage(float64) {}
func (t *tableTarget) NotifyEvaded(attackable.Combatant) {
	*t.events = append(*t.events, "evaded")
}

func (t *tableTarget) NotifyAttacked(attackable.Combatant) {
	*t.events = append(*t.events, "attacked")
}

func (t *tableTarget) TakeDamage(int, attackable.Combatant) bool {
	*t.events = append(*t.events, fmt.Sprintf("damage%d", t.id))
	return false
}

// tableSink logs each event by its name into the attacker's log.
type tableSink struct{ events *[]string }

func (s tableSink) Emit(e event.Event) {
	name := strings.TrimPrefix(fmt.Sprintf("%T", e), "event.")
	switch e := e.(type) {
	case event.AttackRefused:
		name = fmt.Sprintf("%s(%d)", name, e.Reason)
	case event.AttackFinished:
		if e.BowReuse {
			name += "(reuse)"
		}
	}
	*s.events = append(*s.events, name)
}

// tableCase is one attacker setup, applied to every actor kind. want holds
// the steps of a player, a summon, a hostile NPC and a civilian NPC.
type tableCase struct {
	name     string
	weapon   item.WeaponType
	reuse    time.Duration
	peace    bool // the attacker stands in a peace zone
	cursed   bool // the raid curse blocks the hit
	noArrows bool
	mpCost   int
	miss     bool
	dies     bool // the target dies before the first hit
	drains   bool // the target reflects and the attacker absorbs all damage
	target   targetSpec
	splash   []targetSpec // creatures a pole sweep reaches past the target
	want     [4]string
}

var (
	npcTarget    = targetSpec{kind: actor.KindNPC}
	raidTarget   = targetSpec{kind: actor.KindNPC, raid: true}
	playerTarget = targetSpec{kind: actor.KindPlayer}
)

// TestControllerSwingPerActorKind pins every step of a swing that depends on
// what the attacker is: the ordered calls on the attacker and the target and
// the events of each kind of swing, phase events included. A step is marked
// with the offset of the timer it ran at. attackTime is 1000ms.
func TestControllerSwingPerActorKind(t *testing.T) {
	for _, tc := range []tableCase{
		{
			name: "melee on raid", weapon: item.WeaponSword, drains: true, target: raidTarget,
			want: [4]string{
				"hit2 broadcast clearFake " +
					"@500 curse note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied absorb 1 status HitLanded " +
					"@1000 AttackFinished",
				"hit2 broadcast " +
					"@500 curse note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied absorb 1 HitLanded " +
					"@1000 AttackFinished",
				"hit2 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 reflected 1 from 2 absorb 1 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackEnded AttackFinished",
				"hit2 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 reflected 1 from 2 absorb 1 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackFinished",
			},
		},
		{
			name: "melee on player", weapon: item.WeaponSword, drains: true, target: playerTarget,
			want: [4]string{
				"hit2 broadcast clearFake " +
					"@500 note discharge cp0 targetStatus ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied reflected 1 from 2 absorb 1 status HitLanded " +
					"@1000 AttackFinished",
				"hit2 broadcast " +
					"@500 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied reflected 1 from 2 absorb 1 HitLanded " +
					"@1000 AttackFinished",
				"hit2 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 reflected 1 from 2 absorb 1 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackEnded AttackFinished",
				"hit2 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 reflected 1 from 2 absorb 1 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackFinished",
			},
		},
		{
			name: "miss", weapon: item.WeaponSword, target: npcTarget, miss: true,
			want: [4]string{
				"hit2 broadcast clearFake " +
					"@500 note ShotsRechargeRequested evaded HitDealt " +
					"@1000 AttackFinished",
				"hit2 broadcast " +
					"@500 note ShotsRechargeRequested evaded " +
					"@1000 AttackFinished",
				"hit2 broadcast " +
					"@500 evaded " +
					"@800 AttackRethink " +
					"@1000 AttackEnded AttackFinished",
				"hit2 broadcast " +
					"@500 evaded " +
					"@800 AttackRethink " +
					"@1000 AttackFinished",
			},
		},
		{
			name: "raid curse", weapon: item.WeaponSword, target: raidTarget, cursed: true,
			want: [4]string{
				"hit2 broadcast clearFake " +
					"@500 curse AttackAborted",
				"hit2 broadcast " +
					"@500 curse AttackAborted",
				"hit2 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackEnded AttackFinished",
				"hit2 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackFinished",
			},
		},
		{
			name: "target dies", weapon: item.WeaponSword, target: npcTarget, dies: true,
			want: [4]string{
				"hit2 broadcast clearFake " +
					"@500 AttackAborted",
				"hit2 broadcast " +
					"@500 AttackAborted",
				"hit2 broadcast",
				"hit2 broadcast",
			},
		},
		{
			name: "dual", weapon: item.WeaponDual, target: npcTarget,
			want: [4]string{
				"hit2 hit2 broadcast clearFake " +
					"@250 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded " +
					"@500 HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded " +
					"@750 AttackFinished",
				"hit2 hit2 broadcast " +
					"@250 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded " +
					"@500 HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded " +
					"@750 AttackFinished",
				"hit2 hit2 broadcast " +
					"@250 discharge AttackStanceRequested attacked damage2 HitLanded " +
					"@500 AttackStanceRequested attacked damage2 HitLanded " +
					"@550 AttackRethink " +
					"@750 AttackEnded AttackFinished",
				"hit2 hit2 broadcast " +
					"@250 discharge AttackStanceRequested attacked damage2 HitLanded " +
					"@500 AttackStanceRequested attacked damage2 HitLanded " +
					"@550 AttackRethink " +
					"@750 AttackFinished",
			},
		},
		{
			name: "bow with reuse", weapon: item.WeaponBow, reuse: 1500 * time.Millisecond, target: npcTarget,
			want: [4]string{
				"consume mp hit2 draw broadcast clearFake " +
					"@1000 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded BowShotFinished " +
					"@2035 AttackFinished(reuse)",
				"mp hit2 broadcast " +
					"@1000 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded " +
					"@2035 AttackFinished(reuse)",
				"mp hit2 broadcast " +
					"@1000 discharge AttackStanceRequested attacked damage2 HitLanded AttackEnded AttackRethink " +
					"@1300 AttackRethink " +
					"@2035 AttackFinished(reuse)",
				"mp hit2 broadcast " +
					"@1000 discharge AttackStanceRequested attacked damage2 HitLanded AttackRethink " +
					"@1300 AttackRethink " +
					"@2035 AttackFinished(reuse)",
			},
		},
		{
			name: "bow without reuse", weapon: item.WeaponBow, target: npcTarget,
			want: [4]string{
				"consume mp hit2 draw broadcast clearFake " +
					"@1000 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded AttackFinished(reuse)",
				"mp hit2 broadcast " +
					"@1000 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded AttackFinished(reuse)",
				"mp hit2 broadcast " +
					"@1000 discharge AttackStanceRequested attacked damage2 HitLanded AttackEnded AttackRethink AttackFinished(reuse) " +
					"@1300 AttackRethink",
				"mp hit2 broadcast " +
					"@1000 discharge AttackStanceRequested attacked damage2 HitLanded AttackRethink AttackFinished(reuse) " +
					"@1300 AttackRethink",
			},
		},
		{
			name: "pole on npc beside player", weapon: item.WeaponPole, target: npcTarget, splash: []targetSpec{
				{kind: actor.KindPlayer}, {kind: actor.KindNPC},
			},
			want: [4]string{
				"hit2 hit4 broadcast clearFake " +
					"@500 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded HitDealt AttackStanceRequested attacked damage4 HitDamageApplied HitLanded " +
					"@1000 AttackFinished",
				"hit2 hit4 broadcast " +
					"@500 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded HitDealt AttackStanceRequested attacked damage4 HitDamageApplied HitLanded " +
					"@1000 AttackFinished",
				"hit2 hit3 hit4 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 HitLanded AttackStanceRequested attacked damage3 HitLanded AttackStanceRequested attacked damage4 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackEnded AttackFinished",
				"hit2 hit3 hit4 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 HitLanded AttackStanceRequested attacked damage3 HitLanded AttackStanceRequested attacked damage4 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackFinished",
			},
		},
		{
			name: "pole on player beside playables", weapon: item.WeaponPole, target: playerTarget, splash: []targetSpec{
				{kind: actor.KindPlayer}, {kind: actor.KindSummon, peace: true}, {kind: actor.KindPlayer, forceOnly: true},
			},
			want: [4]string{
				"hit2 hit3 broadcast clearFake " +
					"@500 note discharge cp0 targetStatus ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded HitDealt AttackStanceRequested attacked damage3 HitDamageApplied HitLanded " +
					"@1000 AttackFinished",
				"hit2 hit3 broadcast " +
					"@500 note discharge ShotsRechargeRequested HitDealt AttackStanceRequested attacked damage2 HitDamageApplied HitLanded HitDealt AttackStanceRequested attacked damage3 HitDamageApplied HitLanded " +
					"@1000 AttackFinished",
				"hit2 hit3 hit4 hit5 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 HitLanded AttackStanceRequested attacked damage3 HitLanded AttackStanceRequested attacked damage4 HitLanded AttackStanceRequested attacked damage5 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackEnded AttackFinished",
				"hit2 hit3 hit4 hit5 broadcast " +
					"@500 discharge AttackStanceRequested attacked damage2 HitLanded AttackStanceRequested attacked damage3 HitLanded AttackStanceRequested attacked damage4 HitLanded AttackStanceRequested attacked damage5 HitLanded " +
					"@800 AttackRethink " +
					"@1000 AttackFinished",
			},
		},
	} {
		tc.run(t, func(ctrl *Controller, a *timingActor, clock *timingClock, target *tableTarget) {
			ctrl.DoAttack(target)
			target.dead = tc.dies
			for at := clock.next(); at >= 0; at = clock.next() {
				before := len(a.events)
				a.events = append(a.events, fmt.Sprintf("@%d", at.Milliseconds()))
				clock.fire(at)
				if len(a.events) == before+1 {
					a.events = a.events[:before]
				}
			}
		})
	}
}

// TestControllerGatePerActorKind pins the refusals of the attack gate that
// depend on what the attacker is.
func TestControllerGatePerActorKind(t *testing.T) {
	const allowed, silent = "allowed", "refused silently"
	for _, tc := range []tableCase{
		{
			name: "fishing rod", weapon: item.WeaponFishingRod, target: npcTarget,
			want: [4]string{
				"AttackRefused(1)",
				allowed,
				allowed,
				allowed,
			},
		},
		{
			name: "bow without arrows", weapon: item.WeaponBow, noArrows: true, target: npcTarget,
			want: [4]string{
				"AttackRefused(2)",
				allowed,
				allowed,
				allowed,
			},
		},
		{
			name: "bow without MP", weapon: item.WeaponBow, mpCost: 2, target: npcTarget,
			want: [4]string{
				"AttackRefused(3)",
				allowed,
				allowed,
				allowed,
			},
		},
		{
			name: "fake-dead target", weapon: item.WeaponSword, target: targetSpec{kind: actor.KindPlayer, fake: true},
			want: [4]string{
				allowed,
				allowed,
				silent,
				allowed,
			},
		},
		{
			name: "attacker in peace zone, player target", weapon: item.WeaponSword, peace: true, target: playerTarget,
			want: [4]string{
				"AttackRefused(5)",
				"AttackRefused(5)",
				allowed,
				allowed,
			},
		},
		{
			name: "attacker in peace zone, npc target", weapon: item.WeaponSword, peace: true, target: npcTarget,
			want: [4]string{
				allowed,
				allowed,
				allowed,
				allowed,
			},
		},
		{
			name: "player target in peace zone", weapon: item.WeaponSword, target: targetSpec{kind: actor.KindPlayer, peace: true},
			want: [4]string{
				"AttackRefused(6)",
				"AttackRefused(6)",
				allowed,
				allowed,
			},
		},
	} {
		tc.run(t, func(ctrl *Controller, a *timingActor, _ *timingClock, target *tableTarget) {
			refused := ctrl.RefuseAttack(target)
			switch {
			case !refused:
				a.events = append(a.events, allowed)
			case len(a.events) == 0:
				a.events = append(a.events, silent)
			}
		})
	}
}

// run builds the case's attacker of every kind in turn, has drive attack
// the target with it, and checks the steps logged.
func (tc tableCase) run(t *testing.T, drive func(*Controller, *timingActor, *timingClock, *tableTarget)) {
	for i, kind := range []string{"player", "summon", "hostile", "folk"} {
		t.Run(tc.name+"/"+kind, func(t *testing.T) {
			clock := newTimingClock()
			ctrl, a := tc.controller(kind, clock)
			newTarget := func(id int32, spec targetSpec) *tableTarget {
				target := &tableTarget{targetSpec: spec}
				target.id, target.x, target.attackable = id, 40, true
				target.level, target.maxHP, target.events = 20, 1000, &a.events
				if tc.drains {
					target.stats = map[stat.Stat]float64{stat.ReflectDamagePercent: 100}
				}
				return target
			}
			for j, spec := range tc.splash {
				a.known = append(a.known, newTarget(int32(3+j), spec))
			}

			drive(ctrl, a, clock, newTarget(2, tc.target))

			if got := strings.Join(a.events, " "); got != tc.want[i] {
				t.Fatalf("steps =\n%s\nwant\n%s", got, tc.want[i])
			}
		})
	}
}

// controller returns the case's attacker of the given kind: level 80, as is
// a summon's owner. The player holds a cursed weapon.
func (tc tableCase) controller(kind string, clock *timingClock) (*Controller, *timingActor) {
	var (
		attacker CreatureActor
		npc      *tableNPC
	)
	switch kind {
	case "player":
		p := &tablePlayer{noArrows: tc.noArrows, mpCost: tc.mpCost}
		p.cursed = tc.cursed
		attacker, npc = p, &p.tableNPC
	case "summon":
		s := &tableSummon{owner: &timingActor{level: 80}}
		s.cursed = tc.cursed
		attacker, npc = s, &s.tableNPC
	default:
		npc = &tableNPC{folk: kind == "folk"}
		attacker = npc
	}
	npc.miss, npc.peace = tc.miss, tc.peace
	npc.attackType, npc.attackSpeed, npc.reuse = tc.weapon, 500, tc.reuse
	npc.level, npc.poleMax = 80, 5
	if tc.drains {
		npc.stats = map[stat.Stat]float64{stat.AbsorbDamagePercent: 100}
	}
	sink := tableSink{&npc.events}
	switch a := attacker.(type) {
	case *tablePlayer:
		return NewPlayer(a, sink, clock.q), &npc.timingActor
	case *tableSummon:
		return NewPlayable(a, sink, clock.q), &npc.timingActor
	}
	if npc.folk {
		return NewNPC(npc, sink, clock.q), &npc.timingActor
	}
	return NewAttackable(npc, sink, clock.q), &npc.timingActor
}
