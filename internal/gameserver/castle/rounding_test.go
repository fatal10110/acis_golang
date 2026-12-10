package castle

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/residence"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	"github.com/rs/zerolog"
)

// TestSystemTaxCutRoundsTheProductFirst pins the system cut at a rate whose
// product rounds to a whole number: 80% of 5 is 4, leaving 1. Rounding only
// after the subtraction leaves just under 1, which truncates to 0.
func TestSystemTaxCutRoundsTheProductFirst(t *testing.T) {
	data, err := castledata.NewCastle(castledata.CastleAttrs{
		ID: 1, CircletID: 6838, Alias: "gludio_castle", Name: "Gludio Castle",
		Tax: residence.Tax{Rate: 15, SysgetRate: 80},
	}, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	table, err := castledata.NewTable([]*castledata.Castle{data})
	if err != nil {
		t.Fatal(err)
	}
	clans := testClans()
	owner, _ := clans.Get(lords)
	owner.SetCastleID(1)
	m := NewManager(table, clans, &recordingStore{}, nil, zerolog.Nop())
	m.Restore([]Row{{ID: 1, CurrentTaxPercent: 15, NextTaxPercent: 15}}, []Owner{{lords, 1}})

	c := castleOf(t, m, 1)
	c.RiseTaxRevenue(5)
	if got := c.TaxRevenue(); got != 1 {
		t.Fatalf("revenue = %d, want 1", got)
	}
}
