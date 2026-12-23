package ai

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
)

// failingFollowMove rejects every offensive follow with an error.
type failingFollowMove struct{ recordingMove }

func (*failingFollowMove) MaybeStartOffensiveFollow(attackable.Combatant, int) (bool, error) {
	return false, errors.New("cannot walk")
}

func TestPlayerAttackTracesDroppedChaseError(t *testing.T) {
	var buf bytes.Buffer
	brain := NewPlayerAttack(gatePlayerFake(1, 30, 500), &failingFollowMove{}, &recordingAttack{canAttack: true})
	brain.SetLogger(zerolog.New(&buf))

	brain.Start(gatePlayerFake(3, 30, 0), false)

	got := buf.String()
	for _, want := range []string{`"level":"debug"`, `"error":"cannot walk"`, `"object_id":1`, `"step":"attack chase"`} {
		if !strings.Contains(got, want) || strings.Count(got, "\n") != 1 {
			t.Fatalf("logged = %q, want one line containing %s", got, want)
		}
	}
}
