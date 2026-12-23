package sql

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
)

// TestPetWritesRunAgain runs each pets-row write a second time, as a held
// write that landed unreported is: the row stays as the first run left it.
func TestPetWritesRunAgain(t *testing.T) {
	ctx := context.Background()
	store := NewPetStore(sqltest.SharedDB(t))
	const collar = 0x10005734
	saved := pet.State{Name: "Fenrir", Level: 15, CurHP: 37, CurMP: 5, Exp: 100, SP: 7, Fed: 700}
	eaten := saved
	eaten.Fed = 650

	for _, tc := range []struct {
		name string
		run  func() error
		want *pet.State
	}{
		{"meal without a row", func() error { return store.SaveFed(ctx, collar, 650) }, nil},
		{"save", func() error { return store.Save(ctx, collar, saved) }, &saved},
		{"meal", func() error { return store.SaveFed(ctx, collar, 650) }, &eaten},
		{"delete", func() error { return store.DeleteByItemObjectID(ctx, collar) }, nil},
	} {
		for run := 1; run <= 2; run++ {
			if err := tc.run(); err != nil {
				t.Fatalf("%s, run %d: %v", tc.name, run, err)
			}
			got, ok, err := store.Get(ctx, collar)
			if err != nil || ok != (tc.want != nil) || (ok && got != *tc.want) {
				t.Fatalf("%s, run %d: row = %+v ok=%v err=%v, want %+v", tc.name, run, got, ok, err, tc.want)
			}
		}
	}
}
