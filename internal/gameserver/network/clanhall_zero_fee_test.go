package network

import (
	"context"
	"testing"
)

// A fee of nothing is covered by any warehouse, one holding no adena
// included: nothing is taken and there is no row to land.
func TestTakeAdenaOfNothingIsCovered(t *testing.T) {
	for _, tc := range []struct {
		name string
		held int
	}{
		{"with adena", 5000},
		{"without adena", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			link, flusher := newLandingLink(t, tc.held)
			landing, ok := ClanHallBank(link).TakeAdena(landingClan, 0)
			if !ok {
				t.Fatal("TakeAdena refused a fee of nothing")
			}
			if landing != nil {
				if err := landing(context.Background()); err != nil {
					t.Fatalf("landing: %v", err)
				}
			}
			if got := flusher.flushed(); len(got) != 0 {
				t.Fatalf("a fee of nothing flushed %v", got)
			}
			wh, err := link.clanWarehouse(landingClan)
			if err != nil {
				t.Fatal(err)
			}
			if got := wh.Adena(); got != tc.held {
				t.Fatalf("warehouse adena = %d, want %d", got, tc.held)
			}
		})
	}
}
