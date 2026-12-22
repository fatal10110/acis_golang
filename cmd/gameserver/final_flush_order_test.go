package main

import (
	"os"
	"strings"
	"testing"
)

// TestFinalFlushesFollowThePersistDrain checks the invoke order that has the
// relation, petition and scheme flushes stop after the persistence worker's
// drain: fx stops in reverse. The drain runs writes older than what those
// flushes store, so one running after them could put an old row back.
func TestFinalFlushesFollowThePersistDrain(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	drain := strings.Index(string(src), " startItemInstances,")
	if drain < 0 {
		t.Fatal("main.go does not invoke startItemInstances")
	}
	for _, flush := range []string{"startRelationPersistence", "startPetitionPersistence", "startSchemeBuffer"} {
		if at := strings.Index(string(src), " "+flush+","); at < 0 || at > drain {
			t.Errorf("%s is not invoked before startItemInstances", flush)
		}
	}
}
