package dbtest

import (
	"context"
	"errors"
	"testing"
)

// TestFaultArmAtNthEndsEverythingFromThatStatement proves ArmAtNth leaves the
// rows a process killed before the n-th matching statement would: what landed
// before it stays, its open transaction is undone, and nothing after it lands.
func TestFaultArmAtNthEndsEverythingFromThatStatement(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := NewDB(t, "CREATE TABLE rows_t (id INT PRIMARY KEY)", "CREATE TABLE other_t (id INT PRIMARY KEY)")
	fault := &Fault{}
	faulty := fault.Wrap(t, db)

	fault.ArmAtNth("INSERT INTO rows_t", 2)
	if _, err := faulty.ExecContext(ctx, "INSERT INTO rows_t VALUES (?)", 1); err != nil {
		t.Fatalf("first matching insert: %v", err)
	}
	tx, err := faulty.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO other_t VALUES (1)"); err != nil {
		t.Fatalf("unmatched insert: %v", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO rows_t VALUES (?)", 2); !errors.Is(err, ErrFault) {
		t.Fatalf("second matching insert = %v, want ErrFault", err)
	}
	if err := tx.Commit(); !errors.Is(err, ErrFault) {
		t.Fatalf("commit after the fault = %v, want ErrFault", err)
	}
	if _, err := faulty.ExecContext(ctx, "INSERT INTO other_t VALUES (2)"); !errors.Is(err, ErrFault) {
		t.Fatalf("later insert = %v, want ErrFault", err)
	}

	var rows, others int
	if err := db.QueryRowContext(ctx, "SELECT (SELECT COUNT(*) FROM rows_t), (SELECT COUNT(*) FROM other_t)").Scan(&rows, &others); err != nil {
		t.Fatalf("count: %v", err)
	}
	if rows != 1 || others != 0 {
		t.Fatalf("rows_t, other_t = %d, %d rows, want 1, 0", rows, others)
	}
}
