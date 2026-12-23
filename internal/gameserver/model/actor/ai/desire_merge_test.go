package ai

import (
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// snapshotOf is what a queue holds once every desire was added in order.
func snapshotOf(desires ...*Desire) []Desire {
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
		// which takes its own entry; other is nil for a kind that keeps one
		// entry at most.
		first, again, other *Desire
	}{
		{
			"attack: target, not the hold",
			&Desire{Kind: IntentionAttack, FinalTarget: near, MoveToTarget: true},
			&Desire{Kind: IntentionAttack, FinalTarget: near},
			&Desire{Kind: IntentionAttack, FinalTarget: far, MoveToTarget: true},
		},
		{
			"cast: target and skill, not the hold",
			&Desire{Kind: IntentionCast, FinalTarget: near, Skill: ref},
			&Desire{Kind: IntentionCast, FinalTarget: near, Skill: ref, MoveToTarget: true},
			&Desire{Kind: IntentionCast, FinalTarget: near, Skill: higher},
		},
		{
			"cast: another target",
			&Desire{Kind: IntentionCast, FinalTarget: near, Skill: ref},
			&Desire{Kind: IntentionCast, FinalTarget: near, Skill: ref},
			&Desire{Kind: IntentionCast, FinalTarget: far, Skill: ref},
		},
		{
			"flee: target, not the start or distance",
			&Desire{Kind: IntentionFlee, FinalTarget: near, Location: at, Distance: 300},
			&Desire{Kind: IntentionFlee, FinalTarget: near, Distance: 500},
			&Desire{Kind: IntentionFlee, FinalTarget: far, Location: at, Distance: 300},
		},
		{
			"follow: target",
			&Desire{Kind: IntentionFollow, FinalTarget: near},
			&Desire{Kind: IntentionFollow, FinalTarget: near},
			&Desire{Kind: IntentionFollow, FinalTarget: far},
		},
		{
			"move route: name",
			&Desire{Kind: IntentionMoveRoute, RouteName: "patrol"},
			&Desire{Kind: IntentionMoveRoute, RouteName: "patrol"},
			&Desire{Kind: IntentionMoveRoute, RouteName: "guard"},
		},
		{
			"move to: within 20 on the ground, not the facing",
			&Desire{Kind: IntentionMoveTo, Location: at, Standing: true, Heading: 7},
			&Desire{Kind: IntentionMoveTo, Location: location.Location{X: 112, Y: 216, Z: 300}},
			&Desire{Kind: IntentionMoveTo, Location: location.Location{X: 121, Y: 200, Z: 300}, Standing: true, Heading: 7},
		},
		{
			"move to: within 30 in height",
			&Desire{Kind: IntentionMoveTo, Location: at},
			&Desire{Kind: IntentionMoveTo, Location: location.Location{X: 100, Y: 200, Z: 270}, Standing: true, Heading: 9},
			&Desire{Kind: IntentionMoveTo, Location: location.Location{X: 100, Y: 200, Z: 331}},
		},
		{
			"nothing: always, not the timer",
			&Desire{Kind: IntentionNothing, Timer: 40},
			&Desire{Kind: IntentionNothing, Timer: 7},
			nil,
		},
		{
			"pick up: item",
			&Desire{Kind: IntentionPickUp, ItemObjectID: 5},
			&Desire{Kind: IntentionPickUp, ItemObjectID: 5},
			&Desire{Kind: IntentionPickUp, ItemObjectID: 6},
		},
		{
			"social: animation, not the hold",
			&Desire{Kind: IntentionSocial, ItemObjectID: 2, Timer: 1000},
			&Desire{Kind: IntentionSocial, ItemObjectID: 2, Timer: 5000},
			&Desire{Kind: IntentionSocial, ItemObjectID: 3, Timer: 1000},
		},
		{
			"wander: always, not the period",
			&Desire{Kind: IntentionWander, Timer: 5},
			&Desire{Kind: IntentionWander, Timer: 200},
			nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.first.Weight, tc.first.QueuedAt = 10, early
			tc.again.Weight, tc.again.QueuedAt = 5, late
			merged := *tc.first
			merged.Weight = 15
			if got := snapshotOf(tc.first, tc.again); !slices.Equal(got, []Desire{merged}) {
				t.Fatalf("queue after a repeat = %+v, want the first request at weight 15: %+v", got, merged)
			}
			if tc.other == nil {
				return
			}
			tc.other.Weight, tc.other.QueuedAt = 1, late
			first := *tc.first
			first.Weight = 10
			if got := snapshotOf(&first, tc.other); len(got) != 2 || got[0].Weight != 10 || got[1] != *tc.other {
				t.Fatalf("queue after another request = %+v, want both", got)
			}
		})
	}
}

