package network

import (
	"database/sql"
	"testing"
	"time"

	"github.com/rs/zerolog"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/roster"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// newTestRoster returns the roster of the characters in chars, reading their
// subclasses from db, with no access level defined. A test that creates no
// character needs none of the tables, nor ids.
func newTestRoster(t *testing.T, db *sql.DB, chars roster.CharacterStore, templates *player.TemplateTable, items *item.Table, npcs *npc.Table, ids *sequentialIDs) *roster.Roster {
	t.Helper()
	levels, err := admin.NewData(nil, nil)
	if err != nil {
		t.Fatalf("access levels: %v", err)
	}
	r, err := roster.New(chars, gamesql.NewSubclassStore(db), templates, items, npcs, ids, levels, roster.DefaultDeleteAfter, time.Now, zerolog.Nop())
	if err != nil {
		t.Fatalf("roster: %v", err)
	}
	return r
}
