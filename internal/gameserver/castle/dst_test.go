package castle

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// TestSiegeHourMatchesReference replays testdata/dst.golden, "castlehour
// <zone> <local date> <hour> => <date ms> <moved ms>" from the reference
// calendar code (internal/gameserver/testdata/dst/run.sh): the siege hour set
// on a stored 18:00 date the day before and the day of each clock change,
// hours past 23 and below 0 rolling the day, an hour the clock skips or
// repeats resolving as the reference calendar does.
func TestSiegeHourMatchesReference(t *testing.T) {
	f, err := os.Open("testdata/dst.golden")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var kind, zone, local string
		var hour int
		var date, want int64
		if _, err := fmt.Sscanf(strings.Replace(sc.Text(), "=>", "", 1), "%s %s %s %d %d %d", &kind, &zone, &local, &hour, &date, &want); err != nil {
			t.Fatalf("golden line %q: %v", sc.Text(), err)
		}
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := siegeHourAt(time.UnixMilli(date).In(loc), hour); got.UnixMilli() != want {
			t.Errorf("siegeHourAt(%s %s, %d) = %s, want %s", zone, local, hour, got, time.UnixMilli(want).In(loc))
		}
		rows++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if rows == 0 {
		t.Fatal("empty golden")
	}
}
