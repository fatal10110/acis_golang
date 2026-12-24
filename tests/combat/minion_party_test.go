package combat

import (
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

func partyParams(partyType int) npc.AIParams {
	return npc.AIParams{"Party_Type": strconv.Itoa(partyType)}
}

func TestMinionAssistsMasterOnCombatDamage(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, withWarriorBehavior(),
		gameservertest.WithCharacter("Newbie", 5, 0),
		gameservertest.WithWantChars(1),
	)
	master := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX, Y: hostileY, Z: hostileZ})
	minion := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX + 40, Y: hostileY, Z: hostileZ})
	attacker := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX + 80, Y: hostileY, Z: hostileZ})
	master.Instance.Template.AIParams = partyParams(2)
	minion.Instance.Template.AIParams = partyParams(1)
	minion.Instance.Template.CanMove = true
	master.AddMinion(minion)
	minion.SetMaster(master)

	master.TakeDamage(30, attacker)

	d, ok := minion.AI().Desires().Peek()
	if !ok || d.Kind() != ai.IntentionAttack || d.FinalTarget() != attacker {
		t.Fatalf("minion desire after master damage = (%v, %+v), want attack on attacker", ok, d)
	}
	if !ai.MovesToTarget(d.Action) {
		t.Fatal("moving party assist MoveToTarget = false, want true")
	}
}

func TestPartyPrivateFollowsMasterWhenIdle(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, withWarriorBehavior(),
		gameservertest.WithCharacter("Newbie", 5, 0),
		gameservertest.WithWantChars(1),
	)
	c := srv.Client
	startInWorld(t, c)
	master := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX, Y: hostileY, Z: hostileZ})
	minion := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX + 200, Y: hostileY, Z: hostileZ})
	master.Instance.Template.AIParams = partyParams(2)
	minion.Instance.Template.AIParams = partyParams(1)
	minion.Instance.Template.CanMove = true
	master.AddMinion(minion)
	minion.SetMaster(master)

	tickThinkWander(t, minion)
	if got := minion.AI().CurrentIntention(); got != ai.IntentionFollow {
		t.Fatalf("CurrentIntention() = %v, want %v", got, ai.IntentionFollow)
	}
}

func partyParamsMoving(partyType, movingAttack int) npc.AIParams {
	params := partyParams(partyType)
	params["MovingAttack"] = strconv.Itoa(movingAttack)
	return params
}

func liveCombatant(t *testing.T, srv *gameservertest.Server) attackable.Combatant {
	t.Helper()
	obj, ok := srv.State.Player(srv.SoleObjectID(t))
	if !ok {
		t.Fatal("live player missing from world")
	}
	combatant, ok := obj.(attackable.Combatant)
	if !ok {
		t.Fatalf("live player %T does not implement Combatant", obj)
	}
	return combatant
}

func TestStationaryMinionHoldsAttackWhenPlayerInRange(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, withWarriorBehavior(),
		gameservertest.WithCharacter("Newbie", 5, 0),
		gameservertest.WithWantChars(1),
	)
	c := srv.Client
	startInWorld(t, c)
	player := liveCombatant(t, srv)
	master := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX, Y: hostileY, Z: hostileZ})
	minion := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX + 40, Y: hostileY, Z: hostileZ})
	master.Instance.Template.AIParams = partyParams(2)
	minion.Instance.Template.AIParams = partyParamsMoving(1, 0)
	minion.Instance.Template.AggroRange = 500
	minion.Instance.Template.CanMove = true
	master.AddMinion(minion)
	minion.SetMaster(master)

	master.TakeDamage(30, player)

	d, ok := minion.AI().Desires().Peek()
	if !ok || d.Kind() != ai.IntentionAttack || d.FinalTarget().ObjectID() != player.ObjectID() {
		t.Fatalf("minion desire after master damage = (%v, %+v), want hold attack on player", ok, d)
	}
	if ai.MovesToTarget(d.Action) {
		t.Fatal("stationary party assist MoveToTarget = true, want false")
	}
	if got := d.Weight; got != 30 {
		t.Fatalf("hold attack weight = %v, want 30", got)
	}
}

func TestStationaryMinionDropsAttackWhenPlayerOutOfRange(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t, withWarriorBehavior(),
		gameservertest.WithCharacter("Newbie", 5, 0),
		gameservertest.WithWantChars(1),
	)
	c := srv.Client
	startInWorld(t, c)
	player := liveCombatant(t, srv)
	master := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX, Y: hostileY, Z: hostileZ})
	minion := srv.SpawnHostileNPCAt(t, location.Location{X: hostileX + 40, Y: hostileY, Z: hostileZ})
	master.Instance.Template.AIParams = partyParams(2)
	minion.Instance.Template.AIParams = partyParamsMoving(1, 0)
	minion.Instance.Template.AggroRange = 10
	minion.Instance.Template.CanMove = true
	master.AddMinion(minion)
	minion.SetMaster(master)

	minion.AddAttackDesire(player, 10)
	if got := minion.AI().CurrentIntention(); got != ai.IntentionAttack {
		t.Fatalf("CurrentIntention() before assist = %v, want Attack so the player is top desire", got)
	}

	master.TakeDamage(30, player)

	if got := minion.AI().Desires().Len(); got != 0 {
		t.Fatalf("desires after out-of-range hold assist = %d, want 0", got)
	}
}