// TestDesireKindsNeverMergeAcrossKinds pins that desires of two kinds aimed
// at one creature, or sharing a numeric id, stay apart.
func TestDesireKindsNeverMergeAcrossKinds(t *testing.T) {
	target := actor(2)
	desires := []*Desire{
		{Kind: IntentionAttack, FinalTarget: target, Weight: 1},
		{Kind: IntentionCast, FinalTarget: target, Weight: 1},
		{Kind: IntentionFlee, FinalTarget: target, Weight: 1},
		{Kind: IntentionFollow, FinalTarget: target, Weight: 1},
		{Kind: IntentionMoveRoute, Weight: 1},
		{Kind: IntentionMoveTo, Weight: 1},
		{Kind: IntentionNothing, Weight: 1},
		{Kind: IntentionPickUp, ItemObjectID: 5, Weight: 1},
		{Kind: IntentionSocial, ItemObjectID: 5, Weight: 1},
		{Kind: IntentionWander, Weight: 1},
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
	q.AddOrUpdate(&Desire{Kind: IntentionMoveTo, Weight: 10})
	q.AddOrUpdate(&Desire{Kind: IntentionMoveTo, Location: location.Location{X: 30}, Weight: 20})
	q.AddOrUpdate(&Desire{Kind: IntentionMoveTo, Location: location.Location{X: 90}, Weight: 1})
	between := &Desire{Kind: IntentionMoveTo, Location: location.Location{X: 15}, Weight: 3}
	q.AddOrUpdate(between)
	got := q.Snapshot()
	if len(got) != 3 || got[0].Weight != 13 || got[1].Weight != 23 || got[2].Weight != 1 {
		t.Fatalf("queue after the walk between = %+v, want weights 13, 23, 1", got)
	}
	q.RemoveIf(between.Equal)
	if got := q.Snapshot(); len(got) != 1 || got[0].Weight != 1 {
		t.Fatalf("queue after the walk between ended = %+v, want only the far walk", got)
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
		current, next *Desire
		replaces      bool
	}{
		{"attack held instead", &Desire{Kind: IntentionAttack, FinalTarget: near, MoveToTarget: true}, &Desire{Kind: IntentionAttack, FinalTarget: near}, false},
		{"attack on another", &Desire{Kind: IntentionAttack, FinalTarget: near}, &Desire{Kind: IntentionAttack, FinalTarget: far}, true},
		{"cast of the same skill", &Desire{Kind: IntentionCast, FinalTarget: near, Skill: ref}, &Desire{Kind: IntentionCast, FinalTarget: near, Skill: ref, MoveToTarget: true}, false},
		{"cast of another skill", &Desire{Kind: IntentionCast, FinalTarget: near, Skill: ref}, &Desire{Kind: IntentionCast, FinalTarget: near}, true},
		{"follow of the same creature", &Desire{Kind: IntentionFollow, FinalTarget: near}, &Desire{Kind: IntentionFollow, FinalTarget: near}, false},
		{"attack on the followed creature", &Desire{Kind: IntentionFollow, FinalTarget: near}, &Desire{Kind: IntentionAttack, FinalTarget: near}, true},
		{"flee from the same start", &Desire{Kind: IntentionFlee, FinalTarget: near, Location: at, Distance: 300}, &Desire{Kind: IntentionFlee, FinalTarget: near, Location: at, Distance: 500}, false},
		{"flee from another start", &Desire{Kind: IntentionFlee, FinalTarget: near, Location: at, Distance: 300}, &Desire{Kind: IntentionFlee, FinalTarget: near, Distance: 300}, true},
		{"flee from another creature", &Desire{Kind: IntentionFlee, FinalTarget: near, Location: at}, &Desire{Kind: IntentionFlee, FinalTarget: far, Location: at}, true},
		{"walk to the same point, facing", &Desire{Kind: IntentionMoveTo, Location: at}, &Desire{Kind: IntentionMoveTo, Location: at, Standing: true, Heading: 5}, false},
		{"walk one unit off", &Desire{Kind: IntentionMoveTo, Location: at}, &Desire{Kind: IntentionMoveTo, Location: location.Location{X: 101}}, true},
		{"nothing for another time", &Desire{Kind: IntentionNothing, Timer: 1}, &Desire{Kind: IntentionNothing, Timer: 2}, false},
		{"social held for longer", &Desire{Kind: IntentionSocial, ItemObjectID: 1, Timer: 1}, &Desire{Kind: IntentionSocial, ItemObjectID: 1, Timer: 2}, false},
		{"another social", &Desire{Kind: IntentionSocial, ItemObjectID: 1}, &Desire{Kind: IntentionSocial, ItemObjectID: 2}, true},
		{"the same item", &Desire{Kind: IntentionPickUp, ItemObjectID: 1}, &Desire{Kind: IntentionPickUp, ItemObjectID: 1}, false},
		{"another item", &Desire{Kind: IntentionPickUp, ItemObjectID: 1}, &Desire{Kind: IntentionPickUp, ItemObjectID: 2}, true},
		{"the same route", &Desire{Kind: IntentionMoveRoute, RouteName: "a"}, &Desire{Kind: IntentionMoveRoute, RouteName: "a"}, false},
		{"another route", &Desire{Kind: IntentionMoveRoute, RouteName: "a"}, &Desire{Kind: IntentionMoveRoute, RouteName: "b"}, true},
		{"wander over nothing", &Desire{Kind: IntentionNothing}, &Desire{Kind: IntentionWander}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			move := &recordingMove{}
			brain := NewAttackable(actor(1), move, &recordingAttack{})
			for _, d := range []*Desire{tc.current, tc.next} {
				move.cancelFollows = 0
				brain.Desires().Clear()
				brain.setLatched(intention{})
				brain.Desires().AddOrUpdate(d)
				if !brain.promoteNext() {
					t.Fatalf("%v desire not promoted", d.Kind)
				}
			}
			if got := move.cancelFollows == 1; got != tc.replaces {
				t.Fatalf("the promoted desire replaced the current intention = %v, want %v", got, tc.replaces)
			}
		})
	}
}
