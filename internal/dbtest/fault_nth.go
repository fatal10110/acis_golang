package dbtest

import (
	"strings"
	"sync"
)

// FailNth makes the n-th statement executed or query run from now on f's
// handles whose SQL contains match fail with ErrFault, once; every other
// statement, before and after it, runs. A suite uses it to fail one write in
// the middle of a chain, such as the second row of a multi-row insert, or to
// prove a read is not repeated. A later call replaces a pending one.
func (f *Fault) FailNth(match string, n int) { f.nth.set(match, n, false) }

// ArmAtNth is FailNth with f armed from that statement on: neither it nor
// anything after it reaches the database, and a transaction it was part of
// is rolled back. The rows are then what a process killed right before the
// statement leaves behind. It replaces a pending FailNth, and one replaces it.
func (f *Fault) ArmAtNth(match string, n int) { f.nth.set(match, n, true) }

// refuses reports whether a statement running query fails: f is armed, or
// query is the one a pending FailNth or ArmAtNth names.
func (f *Fault) refuses(query string) bool {
	if f.armed.Load() {
		return true
	}
	hit, arms := f.nth.hit(query)
	if arms {
		f.Arm()
	}
	return hit
}

// nthFault is the one pending FailNth or ArmAtNth of a Fault.
type nthFault struct {
	mu    sync.Mutex
	match string
	left  int
	// arms has the statement arm the fault as it fails (ArmAtNth).
	arms bool
}

func (n *nthFault) set(match string, left int, arms bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.match, n.left, n.arms = match, left, arms
}

// targets reports whether query is one a pending FailNth counts.
func (n *nthFault) targets(query string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.match != "" && strings.Contains(query, n.match)
}

// hit counts query against the pending FailNth and reports whether it is
// the statement to fail, which ends the FailNth, and whether it arms the
// fault.
func (n *nthFault) hit(query string) (hit, arms bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.match == "" || !strings.Contains(query, n.match) {
		return false, false
	}
	n.left--
	if n.left > 0 {
		return false, false
	}
	n.match = ""
	return true, n.arms
}
