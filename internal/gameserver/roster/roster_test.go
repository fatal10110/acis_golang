package roster

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

// sequentialIDs is a minimal idAllocator: ids count up from a fixed start
// with no reuse.
type sequentialIDs struct{ next int32 }

func (s *sequentialIDs) NextID() (int32, error) {
	s.next++
	return s.next, nil
}

// noAccessLevels is an access level table defining no level.
func noAccessLevels(t *testing.T) *admin.Data {
	t.Helper()
	levels, err := admin.NewData(nil, nil)
	if err != nil {
		t.Fatalf("access levels: %v", err)
	}
	return levels
}

func humanFighterTemplate(t *testing.T) *player.TemplateTable {
	t.Helper()
	tmpl := &player.Template{
		ID:        0,
		BaseLevel: 1,
		HPTable:   []float64{80},
		MPTable:   []float64{30},
		CPTable:   []float64{32},
		Spawns:    []location.Location{{X: 10, Y: 20, Z: 30}},
		Items: []player.StarterItem{
			{ItemID: 1146, Count: 1, Equipped: true},  // chest
			{ItemID: 1147, Count: 1, Equipped: true},  // legs
			{ItemID: 10, Count: 1, Equipped: false},   // dagger, unequipped
			{ItemID: 2369, Count: 1, Equipped: true},  // sword, equipped
			{ItemID: 5588, Count: 1, Equipped: false}, // etc item
		},
	}
	table, err := player.NewTemplateTable(map[int]*player.Template{0: tmpl})
	if err != nil {
		t.Fatalf("build template table: %v", err)
	}
	return table
}

func starterItemTable() *item.Table {
	return item.NewTable([]*item.Template{
		{ID: 1146, Kind: item.KindArmor, Slot: item.SlotChest},
		{ID: 1147, Kind: item.KindArmor, Slot: item.SlotLegs},
		{ID: 10, Kind: item.KindWeapon, Slot: item.SlotRHand},
		{ID: 2369, Kind: item.KindWeapon, Slot: item.SlotRHand},
		{ID: 5588, Kind: item.KindEtcItem, Slot: item.SlotNone},
	})
}

func newTestRoster(t *testing.T, deleteAfter time.Duration, now func() time.Time, npcs ...*npc.Table) (*Roster, *sql.CharacterStore, *sql.ItemStore) {
	t.Helper()
	table := npc.NewTable(nil)
	if len(npcs) > 0 {
		table = npcs[0]
	}
	db := sqltest.SharedDB(t)
	characters := sql.NewCharacterStore(db)
	items := sql.NewItemStore(db)
	roster, err := New(characters, sql.NewSubclassStore(db), humanFighterTemplate(t), starterItemTable(), table, &sequentialIDs{next: 0x10000000}, noAccessLevels(t), deleteAfter, now, zerolog.Nop())
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	return roster, characters, items
}

