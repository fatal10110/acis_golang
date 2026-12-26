package dialog

import (
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
)

// shopPageDirs are the page folders of the types that answer a sale with a
// <npcId>-sold.htm page and a purchase with a <npcId>-bought.htm one: every
// merchant-type NPC. A mercenary manager trades too but has no such page.
var shopPageDirs = map[npc.InstanceKind]string{
	npc.KindMerchant:           "merchant",
	npc.KindFisherman:          "fisherman",
	npc.KindCastleChamberlain:  "merchant",
	npc.KindManorManagerNpc:    "merchant",
	npc.KindClanHallManagerNpc: "merchant",
	npc.KindWyvernManagerNpc:   "merchant",
}

// SoldPage is the page this NPC shows a player who just sold it items, with
// %objectId% naming it, when its type and id have one.
func (s Speaker) SoldPage(pages Pages) (string, bool) { return s.shopPage(pages, "sold") }

// BoughtPage is the page this NPC shows a player who just bought from it,
// with %objectId% naming it, when its type and id have one.
func (s Speaker) BoughtPage(pages Pages) (string, bool) { return s.shopPage(pages, "bought") }

func (s Speaker) shopPage(pages Pages, deal string) (string, bool) {
	dir, ok := shopPageDirs[s.kind()]
	if !ok {
		return "", false
	}
	page, ok := pages.Get("data/html/" + dir + "/" + strconv.Itoa(s.npcID()) + "-" + deal + ".htm")
	if !ok {
		return "", false
	}
	return strings.ReplaceAll(page, "%objectId%", strconv.Itoa(int(s.objectID()))), true
}
