package ai

import (
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// snapshotOf is what a queue holds once every desire was added in order.
func snapshotOf(desires ...Desire) []Desire {
	q := NewDesireQueue()
	for _, d := range desires {
		q.AddOrUpdate(d)
	}
	return q.Snapshot()
}

// TestDesireMergeRulesPerKind pins, for every kind an NPC queues, which
// parameters make two desires one, and that the entry already queued keeps
// its own parameters and queue time: a merge adds the weight, nothing else.
func TestDesireMergeRulesPerKind(t *testing.T) {
	near, far := actor(2), actor(3)
	ref, higher := skill.Ref{ID: 1, Level: 2}, skill.Ref{ID: 1, Level: 3}
	at := location.Location{X: 100, Y: 200, Z: 300}
	early, late := time.UnixMilli(1000), time.UnixMilli(2000)

	tests := []struct {
		name string
		// first is queued, then again, which merges into it, then other,
		// which takes its own entry; other is zero for a kind that keeps one
		// entry at most.
		first, again, other Desire
	}{
		{
			"attack: target, not the hold",
			Desire{Action: AttackAction{Target: near, MoveToTarget: true}},
			Desire{Action: AttackAction{Target: near}},
			Desire{Action: AttackAction{Target: far, MoveToTarget: true}},
		},
		{
			"cast: target and skill, not the hold",
			Desire{Action: CastAction{Target: near, Skill: ref}},
			Desire{Action: CastAction{Target: near, Skill: ref, MoveToTarget: true}},
			Desire{Action: CastAction{Target: near, Skill: higher}},
		},
		{
			"cast: another target",
			Desire{Action: CastAction{Target: near, Skill: ref}},
			Desire{Action: CastAction{Target: near, Skill: ref}},
			Desire{Action: CastAction{Target: far, Skill: ref}},
		},
		{
			"flee: target, not the start or distance",
			Desire{Action: FleeAction{Target: near, Start: at, Distance: 300}},
			Desire{Action: FleeAction{Target: near, Distance: 500}},
			Desire{Action: FleeAction{Target: far, Start: at, Distance: 300}},
		},
		{
			"follow: target",
			Desire{Action: FollowAction{Target: near}},
			Desire{Action: FollowAction{Target: near}},
			Desire{Action: FollowAction{Target: far}},
		},
		{
			"move route: name",
			Desire{Action: MoveRouteAction{Route: "patrol"}},
			Desire{Action: MoveRouteAction{Route: "patrol"}},
			Desire{Action: MoveRouteAction{Route: "guard"}},
		},
		{
			"move to: within 20 on the ground, not the facing",
			Desire{Action: MoveToAction{Location: at, Standing: true, Heading: 7}},
			Desire{Action: MoveToAction{Location: location.Location{X: 112, Y: 216, Z: 300}}},
			Desire{Action: MoveToAction{Location: location.Location{X: 121, Y: 200, Z: 300}, Standing: true, Heading: 7}},
		},
		{
			"move to: within 30 in height",
			Desire{Action: MoveToAction{Location: at}},
			Desire{Action: MoveToAction{Location: location.Location{X: 100, Y: 200, Z: 270}, Standing: true, Heading: 9}},
			Desire{Action: MoveToAction{Location: location.Location{X: 100, Y: 200, Z: 331}}},
		},
		{
			"nothing: always, not the timer",
			Desire{Action: NothingAction{Timer: 40}},
			Desire{Action: NothingAction{Timer: 7}},
			Desire{},
		},
		{
			"pick up: item",
			Desire{Action: PickUpAction{ItemObjectID: 5}},
			Desire{Action: PickUpAction{ItemObjectID: 5}},
			Desire{Action: PickUpAction{ItemObjectID: 6}},
		},
		{
			"social: animation, not the hold",
			Desire{Action: SocialAction{ID: 2, HoldMillis: 1000}},
			Desire{Action: SocialAction{ID: 2, HoldMillis: 5000}},
			Desire{Action: SocialAction{ID: 3, HoldMillis: 1000}},
		},
		{
			"wander: always, not the period",
			Desire{Action: WanderAction{PeriodSeconds: 5}},
			Desire{Action: WanderAction{PeriodSeconds: 200}},
			Desire{},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.first.Weight, tc.first.QueuedAt = 10, early
			tc.again.Weight, tc.again.QueuedAt = 5, late
			merged := tc.first
			merged.Weight = 15
			if got := snapshotOf(tc.first, tc.again); !slices.Equal(got, []Desire{merged}) {
				t.Fatalf("queue after a repeat = %+v, want the first request at weight 15: %+v", got, merged)
			}
			if tc.other.Action == nil {
				return
			}
			tc.other.Weight, tc.other.QueuedAt = 1, late
			if got := snapshotOf(tc.first, tc.other); !slices.Equal(got, []Desire{tc.first, tc.other}) {
				t.Fatalf("queue after another request = %+v, want both", got)
			}
		})
	}
}

