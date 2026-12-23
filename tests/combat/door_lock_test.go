package combat

import (
	"sync"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
)

// TestDoorChangedFromManySidesReachesTheClientInOrder toggles, damages and
// reloads one door at once beside a player. Every DoorStatusUpdate the
// player gets of one door object differs from the one before by the one
// change it reports, so a toggle and a hit decided on two goroutines never
// arrive swapped or with each other's state; the last one shows the door
// as it stands.
func TestDoorChangedFromManySidesReachesTheClientInOrder(t *testing.T) {
	t.Parallel()
	const doorID, maxHP, rounds = 19210001, 1000, 30
	tmpl := &door.Template{
		ID: doorID, Name: "gate", Kind: door.KindDoor, Level: 1,
		Position: location.Location{X: 200, Y: hostileY, Z: hostileZ},
		Coordinates: []location.Point{
			{X: 192, Y: hostileY - 8}, {X: 208, Y: hostileY - 8}, {X: 208, Y: hostileY + 8}, {X: 192, Y: hostileY + 8},
		},
		HP: maxHP, PDef: 100, MDef: 100, Height: 32,
	}
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Watcher", 5, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithDoors(tmpl),
	)
	// The door is known at spawn and adds its frames to the entry, so the
	// entry is drained rather than matched.
	srv.Client.Send(clientwire.RequestGameStart(0))
	srv.Client.Send(clientwire.EnterWorld())
	srv.Client.ReadQueued()
	table, err := door.NewTable([]*door.Template{tmpl})
	if err != nil {
		t.Fatal(err)
	}
	boot, _ := srv.WorldObjects.Door(doorID)

	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, change := range []func(i int){
		func(int) { srv.WorldObjects.SetDoorOpen(doorID, true) },
		func(int) { srv.WorldObjects.SetDoorOpen(doorID, false) },
		func(int) {
			gate, _ := srv.WorldObjects.Door(doorID)
			gate.TakeHP(1)
		},
		func(i int) {
			if i%10 != 0 {
				return
			}
			if err := srv.WorldObjects.ReloadDoors(table); err != nil {
				t.Errorf("ReloadDoors: %v", err)
			}
		},
	} {
		wg.Go(func() {
			<-start
			for i := range rounds {
				change(i)
			}
		})
	}
	close(start)
	wg.Wait()

	last := map[int32]layout.DoorStatusUpdate{
		boot.ObjectID(): {ObjectID: boot.ObjectID(), Closed: true, DoorID: doorID, MaxHP: maxHP, HP: maxHP},
	}
	for _, frame := range srv.Client.ReadQueued() {
		if frame[0] != serverpackets.OpcodeDoorStatusUpdate {
			continue
		}
		got, err := layout.DecodeDoorStatusUpdate(frame)
		if err != nil {
			t.Fatal(err)
		}
		prev, seen := last[got.ObjectID]
		last[got.ObjectID] = got
		if !seen {
			continue // the new door entering the world
		}
		want := prev
		if got.HP == prev.HP {
			want.Closed = !prev.Closed
		} else {
			want.HP--
		}
		want.Damage = got.Damage
		if got != want {
			t.Fatalf("DoorStatusUpdate = %+v after %+v, want one change", got, prev)
		}
	}

	gate, _ := srv.WorldObjects.Door(doorID)
	if gate == boot || len(last) != rounds/10+1 {
		t.Fatalf("the player saw %d doors, want the boot door and one for each of %d reloads", len(last), rounds/10)
	}
	want := layout.DoorStatusUpdate{
		ObjectID: gate.ObjectID(), Closed: !gate.Opened(), Damage: int32(gate.Damage()),
		DoorID: doorID, MaxHP: maxHP, HP: int32(gate.HP()),
	}
	if got := last[gate.ObjectID()]; got != want {
		t.Fatalf("last DoorStatusUpdate of the standing door = %+v, want %+v", got, want)
	}
}
