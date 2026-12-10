package htmltext_test

import (
	"bufio"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/htmltext"
)

// TestValueMatchesReferenceProbe replays the html rows of the textfmt probe
// output: the placeholder replacement of NpcHtmlMessage.replace(String, String).
// The probe and its golden live with textfmt in the shared module.
func TestValueMatchesReferenceProbe(t *testing.T) {
	f, err := os.Open("../../../shared/commons/textfmt/testdata/format.golden")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	rows := 0
	sc := bufio.NewScanner(f)
	for line := 1; sc.Scan(); line++ {
		fields := strings.Split(sc.Text(), " ")
		if fields[0] != "html" {
			continue
		}
		if len(fields) != 3 {
			t.Fatalf("malformed golden line %d %q", line, sc.Text())
		}
		rows++
		in := unhex(t, line, fields[1])
		got := htmltext.Value(in)
		if fields[2] == "EXC" {
			// The reference throws on these values and the page is not sent;
			// htmltext.Value keeps the page by reading the backslash as quoting
			// the next character and a trailing one as itself.
			if !strings.Contains(in, `\`) {
				t.Errorf("line %d: %q has no backslash yet the reference rejects it", line, in)
			}
			continue
		}
		if want := unhex(t, line, fields[2]); got != want {
			t.Errorf("line %d: htmltext.Value(%q) = %q, want %q", line, in, got, want)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if rows < 20 {
		t.Errorf("golden has %d html lines", rows)
	}
}

func unhex(t *testing.T, line int, s string) string {
	t.Helper()
	if s == "-" {
		return ""
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("line %d: %v", line, err)
	}
	return string(b)
}
