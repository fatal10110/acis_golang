package npc

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/rs/zerolog"
)

// failingFolkRoute refuses every route walk.
type failingFolkRoute struct{}

func (failingFolkRoute) Walk(task.WalkerActor, string, string) error {
	return errors.New("no walk")
}
func (failingFolkRoute) LeaveRoute(task.WalkerActor) {}

func TestFolkRouteWalkErrorNamesTheActor(t *testing.T) {
	inst, err := NewInstance(7, &Template{ID: 31357, TemplateID: 31357, Type: "Folk", Level: 1, HPMax: 100, CanMove: true})
	if err != nil {
		t.Fatalf("new instance: %v", err)
	}
	f, err := NewFolk(inst)
	if err != nil {
		t.Fatalf("new folk: %v", err)
	}
	var logs bytes.Buffer
	logger := zerolog.New(&logs)
	if _, err := f.EnableMovement(FolkMovement{Geo: hostileGeo{}, Queue: idleQueue(), Route: failingFolkRoute{}, Log: &logger}); err != nil {
		t.Fatalf("enable movement: %v", err)
	}

	f.StartRoute("walk")

	for _, want := range []string{`"level":"debug"`, `"object_id":7`, `"step":"route walk"`, `"error":"no walk"`} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("log = %q, want %s", logs.String(), want)
		}
	}
}
