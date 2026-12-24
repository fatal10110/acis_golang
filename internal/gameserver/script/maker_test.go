package script

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/npcmaker"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
)

// TestMakerHooksListsAgree checks the hand-kept maker lists against the
// fields: an invoker per field that calls it only when set, and With
// overlaying exactly that field.
func TestMakerHooksListsAgree(t *testing.T) {
	typ := reflect.TypeFor[MakerHooks]()
	for i := range typ.NumField() {
		f := typ.Field(i)
		name := strings.TrimPrefix(f.Name, "On")
		method, ok := reflect.TypeFor[*MakerHooks]().MethodByName(name)
		if !ok {
			t.Errorf("MakerHooks.%s has no invoker %s", f.Name, name)
			continue
		}
		args := []reflect.Value{reflect.ValueOf(&Maker{}), reflect.New(f.Type.In(1)).Elem()}

		var empty MakerHooks
		method.Func.Call(append([]reflect.Value{reflect.ValueOf(&empty)}, args...))

		called := false
		var set MakerHooks
		reflect.ValueOf(&set).Elem().Field(i).Set(reflect.MakeFunc(f.Type, func([]reflect.Value) []reflect.Value {
			called = true
			return nil
		}))
		method.Func.Call(append([]reflect.Value{reflect.ValueOf(&set)}, args...))
		if !called {
			t.Errorf("invoker %s does not call MakerHooks.%s", name, f.Name)
		}

		got := MakerHooks{}.With(set)
		for j := range typ.NumField() {
			if isSet := !reflect.ValueOf(got).Field(j).IsNil(); isSet != (j == i) {
				t.Errorf("With(%s) sets %s = %v", f.Name, typ.Field(j).Name, isSet)
			}
		}
	}
}

// fakeGroup is a npcmaker.Group that only names its maker.
type fakeGroup struct{ def *spawn.Maker }

func (g fakeGroup) Maker() *spawn.Maker                        { return g.def }
func (fakeGroup) Alive() int                                   { return 0 }
func (fakeGroup) Held() bool                                   { return false }
func (fakeGroup) Listed(string) bool                           { return false }
func (fakeGroup) Spawns() []npcmaker.GroupSpawn                { return nil }
func (fakeGroup) DeleteAll()                                   {}
func (fakeGroup) FindSpawn(string) npcmaker.GroupSpawn         { return nil }
func (fakeGroup) SendMakerEvent(string, string, int, int) bool { return false }
func (fakeGroup) After(time.Duration, func())                  {}
func (fakeGroup) Every(time.Duration, func()) *sim.Ticker      { return nil }

// New gives each npcmaker a maker of its own, the fallback's for a type the
// catalog lacks; a panicking hook is recovered, and the next call runs.
func TestMakersNewPerNpcmakerWithFallback(t *testing.T) {
	var got []string
	ctor := func(tag string) func() Maker {
		return func() Maker {
			seen := 0
			return Maker{MakerHooks: MakerHooks{OnScriptEvent: func(_ *Maker, e MakerEvent) {
				seen++
				if e.Name == "boom" {
					panic("boom")
				}
				got = append(got, tag+":"+e.Name+":"+string(rune('0'+seen)))
			}}}
		}
	}
	r := NewMakers(MakerCatalog{"event_maker": ctor("event")}, ctor("default"), MakerWorld{Night: func() bool { return false }}, zerolog.Nop())
	if !r.Registered("event_maker") || r.Registered("random_spawn") {
		t.Fatal("Registered disagrees with the catalog")
	}
	g := fakeGroup{def: &spawn.Maker{Name: "m"}}
	a, b := r.New("event_maker"), r.New("event_maker")
	c := r.New("random_spawn")
	a.ScriptEvent(g, "x", 0, 0)
	a.ScriptEvent(g, "boom", 0, 0)
	a.ScriptEvent(g, "y", 0, 0)
	b.ScriptEvent(g, "x", 0, 0)
	c.ScriptEvent(g, "x", 0, 0)
	want := []string{"event:x:1", "event:y:3", "event:x:1", "default:x:1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("hook calls = %v, want %v", got, want)
	}
}

// Heard is told of a script event sent to a maker before the maker's script
// runs, with the maker's name, the event and its two integers; a maker with
// no Heard to tell runs as before.
func TestMakersHeardIsToldBeforeTheScriptRuns(t *testing.T) {
	var got []string
	world := MakerWorld{Heard: func(maker, event string, int1, int2 int) {
		got = append(got, "heard:"+maker+":"+event+":"+string(rune('0'+int1))+string(rune('0'+int2)))
	}}
	ctor := func() Maker {
		return Maker{MakerHooks: MakerHooks{OnScriptEvent: func(_ *Maker, e MakerEvent) { got = append(got, "ran:"+e.Name) }}}
	}
	g := fakeGroup{def: &spawn.Maker{Name: "room"}}
	NewMakers(MakerCatalog{"t": ctor}, ctor, world, zerolog.Nop()).New("t").ScriptEvent(g, "1001", 2, 3)
	NewMakers(MakerCatalog{"t": ctor}, ctor, MakerWorld{}, zerolog.Nop()).New("t").ScriptEvent(g, "1000", 0, 0)
	want := []string{"heard:room:1001:23", "ran:1001", "ran:1000"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("calls = %v, want %v", got, want)
	}
}

// A maker sending its own npcmaker a script event is told to Heard, then
// runs its hook; the hook run directly through ScriptEvent is not a send.
func TestMakerSendSelfIsHeardAndDirectDispatchIsNot(t *testing.T) {
	var got []string
	world := MakerWorld{Heard: func(maker, event string, _, _ int) { got = append(got, "heard:"+maker+":"+event) }}
	ctor := func() Maker {
		return Maker{MakerHooks: MakerHooks{
			OnStart: func(m *Maker, e MakerStart) {
				m.SendSelf(MakerEvent{Group: e.Group, Name: "1000"})
				m.ScriptEvent(m, MakerEvent{Group: e.Group, Name: "10008"})
			},
			OnScriptEvent: func(_ *Maker, e MakerEvent) { got = append(got, "ran:"+e.Name) },
		}}
	}
	g := fakeGroup{def: &spawn.Maker{Name: "room"}}
	NewMakers(MakerCatalog{"t": ctor}, ctor, world, zerolog.Nop()).New("t").Start(g)
	want := []string{"heard:room:1000", "ran:1000", "ran:10008"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("calls = %v, want %v", got, want)
	}
}
