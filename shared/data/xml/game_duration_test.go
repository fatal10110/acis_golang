package xml

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// respawnFixture is a one-maker spawnlist whose entry carries entryAttrs and
// whose single private carries privateAttrs.
func respawnFixture(entryAttrs, privateAttrs string) string {
	return `<?xml version="1.0"?><list>
		<territory name="a" minZ="0" maxZ="1"><node x="0" y="0"/><node x="1" y="0"/><node x="1" y="1"/></territory>
		<npcmaker name="maker" territory="a" maximumNpcs="1"><npc id="1" total="1" ` + entryAttrs + `>
			<privates><private id="2" weight="1" ` + privateAttrs + `/></privates>
		</npc></npcmaker>
	</list>`
}

func TestLoadSpawnlistReportsBadRespawn(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"120", "1day", "-5sec", "596524hour"} {
		for _, tc := range []struct{ key, entryAttrs, privateAttrs string }{
			{key: "respawn", entryAttrs: `respawn="` + value + `"`},
			{key: "respawnRand", entryAttrs: `respawn="60sec" respawnRand="` + value + `"`},
			{key: "respawn", privateAttrs: `respawn="` + value + `"`},
		} {
			dir := t.TempDir()
			writeXMLFixture(t, filepath.Join(dir, "19_21.xml"), respawnFixture(tc.entryAttrs, tc.privateAttrs))
			_, err := LoadSpawnlist(dir, 1)
			if err == nil {
				t.Fatalf("LoadSpawnlist(entry %q, private %q) error = nil, want error", tc.entryAttrs, tc.privateAttrs)
			}
			if !strings.Contains(err.Error(), tc.key+": ") || !strings.Contains(err.Error(), value) {
				t.Fatalf("LoadSpawnlist(entry %q, private %q) error = %v, want it to name %s and %q", tc.entryAttrs, tc.privateAttrs, err, tc.key, value)
			}
		}
	}
}

func TestLoadSpawnlistKeepsNeverAndAbsentRespawn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		attrs string
		want  time.Duration
	}{
		{attrs: ``, want: 0},
		{attrs: `respawn="no"`, want: -time.Second},
	} {
		dir := t.TempDir()
		writeXMLFixture(t, filepath.Join(dir, "19_21.xml"), respawnFixture(tc.attrs, tc.attrs))
		list, err := LoadSpawnlist(dir, 1)
		if err != nil {
			t.Fatalf("LoadSpawnlist(%q): %v", tc.attrs, err)
		}
		entry := list.Makers()[0].Entries[0]
		if entry.RespawnDelay != tc.want || entry.Privates[0].RespawnDelay != tc.want {
			t.Fatalf("LoadSpawnlist(%q) entry, private delay = %v, %v, want %v", tc.attrs, entry.RespawnDelay, entry.Privates[0].RespawnDelay, tc.want)
		}
	}
}

func TestBuildNPCPrivateReportsBadRespawn(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"120", "1day", "-5sec", "596524hour"} {
		_, err := buildNPCPrivate(attrSet{"id": "20001", "weight": "1", "respawn": value}.values())
		if err == nil || !strings.Contains(err.Error(), "respawn: ") {
			t.Fatalf("buildNPCPrivate(respawn=%q) error = %v, want a respawn error", value, err)
		}
	}
}
