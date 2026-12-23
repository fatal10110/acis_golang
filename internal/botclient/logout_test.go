package botclient

import (
	"testing"

	"github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestLogoutRefusalIsToldByItsMessage feeds a bot that has sent Logout the
// ActionFailed still owed to an earlier action, which is no refusal however
// late LeaveWorld follows it, and then each message a refused logout is
// answered with.
func TestLogoutRefusalIsToldByItsMessage(t *testing.T) {
	message := func(id int32) []byte {
		var w wire.Writer
		serverpackets.EncodeSystemMessage(&w, serverpackets.SystemMessage{ID: id})
		return w.Bytes()
	}
	observe := func(raw []byte) bool {
		t.Helper()
		s := &botState{targets: map[int32]npcSighting{}, loggingOut: true, refused: make(chan struct{}, 1)}
		if err := s.observe(raw); err != nil {
			t.Fatalf("observe %x: %v", raw, err)
		}
		return len(s.refused) != 0
	}

	for name, raw := range map[string][]byte{
		"ActionFailed":  {opcode.GameServerActionFailed},
		"other message": message(wireconst.SystemMessageYouAreNotAClanMember),
	} {
		if observe(raw) {
			t.Errorf("%s counted as a refused logout", name)
		}
	}
	for _, id := range []int32{wireconst.SystemMessageCannotLogoutWhileFighting, wireconst.SystemMessageNoLogoutHere} {
		if !observe(message(id)) {
			t.Errorf("message %d not counted as a refused logout", id)
		}
	}
}
