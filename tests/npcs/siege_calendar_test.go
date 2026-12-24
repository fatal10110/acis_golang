package npcs

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestSiegeCalendarTakesOneOfTwoHourChoices: two talkers who both passed the
// window check pick an hour at once on a running calendar. The siege engine
// takes exactly one, and the stored date is that one's, closed to change
// (#5114).
func TestSiegeCalendarTakesOneOfTwoHourChoices(t *testing.T) {
	t.Parallel()
	day := gameservertest.BootTime().AddDate(0, 0, 3)
	at := func(hour int) int64 {
		return time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, time.Local).UnixMilli()
	}
	w := bootChamberlain(t, commandSetup{extra: []gameservertest.Option{
		gameservertest.WithSieges(siege.DefaultConfig()),
		gameservertest.WithClanSeed(func(db *sql.DB) {
			seedResidenceChat(t, db, residenceSetup{})
			if _, err := db.ExecContext(context.Background(),
				"UPDATE castle SET siegeDate = ?, regTimeOver = 'false' WHERE id = ?", at(18), taxCastleID); err != nil {
				t.Fatalf("seed siege date: %v", err)
			}
		}),
	}})
	c, _ := w.srv.Castles.Get(taxCastleID)
	if got := w.srv.Sieges.DateState(c); got != siege.DateOpen {
		t.Fatalf("date state before a choice = %d, want open", got)
	}

	choices := []int{4, 8}
	took := make([]bool, len(choices))
	var wg sync.WaitGroup
	for i, choice := range choices {
		wg.Add(1)
		go func() {
			defer wg.Done()
			took[i] = w.srv.Sieges.SetHourChoice(c, choice)
		}()
	}
	wg.Wait()

	if took[0] == took[1] {
		t.Fatalf("choices taken = %v, want exactly one", took)
	}
	want := at(16)
	if took[1] {
		want = at(20)
	}
	if _, _, _, date, over := w.castleRow(t); date != want || over != "true" {
		t.Fatalf("stored siege date %d over %q, want %d true", date, over, want)
	}
	if got := w.srv.Sieges.DateState(c); got != siege.DateClosed {
		t.Fatalf("date state after a choice = %d, want closed", got)
	}
}
