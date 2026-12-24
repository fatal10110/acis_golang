package dialog

import "strings"

// villageMasterClanCommands are the clan and alliance commands a village
// master runs itself, matched on the command's first word ignoring case.
var villageMasterClanCommands = []string{
	"create_clan", "increase_clan_level", "change_clan_leader", "cancel_clan_leader_change",
	"learn_clan_skills", "create_ally", "dissolve_ally", "dissolve_clan", "recover_clan",
	"create_academy", "create_royal", "create_knight", "rename_pledge", "assign_subpl_leader",
}

// villageMasterClanCommand reports whether command is a clan command a
// village master runs.
func villageMasterClanCommand(command string) bool {
	first := firstToken(command)
	for _, c := range villageMasterClanCommands {
		if strings.EqualFold(first, c) {
			return true
		}
	}
	return false
}

// firstToken is command's first space-separated word.
func firstToken(command string) string {
	command = strings.TrimLeft(command, " ")
	if i := strings.IndexByte(command, ' '); i >= 0 {
		return command[:i]
	}
	return command
}
