package admin

import (
	"strconv"
	"sync"
	"testing"
)

// testGM is a game master known by its name.
type testGM string

func (g testGM) CharacterName() string { return string(g) }

// TestGMList pins the roster's membership rules: registration order kept,
// a re-added member keeping its place, hidden members visible only when
// asked for, Toggle flipping members only, and Remove dropping one.
func TestGMList(t *testing.T) {
	var l GMList
	if l.Online(true) {
		t.Fatal("empty list reports a GM online")
	}
	l.Add(testGM("a"), false)
	l.Add(testGM("b"), true)
	l.Add(testGM("c"), false)
	l.Add(testGM("a"), true)
	if got := l.Entries(true); len(got) != 3 || got[0] != (GMEntry{testGM("a"), true}) || got[1].Player != testGM("b") || got[2].Player != testGM("c") {
		t.Fatalf("Entries(true) = %v", got)
	}
	if got := l.Entries(false); len(got) != 1 || got[0].Player != testGM("c") {
		t.Fatalf("Entries(false) = %v", got)
	}
	if hidden, ok := l.Toggle(testGM("c")); !ok || !hidden {
		t.Fatalf("Toggle(c) = %v %v, want hidden", hidden, ok)
	}
	if l.Online(false) || !l.Online(true) {
		t.Fatal("all-hidden list: Online(false) must be false, Online(true) true")
	}
	if _, ok := l.Toggle(testGM("z")); ok {
		t.Fatal("Toggle of a non-member reported ok")
	}
	l.Remove(testGM("b"))
	if l.Contains(testGM("b")) || !l.Contains(testGM("a")) || len(l.Entries(true)) != 2 {
		t.Fatalf("after Remove(b): %v", l.Entries(true))
	}
}

// TestGMListConcurrent exercises the roster from several goroutines under
// the race detector.
func TestGMListConcurrent(t *testing.T) {
	var l GMList
	var wg sync.WaitGroup
	for i := range 8 {
		gm := testGM(strconv.Itoa(i))
		wg.Go(func() {
			for j := range 100 {
				l.Add(gm, j%2 == 0)
				l.Toggle(gm)
				l.Entries(true)
				l.Online(false)
				l.Remove(gm)
			}
		})
	}
	wg.Wait()
	if l.Online(true) {
		t.Fatalf("roster after every member left = %v", l.Entries(true))
	}
}
