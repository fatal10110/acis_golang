package config

import (
	"bytes"
	"slices"
	"testing"

	"github.com/rs/zerolog"
)

// TestBoolWarnsOnValuesOtherThanTrueOrFalse: a bool value that is neither
// true nor false, in any letter case, reads false and is reported with its
// key; true, false and an absent key are not (#4705).
func TestBoolWarnsOnValuesOtherThanTrueOrFalse(t *testing.T) {
	p, err := ParseString("A = True\nB = FALSE\nC = yes\nD =\nList = true;1;False\nEnableAcceptFilter = on\n")
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	p = p.WithLogger(zerolog.New(&logged))

	for key, want := range map[string]bool{"A": true, "B": false} {
		if got := p.Bool(key, !want); got != want {
			t.Errorf("Bool(%s) = %v, want %v", key, got, want)
		}
	}
	if logged.Len() != 0 {
		t.Fatalf("true/false values logged %q, want nothing", logged.String())
	}

	for _, key := range []string{"C", "D"} {
		if p.Bool(key, true) {
			t.Errorf("Bool(%s) = true, want false", key)
		}
	}
	if got := p.Bools("List", nil); !slices.Equal(got, []bool{true, false, false}) {
		t.Errorf("Bools(List) = %v, want [true false false]", got)
	}
	filter, err := AcceptFilter(p)
	if err != nil {
		t.Fatal(err)
	}
	if filter.Enabled {
		t.Error("AcceptFilter.Enabled = true, want false")
	}

	const msg = `,"message":"config value is neither true nor false; reading it as false"}` + "\n"
	want := `{"level":"warn","key":"C","value":"yes"` + msg +
		`{"level":"warn","key":"D","value":""` + msg +
		`{"level":"warn","key":"List","value":"1"` + msg +
		`{"level":"warn","key":"EnableAcceptFilter","value":"on"` + msg
	if logged.String() != want {
		t.Fatalf("logged\n%s\nwant\n%s", logged.String(), want)
	}
}
