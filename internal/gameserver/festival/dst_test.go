package festival

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// TestScoreDateMatchesReference replays testdata/dst.golden, "festival
// <zone> <local time> => <score ms> <year/month/day>" from the reference
// calendar code (internal/gameserver/testdata/dst/run.sh): around midnight on
// the days before and of each clock change, a zone whose clock changes at
// midnight included.
func TestScoreDateMatchesReference(t *testing.T) {
	f, err := os.Open("testdata/dst.golden")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var kind, zone, local, want string
		var millis int64
		if _, err := fmt.Sscanf(strings.Replace(sc.Text(), "=>", "", 1), "%s %s %s %d %s", &kind, &zone, &local, &millis, &want); err != nil {
			t.Fatalf("golden line %q: %v", sc.Text(), err)
		}
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := scoreDate(time.UnixMilli(millis).In(loc)); got != want {
			t.Errorf("scoreDate(%s %s) = %s, want %s", zone, local, got, want)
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
