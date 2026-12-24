package dialog

import (
	"strconv"
	"strings"
)

// GenericCommand is one of the generic dialog commands every NPC that talks
// answers, civilian or hostile.
type GenericCommand int

const (
	// GenericOther is any command but the generic ones: the NPC's own
	// dialog answers it, if any.
	GenericOther GenericCommand = iota
	// GenericTerritoryStatus shows the territory status of the NPC's
	// castle.
	GenericTerritoryStatus
	// GenericQuest opens the NPC's quest windows.
	GenericQuest
	// GenericChat opens chat page Val.
	GenericChat
	// GenericLink opens the page at Path.
	GenericLink
	// GenericRefused answers nothing of its own.
	GenericRefused
	// GenericAborted stops the handling: nothing more is sent.
	GenericAborted
)

// GenericReply is the reading of one generic dialog command.
type GenericReply struct {
	Command GenericCommand
	// Val is the chat page GenericChat opens.
	Val int
	// Path is the datapack page GenericLink opens.
	Path string
}

// ParseGeneric reads command, the part of an npc_<objectId>_<command>
// link after the object id, as the generic NPC dialog does: TerritoryStatus
// in any case; Quest[ <name>]; Chat <n>, page 0 when n is missing or does
// not parse; and Link <path>, data/html/<path> trimmed, refused when it
// climbs out with "..", aborting when the command is too short to hold a
// path. Arguments start at a character offset counted in UTF-16 units, as
// the client encodes them. Any other command is GenericOther.
func ParseGeneric(command string) GenericReply {
	switch {
	case strings.EqualFold(command, "TerritoryStatus"):
		return GenericReply{Command: GenericTerritoryStatus}
	case strings.HasPrefix(command, "Quest"):
		return GenericReply{Command: GenericQuest}
	case strings.HasPrefix(command, "Chat"):
		reply := GenericReply{Command: GenericChat}
		if arg, ok := commandChars(command, 5, -1); ok {
			if n, err := strconv.ParseInt(arg, 10, 32); err == nil {
				reply.Val = int(n)
			}
		}
		return reply
	case strings.HasPrefix(command, "Link"):
		arg, ok := commandChars(command, 5, -1)
		if !ok {
			return GenericReply{Command: GenericAborted}
		}
		path := strings.TrimFunc(arg, isCtrlOrSpace)
		if strings.Contains(path, "..") {
			return GenericReply{Command: GenericRefused}
		}
		return GenericReply{Command: GenericLink, Path: "data/html/" + path}
	}
	return GenericReply{Command: GenericOther}
}
