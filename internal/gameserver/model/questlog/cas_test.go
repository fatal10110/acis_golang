package questlog

import (
	"sync"
	"sync/atomic"
	"testing"
)

// Of several compare-and-sets of one variable from 0 at once, one succeeds
// and writes; an unset variable counts as 0 and a sealed journal takes none
// (#5095).
func TestStateCompareAndSetIntAdmitsOne(t *testing.T) {
	j, st := seeded(quests[0], map[string]string{KeyState: "STARTED"})
	var won atomic.Int32
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			if st.CompareAndSetInt("spawned", 0, 1) {
				won.Add(1)
			}
		})
	}
	wg.Wait()
	if won.Load() != 1 {
		t.Fatalf("%d compare-and-sets succeeded, want one", won.Load())
	}
	if v, _ := st.Get("spawned"); v != "1" {
		t.Fatalf("spawned = %q, want 1", v)
	}
	if n := len(j.TakePending()); n != 1 {
		t.Fatalf("%d writes owed, want 1", n)
	}
	if !st.CompareAndSetInt("spawned", 1, 0) {
		t.Fatal("compare-and-set from the held value failed")
	}
	j.Seal()
	if st.CompareAndSetInt("spawned", 0, 1) {
		t.Fatal("a sealed journal took a compare-and-set")
	}
}
