package network

import (
	"context"
	"strconv"
)

// The access hierarchy (parity exception #5155): a game master grants no
// access level above its own, and sets the access of, bans, jails or kicks
// no character playing under a higher one. Equal and lower levels stay open
// to it.

// adminSetAccessCommand is the command word //set access is checked
// against, so the rights to change a name, title or karma do not grant
// access changes. A command table without it checks admin_set instead.
const adminSetAccessCommand = "admin_set_access"

// mayGrantAccess reports whether gm may grant level, telling gm when not.
func mayGrantAccess(gm *livePlayer, level int) bool {
	if gm.accessLevel().Covers(level) {
		return true
	}
	sendText(gm, "You can't grant an access level above your own ("+strconv.Itoa(gm.accessLevel().Level)+").")
	return false
}

// mayActOn reports whether gm may act on the character named name, playing
// under access level level, telling gm when not.
func mayActOn(gm *livePlayer, name string, level int) bool {
	if gm.accessLevel().Covers(level) {
		return true
	}
	sendText(gm, name+"'s access level is higher than yours.")
	return false
}

// mayActOnLive is mayActOn for online target, at the level it is ranked by
// (rankLevel).
func mayActOnLive(gm, target *livePlayer) bool {
	return mayActOn(gm, target.CharacterName(), target.rankLevel())
}

// adminOnAccount runs act for gm once the characters of account are known
// to play under no access level above gm's, telling gm and running nothing
// when one does. The levels are looked up off gm's queue (deferLookup), act
// running back on it; a failed lookup is logged and answered with failed.
// Without a character directory act runs at once.
func (l *GameClientLink) adminOnAccount(gm *livePlayer, account string, act func(), failed func()) {
	if l.characters == nil {
		act()
		return
	}
	gm.deferLookup(func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, adminLookupTimeout)
		defer cancel()
		levels, err := l.characters.AccountAccessLevels(ctx, account)
		onLive(gm, func() {
			if err != nil {
				l.log.Error().Err(err).Str("account", account).Msg("admin: account access levels")
				failed()
				return
			}
			for _, level := range levels {
				if !gm.accessLevel().Covers(l.admin.Resolve(level).Level) {
					sendText(gm, "Account "+account+" holds a character whose access level is higher than yours.")
					return
				}
			}
			act()
		})
	})
}
