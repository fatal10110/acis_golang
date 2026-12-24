package gameservertest

import (
	"context"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
)

// merchantOptions are the merchant settings Boot wires.
type merchantOptions struct {
	lists []buylist.List
	cfg   *merchant.Config
	now   func() time.Time
	rows  []merchant.StockRow
}

// WithBuyLists loads lists as the server's buylists (default: none).
func WithBuyLists(lists ...buylist.List) Option {
	return func(o *options) { o.merchant.lists = append(o.merchant.lists, lists...) }
}

// WithMerchantConfig sets the server.properties shop settings (default:
// merchant.DefaultConfig).
func WithMerchantConfig(cfg merchant.Config) Option {
	return func(o *options) { o.merchant.cfg = &cfg }
}

// WithBuyListClock sets the clock the limited stock reads its restock
// times from (default: the harness clock, Server.Now).
func WithBuyListClock(now func() time.Time) Option {
	return func(o *options) { o.merchant.now = now }
}

// WithBuyListRows saves rows into the buylists table before the stock
// restores from it, as a previous run would have left them.
func WithBuyListRows(rows ...merchant.StockRow) Option {
	return func(o *options) { o.merchant.rows = append(o.merchant.rows, rows...) }
}

// seedBuyListRows saves the WithBuyListRows rows, which the stock restores
// as the graph builds it. The restock task is not started; a suite drives
// it with BuyListStock.Restock.
func seedBuyListRows(t *testing.T, rows []merchant.StockRow, store *gamesql.BuyListStore) {
	t.Helper()
	for _, row := range rows {
		if err := store.SaveStock(context.Background(), row); err != nil {
			t.Fatalf("seed buylists row: %v", err)
		}
	}
}
