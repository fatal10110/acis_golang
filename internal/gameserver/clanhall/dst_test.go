package clanhall

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestNextSiegeDateMatchesReference replays testdata/dst.golden, "hall
// <zone> <local time> <days;months;years;hour;minute> => <now ms> <date ms>"
// from the reference calendar code (internal/gameserver/testdata/dst/run.sh):
// the date steps keep their day where the clock changes offset (a zone whose
// clock changes at midnight included), and an hour the clock skips or
// repeats resolves as the reference calendar does.
func TestNextSiegeDateMatchesReference(t *testing.T) {
	f, err := os.Open("testdata/dst.golden")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var kind, zone, local, config string
		var now, want int64
		if _, err := fmt.Sscanf(strings.Replace(sc.Text(), "=>", "", 1), "%s %s %s %s %d %d", &kind, &zone, &local, &config, &now, &want); err != nil {
			t.Fatalf("golden line %q: %v", sc.Text(), err)
		}
		var schedule []int
		for _, v := range strings.Split(config, ";") {
			n, err := strconv.Atoi(v)
			if err != nil {
				t.Fatalf("golden line %q: %v", sc.Text(), err)
			}
			schedule = append(schedule, n)
		}
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := NextSiegeDate(time.UnixMilli(now).In(loc), schedule); got.UnixMilli() != want {
			t.Errorf("NextSiegeDate(%s %s, %s) = %s, want %s", zone, local, config, got, time.UnixMilli(want).In(loc))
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
