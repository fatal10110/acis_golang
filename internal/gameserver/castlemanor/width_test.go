package castlemanor

import (
	"math"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/manor"
)

// A crop as large as the biggest shipped one: its limit at the highest
// price buys 11.2M adena of it at crop rate 1. At crop rate 200 that is
// 2,240,000,000, past the 32-bit range.
const (
	wideCropsLimit     = 11200
	wideCropRefPrice   = 100
	wideCropMaxPrice   = 10 * wideCropRefPrice
	wideCropRate       = 200
	wideStartAmount    = wideCropsLimit * wideCropRate
	wideProcureProduct = int64(wideStartAmount) * wideCropMaxPrice
)

func wideSeeds() *manor.Table {
	t := manor.NewTable([]manor.Manor{{ID: gludio, Name: "gludio", Seeds: []manor.Seed{
		{CropID: int(codaCrop), SeedID: int(codaSeed), MatureID: int(codaMature), CastleID: gludio, Reward1: 1864, Reward2: 1878, SeedsLimit: 8100, CropsLimit: wideCropsLimit},
	}}})
	t.ApplyReferencePrices(func(id int32) (int32, bool) {
		switch id {
		case codaSeed:
			return 5, true
		case codaCrop:
			return wideCropRefPrice, true
		}
		return 0, false
	})
	return t
}

func wideConfig() Config {
	cfg := DefaultConfig()
	cfg.SavePeriod = 0
	cfg.CropRate = wideCropRate
	return cfg
}

// TestManorCostIsExactPastThe32BitRange pins #5115: a crop list a castle
// may set at crop rate 200 costs its exact price times start amount, not a
// product wrapped negative.
func TestManorCostIsExactPastThe32BitRange(t *testing.T) {
	t.Parallel()
	if wideProcureProduct <= math.MaxInt32 {
		t.Fatalf("product %d fits 32 bits; the test needs one past it", wideProcureProduct)
	}
	h := startOver(t, wideConfig(), wideSeeds(), at(5, 0), 0, &memStore{}, 0)
	list := []*Procure{NewProcure(codaCrop, wideStartAmount, wideCropMaxPrice, wideStartAmount, 1)}
	if !h.m.SubmitNextCropProcure(gludio, list) {
		t.Fatalf("SubmitNextCropProcure at 05:00 refused; manor is %s", h.m.Status())
	}
	if got := len(h.m.CropProcure(gludio, true)); got != 1 {
		t.Fatalf("next period holds %d crops, want the 1 submitted within the limit and price bounds", got)
	}
	if got := h.m.ManorCost(gludio, true); got != wideProcureProduct {
		t.Errorf("ManorCost(next) = %d, want %d", got, wideProcureProduct)
	}
}

// TestRolloverRefundsPastThe32BitRange pins #5115: at a rollover the
// adena set aside for crops still wanted comes back as seed income even
// when it passes the 32-bit range; the income itself caps at MaxInt32.
func TestRolloverRefundsPastThe32BitRange(t *testing.T) {
	t.Parallel()
	store := &memStore{procure: []ProcureRow{{
		CastleID: gludio, CropID: codaCrop, Amount: wideStartAmount, StartAmount: wideStartAmount,
		Price: wideCropMaxPrice, RewardType: 1,
	}}}
	h := startOver(t, wideConfig(), wideSeeds(), at(19, 0), 0, store, 0)
	h.clock.Advance(time.Hour)
	if e := h.effects.take(); len(e) != 0 {
		t.Errorf("rollover of an untouched list gave %v, want no warehouse items", e)
	}
	gl, _ := h.castles.Get(gludio)
	if got := gl.SeedIncome(); got != math.MaxInt32 {
		t.Errorf("seed income after refunding %d = %d, want the cap %d", wideProcureProduct, got, int64(math.MaxInt32))
	}
}
