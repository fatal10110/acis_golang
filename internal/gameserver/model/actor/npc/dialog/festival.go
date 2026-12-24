package dialog

import (
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/internal/gameserver/festival"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
)

// festivalGuideBypass answers the commands a festival guide or witch
// handles itself; ok is false for any other type, and for a command the
// generic dialog answers. FestivalDesc <n> reads n from the fourteenth
// character on and Festival <n> reads the one character after "Festival ":
// a command too short to hold it, or whose number does not parse, stops the
// handling. Any command starting with Chat re-opens the guide's or witch's
// page, whatever page it names.
func (s Speaker) festivalGuideBypass(pages Pages, kind npc.InstanceKind, talker Talker, command string, reply BypassReply) (BypassReply, bool) {
	if kind != npc.KindFestivalGuide {
		return reply, false
	}
	switch {
	case strings.HasPrefix(command, "FestivalDesc"):
		arg, ok := commandChars(command, 13, -1)
		if !ok {
			reply.Outcome = BypassAborted
			return reply, true
		}
		n, err := strconv.ParseInt(arg, 10, 32)
		if err != nil {
			reply.Outcome = BypassAborted
			return reply, true
		}
		reply.Outcome, reply.Festival = BypassFestival, festival.GuideCommand{Val: int(n), Description: true}
	case strings.HasPrefix(command, "Festival"):
		arg, ok := commandChars(command, 9, 10)
		if !ok {
			reply.Outcome = BypassAborted
			return reply, true
		}
		n, err := strconv.Atoi(arg)
		if err != nil {
			reply.Outcome = BypassAborted
			return reply, true
		}
		reply.Outcome, reply.Festival = BypassFestival, festivalCommand(n, command)
	case strings.HasPrefix(command, "Chat"):
		notice := ""
		if talker.FestivalNotice != nil {
			notice = talker.FestivalNotice()
		}
		reply.Outcome = BypassChatWindow
		reply.HTML = strings.ReplaceAll(s.page(pages, festivalGuidePath(s.npcID())), "%festivalMins%", notice)
	default:
		return reply, false
	}
	return reply, true
}

// signupStoneOffset is where the stone of "Festival 2 <stone>" starts, in
// bytes.
const signupStoneOffset = len("Festival 2 ")

// festivalCommand is the "Festival <val>" command, with the seal stone the
// signup, val 2, is paid in.
func festivalCommand(val int, command string) festival.GuideCommand {
	cmd := festival.GuideCommand{Val: val}
	if val != 2 {
		return cmd
	}
	if len(command) < signupStoneOffset {
		cmd.BadStone = true
		return cmd
	}
	stone, err := strconv.Atoi(command[signupStoneOffset:])
	if err != nil {
		cmd.BadStone = true
		return cmd
	}
	cmd.Stone = stone
	return cmd
}
