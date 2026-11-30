package config

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
)

// TestLoadFileReportsWarningsToItsLogger: a loaded file reports its
// missing-key and malformed-value warnings, unchanged in text and fields,
// to the logger it was loaded with, and properties re-pointed with
// WithLogger read the same values but report to their own logger only.
func TestLoadFileReportsWarningsToItsLogger(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.properties")
	if err := os.WriteFile(path, []byte("Present = yes\nPairs = 57\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var loaded, other bytes.Buffer
	p, err := LoadFile(path, zerolog.New(&loaded))
	if err != nil {
		t.Fatal(err)
	}
	q := p.WithLogger(zerolog.New(&other))

	if got := p.String("Absent", "fallback"); got != "fallback" {
		t.Fatalf("String(Absent) = %q, want fallback", got)
	}
	if got := p.IntPairs("Pairs", ""); got != nil {
		t.Fatalf("IntPairs(Pairs) = %v, want nil", got)
	}
	const want = `{"level":"warn","key":"Absent","default":"fallback","message":"config property missing; using default value"}` + "\n" +
		`{"level":"warn","key":"Pairs","entry":"57","message":"config item pair malformed, want first-second; using empty list"}` + "\n"
	if loaded.String() != want {
		t.Fatalf("loaded logger got\n%s\nwant\n%s", loaded.String(), want)
	}
	if other.Len() != 0 {
		t.Fatalf("re-pointed logger got %q before it was read", other.String())
	}

	if got := q.String("Present", ""); got != "yes" {
		t.Fatalf("WithLogger String(Present) = %q, want yes", got)
	}
	loaded.Reset()
	q.String("Absent", "fallback")
	if loaded.Len() != 0 || other.String() != want[:bytes.IndexByte([]byte(want), '\n')+1] {
		t.Fatalf("WithLogger warning: loaded %q, re-pointed %q", loaded.String(), other.String())
	}
}
