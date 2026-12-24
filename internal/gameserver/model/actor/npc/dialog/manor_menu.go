package dialog

import (
	"strconv"
	"strings"
)

// ManorMenu is a manor_menu_select command: the window asked for, the
// castle (negative: the NPC's own) and whether the next period is shown.
// The zero ManorMenu asks for no window.
type ManorMenu struct {
	Ask, State int
	Next       bool
}

// ParseManorMenu reads the ask, state and time values from the first three
// '&'-separated tokens of s, each value being what follows the token's
// first '=' up to the next one. It reports false for a command short of a
// token or value, or an ask or state that is no int.
func ParseManorMenu(s string) (ManorMenu, bool) {
	tokens := strings.FieldsFunc(s, func(r rune) bool { return r == '&' })
	if len(tokens) < 3 {
		return ManorMenu{}, false
	}
	var values [3]string
	for i := range values {
		parts := strings.Split(tokens[i], "=")
		for len(parts) > 0 && parts[len(parts)-1] == "" {
			parts = parts[:len(parts)-1]
		}
		if len(parts) < 2 {
			return ManorMenu{}, false
		}
		values[i] = parts[1]
	}
	ask, err := strconv.ParseInt(values[0], 10, 32)
	if err != nil {
		return ManorMenu{}, false
	}
	state, err := strconv.ParseInt(values[1], 10, 32)
	if err != nil {
		return ManorMenu{}, false
	}
	return ManorMenu{Ask: int(ask), State: int(state), Next: values[2] == "1"}, true
}

// ChamberlainManorMenu is the manor window a chamberlain dialog's
// manor_menu_select command asks for, read past its '?': none when it does
// not parse.
func ChamberlainManorMenu(command string) ManorMenu {
	menu, _ := ParseManorMenu(command[strings.IndexByte(command, '?')+1:])
	return menu
}