func TestRoster_Create(t *testing.T) {
	ctx := context.Background()
	roster, _, items := newTestRoster(t, DefaultDeleteAfter, nil)

	c, outcome, err := roster.Create(ctx, "acct1", CreateRequest{
		Name: "Newbie", ClassID: 0, Race: 0, Sex: player.SexMale,
		HairStyle: 1, HairColor: 0, Face: 0,
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateOK {
		t.Fatalf("Create() outcome = %v, want CreateOK", outcome)
	}
	if c.CharacterName() != "Newbie" || c.ClassID() != 0 || c.Race != player.RaceHuman {
		t.Fatalf("Create() character = %+v", c)
	}
	if c.Location != (location.Location{X: 10, Y: 20, Z: 30}) {
		t.Errorf("Location = %+v, want template spawn", c.Location)
	}

	granted, err := items.ListByOwner(ctx, c.ID)
	if err != nil {
		t.Fatalf("ListByOwner() unexpected error: %v", err)
	}
	if len(granted) != 5 {
		t.Fatalf("granted %d items, want 5", len(granted))
	}

	byTemplate := map[int32]*item.Instance{}
	for _, inst := range granted {
		byTemplate[inst.TemplateID] = inst
	}
	if inst := byTemplate[1146]; inst == nil || inst.Location != item.LocationPaperdoll || inst.LocationData != 10 {
		t.Errorf("chest = %+v, want equipped at paperdoll position 10", inst)
	}
	if inst := byTemplate[10]; inst == nil || inst.Location != item.LocationInventory {
		t.Errorf("dagger = %+v, want unequipped in inventory", inst)
	}
	if inst := byTemplate[2369]; inst == nil || inst.Location != item.LocationPaperdoll || inst.LocationData != 7 {
		t.Errorf("sword = %+v, want equipped at paperdoll position 7 (RHAND)", inst)
	}
	if inst := byTemplate[5588]; inst == nil || inst.Location != item.LocationInventory {
		t.Errorf("etc item = %+v, want inventory (never equips)", inst)
	}
}

func TestRoster_Create_InvalidName(t *testing.T) {
	ctx := context.Background()
	roster, _, _ := newTestRoster(t, DefaultDeleteAfter, nil)

	_, outcome, err := roster.Create(ctx, "acct1", CreateRequest{
		Name: "bad name!", ClassID: 0, Race: 0, Sex: player.SexMale,
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateInvalidName {
		t.Fatalf("Create() outcome = %v, want CreateInvalidName", outcome)
	}
}

func TestRoster_Create_RejectsWhenNPCTableMissing(t *testing.T) {
	ctx := context.Background()
	roster, _, _ := newTestRoster(t, DefaultDeleteAfter, nil, (*npc.Table)(nil))

	_, outcome, err := roster.Create(ctx, "acct1", CreateRequest{
		Name: "Newbie", ClassID: 0, Race: 0, Sex: player.SexMale,
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateInvalidName {
		t.Fatalf("Create() outcome = %v, want CreateInvalidName", outcome)
	}
}

func TestRoster_Create_NameTaken(t *testing.T) {
	ctx := context.Background()
	roster, _, _ := newTestRoster(t, DefaultDeleteAfter, nil)

	req := CreateRequest{Name: "Newbie", ClassID: 0, Race: 0, Sex: player.SexMale}
	if _, outcome, err := roster.Create(ctx, "acct1", req); err != nil || outcome != CreateOK {
		t.Fatalf("first Create() = outcome %v, err %v", outcome, err)
	}

	_, outcome, err := roster.Create(ctx, "acct2", CreateRequest{Name: "newbie", ClassID: 0, Race: 0, Sex: player.SexMale})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateNameTaken {
		t.Fatalf("Create() outcome = %v, want CreateNameTaken", outcome)
	}
}

func TestRoster_Create_TooManyCharacters(t *testing.T) {
	ctx := context.Background()
	roster, _, _ := newTestRoster(t, DefaultDeleteAfter, nil)

	for i := 0; i < MaxCharactersPerAccount; i++ {
		name := string(rune('A'+i)) + "char"
		if _, outcome, err := roster.Create(ctx, "acct1", CreateRequest{Name: name, ClassID: 0, Race: 0, Sex: player.SexMale}); err != nil || outcome != CreateOK {
			t.Fatalf("Create(%q) = outcome %v, err %v", name, outcome, err)
		}
	}

	_, outcome, err := roster.Create(ctx, "acct1", CreateRequest{Name: "OneTooMany", ClassID: 0, Race: 0, Sex: player.SexMale})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateTooManyCharacters {
		t.Fatalf("Create() outcome = %v, want CreateTooManyCharacters", outcome)
	}
}

func TestRoster_Create_NonRootClassRejected(t *testing.T) {
	ctx := context.Background()
	roster, _, _ := newTestRoster(t, DefaultDeleteAfter, nil)

	_, outcome, err := roster.Create(ctx, "acct1", CreateRequest{Name: "Newbie", ClassID: 999, Race: 0, Sex: player.SexMale})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateRejected {
		t.Fatalf("Create() outcome = %v, want CreateRejected", outcome)
	}
}

func TestRoster_List_ExpiresPastDeadline(t *testing.T) {
	ctx := context.Background()
	fixedNow := time.UnixMilli(2_000_000_000_000)
	roster, characters, items := newTestRoster(t, DefaultDeleteAfter, func() time.Time { return fixedNow })

	c, outcome, err := roster.Create(ctx, "acct1", CreateRequest{Name: "Newbie", ClassID: 0, Race: 0, Sex: player.SexMale})
	if err != nil || outcome != CreateOK {
		t.Fatalf("Create() = outcome %v, err %v", outcome, err)
	}

	// Schedule deletion in the past relative to fixedNow.
	if err := characters.SetDeleteAt(ctx, c.ID, fixedNow.UnixMilli()-1000); err != nil {
		t.Fatalf("SetDeleteAt() unexpected error: %v", err)
	}

	got, err := roster.List(ctx, "acct1")
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("List() = %v, want empty (expired character purged)", got)
	}

	if _, err := characters.Get(ctx, c.ID); err == nil {
		t.Error("Get() after expiry: want ErrCharacterNotFound, got nil error")
	}
	remainingItems, err := items.ListByOwner(ctx, c.ID)
	if err != nil {
		t.Fatalf("ListByOwner() unexpected error: %v", err)
	}
	if len(remainingItems) != 0 {
		t.Errorf("items after expiry purge = %v, want none", remainingItems)
	}
}

func TestRoster_List_NotYetExpired(t *testing.T) {
	ctx := context.Background()
	fixedNow := time.UnixMilli(2_000_000_000_000)
	roster, characters, _ := newTestRoster(t, DefaultDeleteAfter, func() time.Time { return fixedNow })

	c, _, err := roster.Create(ctx, "acct1", CreateRequest{Name: "Newbie", ClassID: 0, Race: 0, Sex: player.SexMale})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if err := characters.SetDeleteAt(ctx, c.ID, fixedNow.UnixMilli()+1000); err != nil {
		t.Fatalf("SetDeleteAt() unexpected error: %v", err)
	}

	got, err := roster.List(ctx, "acct1")
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("List() = %d characters, want 1 (not yet expired)", len(got))
	}
}

func TestRoster_MarkForDeletion_AndRestore(t *testing.T) {
	ctx := context.Background()
	fixedNow := time.UnixMilli(1_700_000_000_000)
	roster, characters, _ := newTestRoster(t, DefaultDeleteAfter, func() time.Time { return fixedNow })

	c, _, err := roster.Create(ctx, "acct1", CreateRequest{Name: "Newbie", ClassID: 0, Race: 0, Sex: player.SexMale})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	if err := roster.MarkForDeletion(ctx, c.ID); err != nil {
		t.Fatalf("MarkForDeletion() unexpected error: %v", err)
	}
	got, err := characters.Get(ctx, c.ID)
	if err != nil {
		t.Fatalf("Get() unexpected error: %v", err)
	}
	want := fixedNow.Add(DefaultDeleteAfter).UnixMilli()
	if got.DeleteAt != want {
		t.Errorf("DeleteAt = %d, want %d", got.DeleteAt, want)
	}

	if err := roster.Restore(ctx, c.ID); err != nil {
		t.Fatalf("Restore() unexpected error: %v", err)
	}
	got, err = characters.Get(ctx, c.ID)
	if err != nil {
		t.Fatalf("Get() unexpected error: %v", err)
	}
	if got.DeleteAt != 0 {
		t.Errorf("DeleteAt after restore = %d, want 0", got.DeleteAt)
	}
}

func TestRoster_MarkForDeletion_Immediate(t *testing.T) {
	ctx := context.Background()
	roster, characters, items := newTestRoster(t, 0, nil)

	c, _, err := roster.Create(ctx, "acct1", CreateRequest{Name: "Newbie", ClassID: 0, Race: 0, Sex: player.SexMale})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	if err := roster.MarkForDeletion(ctx, c.ID); err != nil {
		t.Fatalf("MarkForDeletion() unexpected error: %v", err)
	}

	if _, err := characters.Get(ctx, c.ID); err == nil {
		t.Error("Get() after immediate deletion: want ErrCharacterNotFound, got nil error")
	}
	remaining, err := items.ListByOwner(ctx, c.ID)
	if err != nil {
		t.Fatalf("ListByOwner() unexpected error: %v", err)
	}
	if len(remaining) != 0 {
		t.Errorf("items after immediate deletion = %v, want none", remaining)
	}
}

func TestRoster_Create_RejectsNPCNameCollision(t *testing.T) {
	ctx := context.Background()
	npcs := npc.NewTable([]*npc.Template{{ID: 30001, Name: "Gatekeeper"}})
	roster, _, _ := newTestRoster(t, DefaultDeleteAfter, nil, npcs)

	_, outcome, err := roster.Create(ctx, "acct1", CreateRequest{
		Name: "Gatekeeper", ClassID: 0, Race: 0, Sex: player.SexMale,
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateInvalidName {
		t.Fatalf("Create() outcome = %v, want CreateInvalidName", outcome)
	}
}

func TestRoster_Create_RejectsNPCNameCollisionCaseInsensitive(t *testing.T) {
	ctx := context.Background()
	npcs := npc.NewTable([]*npc.Template{{ID: 30001, Name: "Gatekeeper"}})
	roster, _, _ := newTestRoster(t, DefaultDeleteAfter, nil, npcs)

	_, outcome, err := roster.Create(ctx, "acct1", CreateRequest{
		Name: "gatekeeper", ClassID: 0, Race: 0, Sex: player.SexMale,
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateInvalidName {
		t.Fatalf("Create() outcome = %v, want CreateInvalidName", outcome)
	}
}

func TestRoster_Create_AcceptsValidNonNPCName(t *testing.T) {
	ctx := context.Background()
	npcs := npc.NewTable([]*npc.Template{{ID: 30001, Name: "Gatekeeper"}})
	roster, _, _ := newTestRoster(t, DefaultDeleteAfter, nil, npcs)

	c, outcome, err := roster.Create(ctx, "acct1", CreateRequest{
		Name: "Newbie", ClassID: 0, Race: 0, Sex: player.SexMale,
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateOK {
		t.Fatalf("Create() outcome = %v, want CreateOK", outcome)
	}
	if c.CharacterName() != "Newbie" {
		t.Fatalf("Create() character name = %q, want Newbie", c.CharacterName())
	}
}

func mysticTemplate(t *testing.T) *player.TemplateTable {
	t.Helper()
	tmpl := &player.Template{
		ID:        10, // humanMystic.xml: root profession, parent -1
		BaseLevel: 1,
		HPTable:   []float64{80},
		MPTable:   []float64{30},
		CPTable:   []float64{32},
		Spawns:    []location.Location{{X: 0, Y: 0, Z: 0}},
		Items: []player.StarterItem{
			{ItemID: 5588, Count: 1, Equipped: false},
		},
		Skills: []player.SkillGrant{
			{SkillID: 1177, Level: 1, MinLevel: 1, Cost: 0},
			{SkillID: 1216, Level: 1, MinLevel: 1, Cost: 0},
		},
	}
	table, err := player.NewTemplateTable(map[int]*player.Template{10: tmpl})
	if err != nil {
		t.Fatalf("build template table: %v", err)
	}
	return table
}

// TestRoster_Create_SeedsTutorialBookAndAutoGetSkillShortcuts proves Create
// reproduces RequestCharacterCreate.java:149-164: the tutorial book (item
// 5588) gets an ITEM shortcut keyed on its granted instance's own objectID
// (slot 11), and each auto-get skill (Template.AutoGetSkillGrants at level
// 1) gets its hardcoded shortcut slot (1177 -> slot 1, 1216 -> slot 9).
func TestRoster_Create_SeedsTutorialBookAndAutoGetSkillShortcuts(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	characters := sql.NewCharacterStore(db)
	items := sql.NewItemStore(db)
	shortcuts := sql.NewShortcutStore(db)
	roster, err := New(characters, sql.NewSubclassStore(db), mysticTemplate(t), starterItemTable(), npc.NewTable(nil), &sequentialIDs{next: 0x10000000}, noAccessLevels(t), DefaultDeleteAfter, nil, zerolog.Nop())
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	c, outcome, err := roster.Create(ctx, "acct1", CreateRequest{
		Name: "Mystic", ClassID: 10, Race: 0, Sex: player.SexMale,
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if outcome != CreateOK {
		t.Fatalf("Create() outcome = %v, want CreateOK", outcome)
	}

	granted, err := items.ListByOwner(ctx, c.ID)
	if err != nil {
		t.Fatalf("ListByOwner(items): %v", err)
	}
	var bookObjectID int32
	for _, inst := range granted {
		if inst.TemplateID == 5588 {
			bookObjectID = inst.ObjectID
		}
	}
	if bookObjectID == 0 {
		t.Fatal("tutorial book item not granted")
	}

	got, err := shortcuts.ListByOwner(ctx, c.ID, 0)
	if err != nil {
		t.Fatalf("ListByOwner(shortcuts): %v", err)
	}

	bySlot := make(map[int32]shortcut.Shortcut)
	for _, sc := range got {
		bySlot[sc.Slot] = sc
	}
	if sc := bySlot[11]; sc.Type != shortcut.Item || sc.ID != bookObjectID {
		t.Errorf("slot 11 shortcut = %+v, want tutorial book ITEM shortcut keyed on objectID %d", sc, bookObjectID)
	}
	if sc := bySlot[1]; sc.Type != shortcut.Skill || sc.ID != 1177 {
		t.Errorf("slot 1 shortcut = %+v, want auto-get skill 1177", sc)
	}
	if sc := bySlot[9]; sc.Type != shortcut.Skill || sc.ID != 1216 {
		t.Errorf("slot 9 shortcut = %+v, want auto-get skill 1216", sc)
	}
}
