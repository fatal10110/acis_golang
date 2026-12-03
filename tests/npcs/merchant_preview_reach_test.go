package npcs

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/merchant"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestMerchantTryOnOutOfReach pins the try-on's reach rule: a player who is
// not a game master trying on at a merchant out of interaction reach is
// answered nothing and charged nothing; the same try-on in reach goes
// through.
func TestMerchantTryOnOutOfReach(t *testing.T) {
	t.Parallel()
	cfg := merchant.Config{SiegeGuardsPriceRate: 1, AllowWear: true, WearDelay: time.Second, WearPrice: 10}
	w := bootShop(t, 25, gameservertest.WithMerchantConfig(cfg))
	near := w.merchant

	far := w.spawnFolk(t, folkTemplate("Merchant", merchantID), 1000)
	w.selectFolk(t, far)
	if got := w.send(t, encodeRequestPreviewItem(shopListID, shopSwordID)); len(got) != 0 {
		t.Fatalf("try-on out of reach = %x, want nothing", opcodes(got))
	}
	if adena := w.countOf(t, item.AdenaID); adena != 25 {
		t.Fatalf("adena after a try-on out of reach = %d, want 25", adena)
	}

	w.selectFolk(t, near)
	frames := w.send(t, encodeRequestPreviewItem(shopListID, shopSwordID))
	if got := opcodes(frames); string(got) != string([]byte{serverpackets.OpcodeSystemMessage, serverpackets.OpcodeShopPreviewInfo}) {
		t.Fatalf("try-on in reach = %x, want SystemMessage then ShopPreviewInfo", got)
	}
}
