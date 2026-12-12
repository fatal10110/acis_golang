package npc

import (
	"fmt"
	"testing"
)

var supportedKindsOracle = []string{
	"Adventurer", "Auctioneer", "BabyPet", "CastleBlacksmith", "CastleChamberlain",
	"CastleDoorman", "CastleGatekeeper", "CastleMagician", "CastleWarehouseKeeper", "Chest",
	"ChristmasTree", "ClanHallDoorman", "ClanHallManagerNpc", "ClassMaster", "Cubic",
	"DawnPriest", "DerbyTrackManagerNpc", "Door", "Doorman", "DungeonGatekeeper",
	"DuskPriest", "EffectPoint", "FeedableBeast", "Fence", "FestivalGuide", "FestivalMonster",
	"Fisherman", "FlameTower", "Folk", "FriendlyMonster", "Gatekeeper", "GrandBoss", "Guard",
	"HalishaChest", "HolyThing", "LifeTower", "ManorManagerNpc", "MercenaryManagerNpc", "Merchant",
	"Monster", "MutedFolk", "OlympiadManagerNpc", "Pet", "RaidBoss", "SchemeBuffer", "Servitor",
	"SiegeFlag", "SiegeGuard", "SiegeNpc", "SiegeSummon", "SignsPriest", "StaticObject", "SymbolMaker",
	"TamedBeast", "Trainer", "VillageMaster", "VillageMasterDElf", "VillageMasterDwarf", "VillageMasterFighter",
	"VillageMasterMystic", "VillageMasterOrc", "VillageMasterPriest", "WarehouseKeeper", "WeddingManagerNpc", "WyvernManagerNpc",
}

func TestNewInstance_AllSupportedKinds(t *testing.T) {
	if len(supportedKindsOracle) != 65 {
		t.Fatalf("oracle has %d kinds, want 65", len(supportedKindsOracle))
	}
	if len(kindFamilies) != 66 {
		t.Fatalf("family table has %d kinds, want 65", len(kindFamilies)-1)
	}
	// The kinds are declared in another package: one appended there needs its
	// row here, or its NPCs belong to no family.
	if past := InstanceKind(len(kindFamilies)); past.Supported() {
		t.Fatalf("kind %d has no family row", past)
	}

	for _, name := range supportedKindsOracle {
		t.Run(name, func(t *testing.T) {
			// A template the loader built and one built by hand name the same kind.
			for _, tpl := range []*Template{
				NewTemplate(Template{ID: 9001, Type: name}, TemplateSkills{}),
				{ID: 9001, Type: name},
			} {
				got, err := NewInstance(101, tpl)
				if err != nil {
					t.Fatalf("NewInstance() error: %v", err)
				}
				if got.ObjectID != 101 || got.Template.ID != 9001 || got.Kind.String() != name || tpl.Kind() != got.Kind {
					t.Fatalf("instance = %+v", got)
				}
			}
		})
	}
}

// A type naming no kind, matched case-sensitively, is kept as spelled and
// refused only when an NPC of the template is built.
func TestUnknownTypeIsKeptAndRefusedAtSpawn(t *testing.T) {
	for _, name := range []string{"", "NotAType", "monster"} {
		tpl := NewTemplate(Template{ID: 9001, Type: name}, TemplateSkills{})
		if tpl.Type != name || tpl.Kind() != KindUnknown {
			t.Fatalf("NewTemplate(%q): Type = %q, Kind() = %d, want the type kept and no kind", name, tpl.Type, tpl.Kind())
		}
		_, err := NewInstance(1, tpl)
		if want := fmt.Sprintf("npc 9001: unsupported instance type %q", name); err == nil || err.Error() != want {
			t.Fatalf("NewInstance(%q) error = %v, want %s", name, err, want)
		}
	}
}

func TestNotAttackableErrorNamesTemplateType(t *testing.T) {
	for _, name := range []string{"Folk", "NotAType"} {
		_, err := NewHostile(&Instance{ObjectID: 1, Template: &Template{ID: 9001, Type: name}}, newHostileLive(t), &hostileMove{}, &hostileAttack{})
		if want := fmt.Sprintf("npc 9001: instance type %q is not attackable", name); err == nil || err.Error() != want {
			t.Fatalf("NewHostile(%q) error = %v, want %s", name, err, want)
		}
	}
}

func TestNewInstance_RejectsInvalidTemplate(t *testing.T) {
	for _, tpl := range []*Template{nil, {Type: ""}, {Type: "NotAType"}} {
		if _, err := NewInstance(1, tpl); err == nil {
			t.Fatalf("NewInstance(%+v) error = nil", tpl)
		}
	}
}
