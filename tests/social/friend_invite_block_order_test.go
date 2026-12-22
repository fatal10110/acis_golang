package social

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// TestFriendInviteBlockOrderAroundGM invites a GM that has the requester on
// its block list: the GM refusal comes before the block list, and blocking
// everything comes before both.
func TestFriendInviteBlockOrderAroundGM(t *testing.T) {
	t.Parallel()
	levels, err := admin.NewData([]admin.AccessLevel{
		{Level: 0, Name: "User", NameColor: "FFFFFF", TitleColor: "FFFF77", AllowTransaction: true},
		{Level: 7, Name: "GM", NameColor: "FFFFFF", TitleColor: "FFFF77", IsGM: true, AllowTransaction: true},
	}, nil)
	if err != nil {
		t.Fatalf("admin.NewData: %v", err)
	}
	p := bootPair(t, gameservertest.WithAdmin(levels))
	p.setAccessLevel(t, p.bobbyID, 7)
	p.enterAll(t)
	p.srv.Relations.Block(p.bobbyID, p.aliceID)

	p.alice.Send(encodeFriendInvite("Bobby"))
	assertStaticSystemMessage(t, p.alice.Read(), serverpackets.SystemMessagePlayerIsRejectingFriendInvitations)
	assertAddResult(t, p.alice.Read(), false)

	p.bobby.Send(encodeBlock(clientpackets.BlockAll, ""))
	drainUntilQuiet(t, p.bobby)
	p.alice.Send(encodeFriendInvite("Bobby"))
	assertSystemMessageText(t, p.alice.Read(), serverpackets.SystemMessageS1BlockedEverything, "Bobby")
	assertAddResult(t, p.alice.Read(), false)
	assertSilent(t, p.bobby, "GM after refused invitations")
}
