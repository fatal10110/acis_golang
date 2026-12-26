package dialog

import "testing"

// onePage holds the page at one path only.
type onePage struct{ path, body string }

func (p onePage) Get(path string) (string, bool) {
	if path != p.path {
		return "", false
	}
	return p.body, true
}

// TestShopPages pins the folder each merchant type reads its -sold and
// -bought pages from, with the NPC named in them: a fisherman its own, every
// other type the merchant's. A mercenary manager and a warehouse keeper have
// neither page, and a page not in the datapack is no page.
func TestShopPages(t *testing.T) {
	t.Parallel()
	const dir = "data/html/"
	for _, tc := range []struct{ kind, folder string }{
		{"Merchant", "merchant"},
		{"Fisherman", "fisherman"},
		{"CastleChamberlain", "merchant"},
		{"ClanHallManagerNpc", "merchant"},
		{"ManorManagerNpc", "merchant"},
		{"WyvernManagerNpc", "merchant"},
		{"MercenaryManagerNpc", ""},
		{"WarehouseKeeper", ""},
	} {
		s := newSpeaker(t, tc.kind, 30001)
		for _, deal := range []struct {
			name string
			page func(Pages) (string, bool)
		}{{"sold", s.SoldPage}, {"bought", s.BoughtPage}} {
			for _, folder := range []string{"merchant", "fisherman"} {
				want := ""
				if folder == tc.folder {
					want = "npc_1_" + deal.name
				}
				got, ok := deal.page(onePage{dir + folder + "/30001-" + deal.name + ".htm", "npc_%objectId%_" + deal.name})
				if got != want || ok != (want != "") {
					t.Errorf("%s: %s page in %s = %q, %v, want %q", tc.kind, deal.name, folder, got, ok, want)
				}
			}
		}
	}
}

// TestNoSkillsPageIsShownAsRead pins that a trainer's no-skills page keeps
// its placeholders, and that a missing one is named in the notice.
func TestNoSkillsPageIsShownAsRead(t *testing.T) {
	t.Parallel()
	const path = "data/html/trainer/30300-noskills.htm"
	s := newSpeaker(t, "Trainer", 30300)
	if got, want := s.NoSkillsPage(onePage{path, "npc_%objectId%"}), "npc_%objectId%"; got != want {
		t.Errorf("NoSkillsPage() = %q, want %q", got, want)
	}
	if got, want := s.NoSkillsPage(noPages{}), missingPage(path); got != want {
		t.Errorf("NoSkillsPage() without the page = %q, want %q", got, want)
	}
}
