package xml

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestIntAttrsRejectMalformedValues: an integer attribute that is empty,
// padded, non-numeric or out of int32 range fails the load, naming the
// attribute and the file, and a required one that is absent fails the same
// way. The decoder's own int conversion would read the empty and absent cases
// as 0 and trim the padding.
func TestIntAttrsRejectMalformedValues(t *testing.T) {
	t.Parallel()

	fields := []struct {
		name     string
		attr     string
		doc      string
		optional bool
		load     func(path string) (int, error)
	}{
		{
			name: "teleport list npcId", attr: "npcId",
			doc: `<list><telPosList %s><loc desc="a" priceId="57" priceCount="1" x="1" y="2" z="3"/></telPosList></list>`,
			load: func(path string) (int, error) {
				table, err := LoadTeleports(path)
				if err != nil {
					return 0, err
				}
				for id := range table {
					return id, nil
				}
				return 0, fmt.Errorf("no teleport list loaded")
			},
		},
		{
			name: "instant teleport list npcId", attr: "npcId",
			doc: `<list><telPosList %s><loc x="1" y="2" z="3"/></telPosList></list>`,
			load: func(path string) (int, error) {
				table, err := LoadInstantTeleports(path)
				if err != nil {
					return 0, err
				}
				for id := range table {
					return id, nil
				}
				return 0, fmt.Errorf("no instant teleport list loaded")
			},
		},
	}

	values := []struct {
		name    string
		absent  bool
		value   string
		want    int
		wantErr bool
	}{
		{name: "plain value", value: "12", want: 12},
		{name: "negative value", value: "-12", want: -12},
		{name: "empty value is rejected", value: "", wantErr: true},
		{name: "padded value is rejected", value: " 12 ", wantErr: true},
		{name: "non-numeric value is rejected", value: "abc", wantErr: true},
		{name: "int32 overflow is rejected", value: "2147483648", wantErr: true},
		{name: "int32 underflow is rejected", value: "-2147483649", wantErr: true},
		{name: "absent", absent: true},
	}

	for _, f := range fields {
		for _, v := range values {
			t.Run(f.name+"/"+v.name, func(t *testing.T) {
				t.Parallel()
				attr := ""
				if !v.absent {
					attr = fmt.Sprintf(`%s=%q`, f.attr, v.value)
				}
				path := filepath.Join(t.TempDir(), "fixture.xml")
				writeXMLFixture(t, path, fmt.Sprintf(f.doc, attr))

				got, err := f.load(path)
				wantErr := v.wantErr || (v.absent && !f.optional)
				if wantErr {
					if err == nil {
						t.Fatalf("load(%s) = %d, want a rejection", attr, got)
					}
					// The attribute must be named as the failing one, not
					// merely appear somewhere (the temp path embeds the
					// subtest name, and a sibling attribute may share a
					// suffix, e.g. castleId and id).
					named := regexp.MustCompile(`(^|[^A-Za-z0-9])` + f.attr + `( is required|: )`)
					if msg := err.Error(); !named.MatchString(msg) || !strings.Contains(msg, path) {
						t.Fatalf("load(%s) error %q does not name attribute %q and file %q", attr, msg, f.attr, path)
					}
					return
				}
				if err != nil {
					t.Fatalf("load(%s) error: %v", attr, err)
				}
				if got != v.want {
					t.Fatalf("load(%s) = %d, want %d", attr, got, v.want)
				}
			})
		}
	}
}
