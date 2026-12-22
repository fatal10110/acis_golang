package textfmt

import (
	"testing"
	"time"
)

// ---- from gameduration_test.go ----
func TestParseGameDuration(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    time.Duration
		wantErr bool
	}{
		{name: "seconds", in: "120sec", want: 120 * time.Second},
		{name: "minutes", in: "5min", want: 5 * time.Minute},
		{name: "hours", in: "2hour", want: 2 * time.Hour},
		{name: "no sentinel", in: "no", want: -time.Second},
		{name: "no sentinel case-insensitive", in: "NO", want: -time.Second},
		{name: "empty defaults to zero", in: "", want: 0},
		{name: "zero", in: "0sec", want: 0},
		{name: "largest seconds", in: "2147483647sec", want: 2147483647 * time.Second},
		{name: "largest minutes", in: "35791394min", want: 35791394 * time.Minute},
		{name: "largest hours", in: "596523hour", want: 596523 * time.Hour},
		{name: "no unit is an error", in: "120", wantErr: true},
		{name: "unknown unit is an error", in: "1day", wantErr: true},
		{name: "unit in another case is an error", in: "5SEC", wantErr: true},
		{name: "negative seconds are an error", in: "-5sec", wantErr: true},
		{name: "negative hours are an error", in: "-1hour", wantErr: true},
		{name: "seconds out of range", in: "2147483648sec", wantErr: true},
		{name: "minutes out of range", in: "35791395min", wantErr: true},
		{name: "hours out of range", in: "596524hour", wantErr: true},
		{name: "number out of range", in: "99999999999999999999sec", wantErr: true},
		{name: "malformed number is an error", in: "abcsec", wantErr: true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseGameDuration(c.in)
			if c.wantErr {
				if err == nil {
					t.Fatalf("ParseGameDuration(%q) error = nil, want error", c.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseGameDuration(%q) error = %v", c.in, err)
			}
			if got != c.want {
				t.Fatalf("ParseGameDuration(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

// ---- from legacyhash_test.go ----
// cases are known-good vectors for the algorithm, not values re-derived
// from the formula under test.
func TestLegacyStringHash(t *testing.T) {
	cases := []struct {
		in   string
		want int32
	}{
		{"", 0},
		{"a", 97},
		{"hello", 99162322},
		{"StatSet", -232503986},
		{"multisell/1.xml", 1568074198},
		{"Hello, World!", 1498789909},
		{"The quick brown fox jumps over the lazy dog", -609428141},
		{"123456", 1450575459},
		{"日本語", 25921943},
		{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", -1203646688},
	}

	for _, c := range cases {
		if got := LegacyStringHash(c.in); got != c.want {
			t.Errorf("LegacyStringHash(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}
