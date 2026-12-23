package sql

import (
	"context"
	"reflect"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
)

func seedRecommendationRow(t *testing.T, store *CharacterStore, id int32, name string, level, have, left int) {
	t.Helper()
	ctx := context.Background()
	c := testCharacter(id, name)
	if err := store.Create(ctx, c); err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	if _, err := store.db.ExecContext(ctx, `UPDATE characters SET level = ?, rec_have = ?, rec_left = ? WHERE obj_Id = ?`, level, have, left, id); err != nil {
		t.Fatalf("seed %s: %v", name, err)
	}
}

// TestRecommendationStoreGiveAndReload covers a recommendation's writes and
// their reload: the record and the giver's remaining count, then the
// target's count, which the character row read restores.
func TestRecommendationStoreGiveAndReload(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	chars := NewCharacterStore(db)
	store := NewRecommendationStore(db)
	seedRecommendationRow(t, chars, 0x10000001, "Giver", 30, 0, 6)
	seedRecommendationRow(t, chars, 0x10000002, "Target", 30, 4, 0)

	if ids, err := store.ListRecommended(ctx, 0x10000001); err != nil || len(ids) != 0 {
		t.Fatalf("ListRecommended before any = %v, %v; want none", ids, err)
	}
	if err := store.Give(ctx, 0x10000001, 0x10000002, 5); err != nil {
		t.Fatalf("Give: %v", err)
	}
	if err := store.Receive(ctx, 0x10000002, 5); err != nil {
		t.Fatalf("Receive: %v", err)
	}
	ids, err := store.ListRecommended(ctx, 0x10000001)
	if err != nil || !reflect.DeepEqual(ids, []int32{0x10000002}) {
		t.Fatalf("ListRecommended = %v, %v; want [target]", ids, err)
	}
	giver, err := chars.Get(ctx, 0x10000001)
	if err != nil {
		t.Fatalf("Get giver: %v", err)
	}
	target, err := chars.Get(ctx, 0x10000002)
	if err != nil {
		t.Fatalf("Get target: %v", err)
	}
	if giver.RecommendationsLeft() != 5 || target.RecommendationsHave() != 5 {
		t.Fatalf("reloaded giver left %d, target have %d; want 5 and 5", giver.RecommendationsLeft(), target.RecommendationsHave())
	}
	// A record stored already does not keep the remaining count from being
	// stored: the first run may have stopped between the two.
	if err := store.Give(ctx, 0x10000001, 0x10000002, 4); err != nil {
		t.Fatalf("Give over a stored record: %v", err)
	}
	if giver, err := chars.Get(ctx, 0x10000001); err != nil || giver.RecommendationsLeft() != 4 {
		t.Fatalf("giver after a second Give: %v; want 4 left", err)
	}
}

// TestRecommendationStoreReceiveKeepsTheHigherCount pins that the counts of
// several givers store the highest in whatever order they are written.
func TestRecommendationStoreReceiveKeepsTheHigherCount(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	chars := NewCharacterStore(db)
	store := NewRecommendationStore(db)
	seedRecommendationRow(t, chars, 0x10000021, "Popular", 30, 7, 0)

	for _, step := range []struct{ write, want int }{{9, 9}, {8, 9}, {9, 9}, {255, 255}} {
		if err := store.Receive(ctx, 0x10000021, step.write); err != nil {
			t.Fatalf("Receive %d: %v", step.write, err)
		}
		c, err := chars.Get(ctx, 0x10000021)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if c.RecommendationsHave() != step.want {
			t.Fatalf("have after Receive %d = %d, want %d", step.write, c.RecommendationsHave(), step.want)
		}
	}
}

// TestRecommendationStoreRefreshDaily pins the stored half of the daily
// refresh: the record is emptied and each row's counters are reset by its
// stored level (under 20: 3 left, 1 lost; under 40: 6 and 2; else 9 and 3),
// never below zero.
func TestRecommendationStoreRefreshDaily(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	chars := NewCharacterStore(db)
	store := NewRecommendationStore(db)
	rows := []struct {
		id                 int32
		level, have, left  int
		wantHave, wantLeft int
	}{
		{0x10000011, 19, 0, 0, 0, 3},
		{0x10000012, 20, 10, 1, 8, 6},
		{0x10000013, 39, 1, 0, 0, 6},
		{0x10000014, 40, 255, 2, 252, 9},
	}
	for i, r := range rows {
		seedRecommendationRow(t, chars, r.id, "Daily"+string(rune('A'+i)), r.level, r.have, r.left)
	}
	if err := store.Give(ctx, 0x10000011, 0x10000012, 0); err != nil {
		t.Fatalf("Give: %v", err)
	}
	if err := store.Receive(ctx, 0x10000012, 11); err != nil {
		t.Fatalf("Receive: %v", err)
	}
	rows[1].wantHave = 9 // 11 held before the refresh

	// Counts not stored yet: a higher one stands in, a lower one does not.
	rows[2].wantHave = 3 // 5 held before the refresh
	if err := store.RefreshDaily(ctx, 1, map[int32]int{0x10000013: 5, 0x10000014: 254}); err != nil {
		t.Fatalf("RefreshDaily: %v", err)
	}
	if ids, err := store.ListRecommended(ctx, 0x10000011); err != nil || len(ids) != 0 {
		t.Fatalf("ListRecommended after refresh = %v, %v; want none", ids, err)
	}
	for _, r := range rows {
		c, err := chars.Get(ctx, r.id)
		if err != nil {
			t.Fatalf("Get %d: %v", r.id, err)
		}
		if c.RecommendationsHave() != r.wantHave || c.RecommendationsLeft() != r.wantLeft {
			t.Errorf("level %d: have %d left %d, want %d and %d", r.level, c.RecommendationsHave(), c.RecommendationsLeft(), r.wantHave, r.wantLeft)
		}
	}
}

// TestRecommendationStoreRefreshDailyOnce pins that a day's refresh is stored
// once however often it runs, as after a commit that landed unreported, that
// Counts names the day the counters include, and that a later day's refresh,
// or another run's of the same day, is stored.
func TestRecommendationStoreRefreshDailyOnce(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	const id = 0x10000041
	seedRecommendationRow(t, NewCharacterStore(db), id, "Once", 40, 20, 0)
	store, restarted := NewRecommendationStore(db), NewRecommendationStore(db)
	for i, step := range []struct {
		store               *RecommendationStore
		day, have, included int
	}{{store, 0, 20, 0}, {store, 1, 17, 1}, {store, 1, 17, 1}, {store, 2, 14, 2}, {restarted, 1, 11, 1}} {
		if step.day > 0 {
			if err := step.store.RefreshDaily(ctx, step.day, nil); err != nil {
				t.Fatalf("step %d: RefreshDaily: %v", i, err)
			}
		}
		have, _, included, err := step.store.Counts(ctx, id)
		if err != nil || have != step.have || included != step.included {
			t.Fatalf("step %d: Counts = %d, day %d, %v; want %d, day %d", i, have, included, err, step.have, step.included)
		}
	}
}
