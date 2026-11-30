package admin

import (
	"errors"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
)

// TestAdminReloadFailureKeepsTheTable pins that a table its reload cannot
// read stays in force: the game master is answered the usage, and what is
// read after it still comes from the booted templates.
func TestAdminReloadFailureKeepsTheTable(t *testing.T) {
	t.Parallel()
	srv, _ := bootTemplateReload(t, dropItemTable("Wolf Pelt"), reloadSkillTable(false), network.DataReloads{
		Items: func() (*item.Table, error) {
			return dropItemTable("Wolf Fur"), errors.New("broken items file")
		},
	})
	gm := srv.Client

	assertTexts(t, exchange(t, gm, encodeBuildCmd("reload items")), reloadUsage...)
	if page := infoPage(t, gm, "info drop"); !strings.Contains(page, peltRow("Wolf Pelt")) {
		t.Fatalf("drop page after the failed reload = %q, want the booted pelt name", page)
	}
}
