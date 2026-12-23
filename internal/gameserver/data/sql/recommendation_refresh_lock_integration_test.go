package sql

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
)

// TestRecommendationStoreRefreshDailyWaitsForCharacterWrites pins that a
// characters row another connection is writing while the refresh runs, as
// entering the world does, is waited for and refreshed as that write left
// it, rather than failing the refresh of every character.
func TestRecommendationStoreRefreshDailyWaitsForCharacterWrites(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db := sqltest.SharedDB(t)
	chars := NewCharacterStore(db)
	store := NewRecommendationStore(db)
	const first, entering = 0x10000031, 0x10000032
	seedRecommendationRow(t, chars, first, "First", 40, 10, 0)
	seedRecommendationRow(t, chars, entering, "Entering", 40, 10, 0)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE characters SET online = 1, rec_have = 20 WHERE obj_Id = ?`, entering); err != nil {
		t.Fatalf("write the entering character: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- store.RefreshDaily(ctx, 1, nil) }()
	// The refresh is at the row the open transaction holds, whether it
	// waits there to read it or to update it.
	waitForStatement(ctx, t, tx, done, "SELECT obj_Id", "UPDATE characters SET rec_left")
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	if err := <-done; err != nil {
		t.Fatalf("RefreshDaily: %v", err)
	}
	for id, want := range map[int32]int{first: 7, entering: 17} {
		c, err := chars.Get(ctx, id)
		if err != nil {
			t.Fatalf("Get %d: %v", id, err)
		}
		if c.RecommendationsHave() != want || c.RecommendationsLeft() != 9 {
			t.Errorf("character %d: have %d left %d, want %d and 9", id, c.RecommendationsHave(), c.RecommendationsLeft(), want)
		}
	}
}