// TestDesireKindsNeverMergeAcrossKinds pins that desires of two kinds aimed
// at one creature, or sharing a numeric id, stay apart.
func TestDesireKindsNeverMergeAcrossKinds(t *testing.T) {
	target := actor(2)
	desires := []Desire{
		{Action: AttackAction{Target: target}, Weight: 1},
		{Action: CastAction{Target: target}, Weight: 1},
		{Action: FleeAction{Target: target}, Weight: 1},
		{Action: FollowAction{Target: target}, Weight: 1},
		{Action: MoveRouteAction{}, Weight: 1},
		{Action: MoveToAction{}, Weight: 1},
		{Action: NothingAction{}, Weight: 1},
		{Action: PickUpAction{ItemObjectID: 5}, Weight: 1},
		{Action: SocialAction{ID: 5}, Weight: 1},
		{Action: WanderAction{}, Weight: 1},
	}
	if got := snapshotOf(desires...); len(got) != len(desires) {
		t.Fatalf("queued %d desires of %d kinds: %+v", len(got), len(desires), got)
	}
}

// TestMoveToDesireMergesIntoEveryNearOne pins the walk's merge by distance:
// two walks too far apart to be one both gain the weight of a walk between
// them, and both leave with it when it ends.
func TestMoveToDesireMergesIntoEveryNearOne(t *testing.T) {
	q := NewDesireQueue()
	q.AddOrUpdate(Desire{Action: MoveToAction{}, Weight: 10})
	q.AddOrUpdate(Desire{Action: MoveToAction{Location: location.Location{X: 30}}, Weight: 20})
	q.AddOrUpdate(Desire{Action: MoveToAction{Location: location.Location{X: 90}}, Weight: 1})
	between := MoveToAction{Location: location.Location{X: 15}}
	q.AddOrUpdate(Desire{Action: between, Weight: 3})
	got := q.Snapshot()
	if len(got) != 3 || got[0].Weight != 13 || got[1].Weight != 23 || got[2].Weight != 1 {
		t.Fatalf("queue after the walk between = %+v, want weights 13, 23, 1", got)
	}
	q.RemoveRequest(between)
	if got := q.Snapshot(); len(got) != 1 || got[0].Weight != 1 {
		t.Fatalf("queue after the walk between ended = %+v, want only the far walk", got)
	}
}

// TestPeekLeavesTheQueueAlone pins that what Peek hands out is the caller's:
// a later merge does not move it, nor does changing it move the queue.
func TestPeekLeavesTheQueueAlone(t *testing.T) {
	q := NewDesireQueue()
	q.AddOrUpdate(Desire{Action: WanderAction{}, Weight: 5})
	got, _ := q.Peek()
	q.AddOrUpdate(Desire{Action: WanderAction{}, Weight: 2})
	if got.Weight != 5 {
		t.Fatalf("peeked weight moved to %v after a merge, want 5", got.Weight)
	}
	got.Weight = 100
	if again, _ := q.Peek(); again.Weight != 7 {
		t.Fatalf("queued weight = %v after the peeked one changed, want 7", again.Weight)
	}
}

