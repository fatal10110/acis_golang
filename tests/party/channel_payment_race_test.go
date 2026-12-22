package party

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// invitePartyToChannel has the Leader invite the party to leads into its
// command channel, leaving the invitation unanswered.
func (g *group) invitePartyToChannel(t *testing.T, to int) {
	t.Helper()
	g.players[0].c.Send(encodeExtendedName(clientpackets.OpcodeRequestExAskJoinMPCC, g.players[to].name))
	assertSystemMessageText(t, skipPositions(g.players[to].c), msgConfirmFrom, g.players[0].name)
	if ask := skipPositions(g.players[to].c); extendedSub(ask) != subAskJoinMPCC {
		t.Fatalf("invitation frame = %x, want ExAskJoinMPCC", ask)
	}
}

// TestChannelRacingAnswersPayOneGuide: two invited party leaders accept at
// once and the leader holds one Strategy Guide. One channel forms, the
// guide is spent once, and no answer is refused.
func TestChannelRacingAnswersPayOneGuide(t *testing.T) {
	t.Parallel()
	g, _ := bootAuthority(t, []seat{{"Leader", 40}, {"Member", 30}, {"Other", 40}, {"Fourth", 50}, {"Fifth", 30}, {"Sixth", 30}},
		authorityClan{level: 5, leads: true}, 1)
	g.invite(t, 0, 1, 0)
	g.invite(t, 2, 3, 0)
	g.invite(t, 4, 5, 0)
	g.invitePartyToChannel(t, 2)
	g.invitePartyToChannel(t, 4)
	g.quiet(t)

	accept := encodeExtendedInt(clientpackets.OpcodeRequestExAcceptJoinMPCC, 1)
	g.players[2].c.Send(accept)
	g.players[4].c.Send(accept)
	g.srv.Settle(t)

	leader := events(t, drainFrames(t, g.players[0].c))
	formed := []int{msgS1Disappeared, msgFormed, ext(subOpenMPCC)}
	// The second answer finds its invitation gone, or joins the channel the
	// first formed.
	if !slices.Equal(leader, formed) && !slices.Equal(leader, append(formed, ext(subPartyInfoMPCCU))) {
		t.Fatalf("Leader events = %v, want one formation paid once", leader)
	}
	if n := heldGuides(t, g); n != 0 {
		t.Fatalf("guides after the answers = %d, want 0", n)
	}
}

// TestChannelGuideDroppedAsTheAnswerLands: the guide leaves the leader's
// inventory while the acceptance is being handled. Either it is spent on
// the channel, or it is gone first and no channel forms: never both, never
// a channel for free.
func TestChannelGuideDroppedAsTheAnswerLands(t *testing.T) {
	t.Parallel()
	g, guideID := bootAuthority(t, []seat{{"Leader", 40}, {"Member", 30}, {"Other", 40}, {"Fourth", 50}},
		authorityClan{level: 5, leads: true}, 1)
	g.invite(t, 0, 1, 0)
	g.invite(t, 2, 3, 0)
	g.invitePartyToChannel(t, 2)
	g.quiet(t)

	inv := g.srv.PlayerInventory(t, g.players[0].id)
	queue := g.srv.PlayerQueue(t, g.players[0].id)
	dropped := make(chan bool, 1)
	g.players[2].c.Send(encodeExtendedInt(clientpackets.OpcodeRequestExAcceptJoinMPCC, 1))
	if !queue.Post(func() { dropped <- inv.DestroyByObjectID(guideID, 1) != nil }) {
		t.Fatal("leader queue closed")
	}
	gone := <-dropped
	g.srv.Settle(t)

	leader := events(t, drainFrames(t, g.players[0].c))
	if gone {
		assertEvents(t, leader, []int{msgNotEnoughItems, msgCannotSetup}, "Leader, guide gone first")
		for _, p := range g.players[1:] {
			assertSilent(t, p.c, p.name+" after a refused formation")
		}
		return
	}
	assertEvents(t, leader, []int{msgS1Disappeared, msgFormed, ext(subOpenMPCC)}, "Leader, guide paid first")
	if n := heldGuides(t, g); n != 0 {
		t.Fatalf("guides after the formation = %d, want 0", n)
	}
}
