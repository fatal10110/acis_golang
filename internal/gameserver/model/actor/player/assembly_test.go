package player_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/testsupport/playertest"
)

// assembly returns the assembly playertest makes c live over.
func assembly(c *player.Character) player.Assembly {
	var a player.Assembly
	playertest.Assemble(c, func(full *player.Assembly) { a = *full })
	return a
}

// TestAssembleRequiresEveryCollaborator leaves out each field of the
// assembly in turn: a character is never made live over less than it needs,
// and one refused stays the bare row it was. The log discards by default and
// a base class may have no template loaded, so those two may be left out.
// Walking the fields makes a collaborator added later required, or a
// decision here.
func TestAssembleRequiresEveryCollaborator(t *testing.T) {
	optional := map[string]bool{"Log": true, "BaseTemplate": true}
	var visit func(typ reflect.Type, prefix string, index []int)
	visit = func(typ reflect.Type, prefix string, index []int) {
		for i := range typ.NumField() {
			f := typ.Field(i)
			at := append(index[:len(index):len(index)], i)
			switch {
			case f.Anonymous:
				visit(f.Type, prefix, at)
				continue
			case f.Type == reflect.TypeFor[player.ScriptRules]():
				visit(f.Type, f.Name+".", at)
				continue
			}
			name := prefix + f.Name
			t.Run(name, func(t *testing.T) {
				a := assembly(&player.Character{ID: 1})
				reflect.ValueOf(&a).Elem().FieldByIndex(at).SetZero()
				c := &player.Character{ID: 1}
				err := c.Assemble(a)
				if optional[name] {
					if err != nil {
						t.Fatalf("Assemble() without %s = %v, want none", name, err)
					}
					return
				}
				if err == nil || !strings.Contains(err.Error(), "Assembly."+name) {
					t.Fatalf("Assemble() without %s = %v, want it named", name, err)
				}
				if c.Live != nil || c.Inventory() != nil {
					t.Fatal("a refused assembly changed the character")
				}
			})
		}
	}
	visit(reflect.TypeFor[player.Assembly](), "", nil)
}
