package dialog

import (
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
)

// Pages resolves a datapack HTML page by its data/html path.
type Pages interface {
	Get(path string) (string, bool)
}

// ChatRules are the players.properties gates a karma-carrying talker meets
// at a shop, gatekeeper or warehouse dialog, and the server.properties
// AllowWear gate on a merchant's try-on window.
type ChatRules struct {
	KarmaCanShop         bool
	KarmaCanUseGK        bool
	KarmaCanUseWarehouse bool
	AllowWear            bool
	// AllowManor is server.properties AllowManor: while it is off, the
	// castle blacksmiths and manor managers show the generic page.
	AllowManor bool
	// Wyvern is the npcs.properties wyvern ride settings the wyvern pages
	// name.
	Wyvern npc.WyvernRules
}

// ChatOutcome is what an interact with a civilian NPC opens.
type ChatOutcome int

const (
	// ChatShown opens the returned page.
	ChatShown ChatOutcome = iota
	// ChatUnported names an NPC type whose dialog reads state of a system
	// not in place yet (castles, clan halls, Seven Signs, Olympiad, manor);
	// it opens nothing.
	ChatUnported
	// ChatWedding is a wedding manager: its own dialog greets the talker.
	ChatWedding
	// ChatKarmaRefused opens the returned page as ChatShown does: the
	// karma gate's refusal page, shown as read rather than set as the
	// window's file.
	ChatKarmaRefused
	// ChatShownReleased releases the client with ActionFailed first, then
	// opens the returned page.
	ChatShownReleased
	// ChatDawnOnly refuses a talker who does not belong to the Dawn: the
	// winning cabal owning the seal the NPC serves. It says so, then
	// releases the client.
	ChatDawnOnly
	// ChatDuskOnly is ChatDawnOnly for the Dusk.
	ChatDuskOnly
	// ChatCompetitionOnly refuses every talker while no cabal leads: it says
	// the NPC serves only in the quest event period, and releases nothing.
	ChatCompetitionOnly
	// ChatPageOnly opens the returned page and releases nothing.
	ChatPageOnly
	// ChatReleasedOnly opens nothing and releases the client.
	ChatReleasedOnly
	// ChatSilent opens nothing and sends nothing.
	ChatSilent
)

// folkChat is one type's chat window: the data/html folder its pages live
// in (named <npcId>.htm), a fixed page instead, and the karma gate whose
// refusal page, <folder>/<npcId>-pk.htm, replaces it.
type folkChat struct {
	dir   string
	fixed string
	pk    func(ChatRules) bool
}

func canShop(r ChatRules) bool         { return r.KarmaCanShop }
func canUseGK(r ChatRules) bool        { return r.KarmaCanUseGK }
func canUseWarehouse(r ChatRules) bool { return r.KarmaCanUseWarehouse }

// folkChats maps each civilian type with a page-only chat window to where
// it reads it. A type absent here and from siegeMessengers uses the
// default page.
var folkChats = map[npc.InstanceKind]folkChat{
	npc.KindAdventurer:           {dir: "adventurer_guildsman"},
	npc.KindClassMaster:          {dir: "mods/classmaster"},
	npc.KindDungeonGatekeeper:    {dir: "gatekeeper"},
	npc.KindFisherman:            {dir: "fisherman", pk: canShop},
	npc.KindGatekeeper:           {dir: "gatekeeper", pk: canUseGK},
	npc.KindManorManagerNpc:      {dir: "merchant", fixed: "data/html/manormanager/manager.htm", pk: canShop},
	npc.KindMerchant:             {dir: "merchant", pk: canShop},
	npc.KindSchemeBuffer:         {dir: "mods/buffer"},
	npc.KindSymbolMaker:          {fixed: "data/html/symbolmaker/SymbolMaker.htm"},
	npc.KindTrainer:              {dir: "trainer"},
	npc.KindVillageMaster:        {dir: "villagemaster"},
	npc.KindVillageMasterDElf:    {dir: "villagemaster"},
	npc.KindVillageMasterDwarf:   {dir: "villagemaster"},
	npc.KindVillageMasterFighter: {dir: "villagemaster"},
	npc.KindVillageMasterMystic:  {dir: "villagemaster"},
	npc.KindVillageMasterOrc:     {dir: "villagemaster"},
	npc.KindVillageMasterPriest:  {dir: "villagemaster"},
	npc.KindWarehouseKeeper:      {dir: "warehouse", pk: canUseWarehouse},
	// A castle warehouse keeper keeps the warehouse keeper's karma gate;
	// its chat pages are its castle's, see residenceChatPage.
	npc.KindCastleWarehouseKeeper: {dir: "warehouse", pk: canUseWarehouse},
	// A chamberlain and a wyvern manager answer the commands their own
	// dialogs leave as a merchant does; their first chat page is their
	// residence's, see residenceChat.
	npc.KindCastleChamberlain: {dir: "merchant", pk: canShop},
	npc.KindWyvernManagerNpc:  {dir: "merchant", pk: canShop},
}