// TestPromotionKeepsTheFollowOfTheSameStep pins when a promoted desire goes
// on with the current intention, keeping its follow and queued next
// intention, and when it replaces it. A walk's destination and a flee's
// start count exactly here, unlike in the queue's merge.
func TestPromotionKeepsTheFollowOfTheSameStep(t *testing.T) {
	near, far := actor(2), actor(3)
	ref := skill.Ref{ID: 1, Level: 2}
	at := location.Location{X: 100}
	tests := []struct {
		name          string
		current, next Desire
		replaces      bool
	}{
		{"attack held instead", Desire{Action: AttackAction{Target: near, MoveToTarget: true}}, Desire{Action: AttackAction{Target: near}}, false},
		{"attack on another", Desire{Action: AttackAction{Target: near}}, Desire{Action: AttackAction{Target: far}}, true},
		{"cast of the same skill", Desire{Action: CastAction{Target: near, Skill: ref}}, Desire{Action: CastAction{Target: near, Skill: ref, MoveToTarget: true}}, false},
		{"cast of another skill", Desire{Action: CastAction{Target: near, Skill: ref}}, Desire{Action: CastAction{Target: near}}, true},
		{"follow of the same creature", Desire{Action: FollowAction{Target: near}}, Desire{Action: FollowAction{Target: near}}, false},
		{"attack on the followed creature", Desire{Action: FollowAction{Target: near}}, Desire{Action: AttackAction{Target: near}}, true},
		{"flee from the same start", Desire{Action: FleeAction{Target: near, Start: at, Distance: 300}}, Desire{Action: FleeAction{Target: near, Start: at, Distance: 500}}, false},
		{"flee from another start", Desire{Action: FleeAction{Target: near, Start: at, Distance: 300}}, Desire{Action: FleeAction{Target: near, Distance: 300}}, true},
		{"flee from another creature", Desire{Action: FleeAction{Target: near, Start: at}}, Desire{Action: FleeAction{Target: far, Start: at}}, true},
		{"walk to the same point, facing", Desire{Action: MoveToAction{Location: at}}, Desire{Action: MoveToAction{Location: at, Standing: true, Heading: 5}}, false},
		{"walk one unit off", Desire{Action: MoveToAction{Location: at}}, Desire{Action: MoveToAction{Location: location.Location{X: 101}}}, true},
		{"nothing for another time", Desire{Action: NothingAction{Timer: 1}}, Desire{Action: NothingAction{Timer: 2}}, false},
		{"social held for longer", Desire{Action: SocialAction{ID: 1, HoldMillis: 1}}, Desire{Action: SocialAction{ID: 1, HoldMillis: 2}}, false},
		{"another social", Desire{Action: SocialAction{ID: 1}}, Desire{Action: SocialAction{ID: 2}}, true},
		{"the same item", Desire{Action: PickUpAction{ItemObjectID: 1}}, Desire{Action: PickUpAction{ItemObjectID: 1}}, false},
		{"another item", Desire{Action: PickUpAction{ItemObjectID: 1}}, Desire{Action: PickUpAction{ItemObjectID: 2}}, true},
		{"the same route", Desire{Action: MoveRouteAction{Route: "a"}}, Desire{Action: MoveRouteAction{Route: "a"}}, false},
		{"another route", Desire{Action: MoveRouteAction{Route: "a"}}, Desire{Action: MoveRouteAction{Route: "b"}}, true},
		{"wander over nothing", Desire{Action: NothingAction{}}, Desire{Action: WanderAction{}}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			move := &recordingMove{}
			brain := NewAttackable(actor(1), move, &recordingAttack{})
			for _, d := range []Desire{tc.current, tc.next} {
				move.cancelFollows = 0
				brain.Desires().Clear()
				brain.setLatched(nil)
				brain.Desires().AddOrUpdate(d)
				if !brain.promoteNext() {
					t.Fatalf("%v desire not promoted", d.Kind())
				}
			}
			if got := move.cancelFollows == 1; got != tc.replaces {
				t.Fatalf("the promoted desire replaced the current intention = %v, want %v", got, tc.replaces)
			}
		})
	}
}
