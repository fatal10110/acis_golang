package dialog

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/festival"
)

// TestFestivalCommands pins what a festival guide's own commands read: the
// one character after "Festival ", the number after "FestivalDesc ", and
// the seal stone of the signup, which only item 2 needs.
func TestFestivalCommands(t *testing.T) {
	t.Parallel()
	guide := newSpeaker(t, "FestivalGuide", 31127)
	run := func(cmd festival.GuideCommand) BypassReply {
		return BypassReply{Outcome: BypassFestival, Festival: cmd}
	}
	for _, tc := range []struct {
		command string
		want    BypassReply
	}{
		{"FestivalDesc 12", run(festival.GuideCommand{Val: 12, Description: true})},
		{"FestivalDesc", BypassReply{Outcome: BypassAborted}},
		{"FestivalDesc x", BypassReply{Outcome: BypassAborted}},
		{"Festival 0", run(festival.GuideCommand{})},
		{"Festival 1 x", run(festival.GuideCommand{Val: 1})},
		{"Festival 2 6360", run(festival.GuideCommand{Val: 2, Stone: 6360})},
		{"Festival 2", run(festival.GuideCommand{Val: 2, BadStone: true})},
		{"Festival 2 ", run(festival.GuideCommand{Val: 2, BadStone: true})},
		{"Festival 2 x", run(festival.GuideCommand{Val: 2, BadStone: true})},
		{"Festival 9", run(festival.GuideCommand{Val: 9})},
		{"Festival", BypassReply{Outcome: BypassAborted}},
		{"Festival x", BypassReply{Outcome: BypassAborted}},
	} {
		if got := guide.Bypass(noPages{}, ChatRules{}, Talker{}, tc.command); got != tc.want {
			t.Errorf("Bypass(%q) = %+v, want %+v", tc.command, got, tc.want)
		}
	}
}