// siegeMessengers are the civilian types whose chat window the network
// answers from siege state: a castle's or a siegable hall's messenger. One
// serving neither residence opens no page. Their dialog commands are the
// generic ones, a chat page read from data/html/default as for a type
// absent from folkChats (#4975).
var siegeMessengers = map[npc.InstanceKind]struct{}{
	npc.KindSiegeNpc: {},
}

// ChatWindow resolves the first chat page this NPC shows a talker carrying
// karma, or names the wedding manager, whose own dialog greets: its page with %objectId% filled in, or, for a karma-gated type
// whose gate refuses the talker and whose refusal page exists, that page
// as is. A Seven Signs priest, festival guide or Olympiad manager reads
// its page from state, as does an NPC serving a castle or a clan hall; see
// signsChat and residenceChat. A missing page reads as a "My html
// is missing" notice naming it.
func (s Speaker) ChatWindow(pages Pages, rules ChatRules, karma int, state ChatState) (string, ChatOutcome) {
	kind := s.kind()
	if kind == npc.KindWeddingManagerNpc {
		return "", ChatWedding
	}
	if kind == npc.KindAuctioneer {
		return s.AuctioneerChat(pages), ChatShown
	}
	if _, ok := siegeMessengers[kind]; ok {
		return "", ChatUnported
	}
	if page, outcome, ok := s.residenceChat(pages, kind, rules, state); ok {
		return page, outcome
	}
	if page, outcome, ok := s.signsChat(pages, kind, state); ok {
		return page, outcome
	}
	chat := folkChats[kind]
	if page, refused := s.pkRefusal(pages, chat, rules, karma); refused {
		return page, ChatKarmaRefused
	}
	return s.chatPage(pages, chat, 0), ChatShown
}

// AuctioneerChat is an auctioneer's chat window: auction/auction.htm with
// %objectId%, %npcId% and %npcname% naming this NPC.
func (s Speaker) AuctioneerChat(pages Pages) string {
	page := s.page(pages, "data/html/auction/auction.htm")
	page = strings.ReplaceAll(page, "%npcId%", strconv.Itoa(s.npcID()))
	return strings.ReplaceAll(page, "%npcname%", s.inst.Name())
}

// pkRefusal is the karma gate of chat's type: the refusal page
// <dir>/<npcId>-pk.htm, when the gate refuses a talker carrying karma and
// that page exists. The page is sent as is.
func (s Speaker) pkRefusal(pages Pages, chat folkChat, rules ChatRules, karma int) (string, bool) {
	if chat.pk == nil || karma <= 0 || chat.pk(rules) {
		return "", false
	}
	return pages.Get("data/html/" + chat.dir + "/" + strconv.Itoa(s.npcID()) + "-pk.htm")
}

// chatPage resolves chat page val of this NPC: <npcId>.htm for 0, else
// <npcId>-<val>.htm, in its type's folder. A type without a folder reads
// data/html/default and falls back to npcdefault.htm when the page is not
// there.
func (s Speaker) chatPage(pages Pages, chat folkChat, val int) string {
	name := strconv.Itoa(s.npcID())
	if val != 0 {
		name += "-" + strconv.Itoa(val)
	}
	path := "data/html/default/" + name + ".htm"
	switch {
	case chat.fixed != "":
		path = chat.fixed
	case chat.dir != "":
		path = "data/html/" + chat.dir + "/" + name + ".htm"
	default:
		if _, ok := pages.Get(path); !ok {
			path = "data/html/npcdefault.htm"
		}
	}
	return s.page(pages, path)
}

// page reads path with %objectId% naming this NPC; a missing page reads as
// a "My html is missing" notice naming it.
func (s Speaker) page(pages Pages, path string) string {
	page, ok := pages.Get(path)
	if !ok {
		page = "<html><body>My html is missing:<br>" + path + "</body></html>"
	}
	return strings.ReplaceAll(page, "%objectId%", strconv.Itoa(int(s.objectID())))
}
