package network

import (
	"context"
	"errors"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
)

// accessLevelStore stores a character's access level.
type accessLevelStore interface {
	SetAccessLevel(ctx context.Context, objectID int32, level int, title string) error
	SetAccessLevelKeepingTitle(ctx context.Context, objectID int32, level int) error
}

// characterWriteTimeout bounds one admin write of a character's stored
// row.
const characterWriteTimeout = 5 * time.Second

// accessLevel is the access level p plays under.
func (p *livePlayer) accessLevel() admin.AccessLevel {
	if a := p.access.Load(); a != nil {
		return *a
	}
	return admin.AccessLevel{}
}

// rankLevel is the access level the access hierarchy ranks p by
// (admin_hierarchy.go): the level p plays under, or the one a //gmoff window
// gives back while it is open, so dropping to the user level for a while
// opens p to no lower game master. One atomic read, safe from any goroutine.
func (p *livePlayer) rankLevel() int {
	if r := p.rank.Load(); r != nil {
		return *r
	}
	return p.accessLevel().Level
}

// publishAccess makes access the level p plays under and rank the level the
// access hierarchy ranks it by. It runs on p's queue.
func (p *livePlayer) publishAccess(access admin.AccessLevel, rank int) {
	p.rank.Store(&rank)
	p.access.Store(&access)
}

// IsGM reports whether p plays under a game master's access level: what a
// script's player handle reads.
func (p *livePlayer) IsGM() bool { return p.accessLevel().IsGM }

// applyAccessAppearance gives c what playing under access at level shows: a
// level above 0 takes the access level's name as title, even a level the
// table does not define and so reads as the user level, and the access
// level colors the name and title.
func applyAccessAppearance(c *player.Character, level int, access admin.AccessLevel) {
	if level > 0 {
		c.SetTitle(player.CutTitle(access.Name))
	}
	c.SetColors(access.Colors())
}

// resolveAccessLevel returns the access level a character given level plays
// under, logging a level the table does not define, which reads as the
// user level, and the master level.
func (l *GameClientLink) resolveAccessLevel(c *player.Character, level int) admin.AccessLevel {
	return l.admin.Grant(level, c.CharacterName(), l.log)
}

// applyLoadedAccessLevel gives a character just read from its row the title
// and colors its stored access level shows, before CharSelected carries
// them.
func (l *GameClientLink) applyLoadedAccessLevel(c *player.Character) {
	applyAccessAppearance(c, c.AccessLevel, l.resolveAccessLevel(c, c.AccessLevel))
}

// setAccessLevel moves live, on live's queue, to the access level level
// reads as. The damage permission, title, colors and game-master roster
// follow, and live and its observers are shown the change. The level and
// title reach the character row with live's next save.
//
// Any change ends a //gmoff window still open, so its restore never undoes
// a later change (#5123).
func (l *GameClientLink) setAccessLevel(live *livePlayer, level int) {
	l.setRankedAccessLevel(live, level, nil)
}

// setRankedAccessLevel is setAccessLevel ranking live at *rank rather than
// at the level it gives, when rank is not nil (adminGMOff).
func (l *GameClientLink) setRankedAccessLevel(live *livePlayer, level int, rank *int) {
	live.dropGMOff()
	access := l.resolveAccessLevel(live.Character, level)
	ranked := access.Level
	if rank != nil {
		ranked = *rank
	}
	live.publishAccess(access, ranked)
	live.SetCanGiveDamage(access.GiveDamage)
	live.SetSeesInvisible(access.IsGM)
	applyAccessAppearance(live.Character, level, access)
	if access.IsGM {
		// A GM already listed keeps its hidden state.
		if !l.gms.Contains(live) {
			l.gms.Add(live, false)
		}
	} else {
		l.gms.Remove(live)
	}
	l.broadcastCharacterInfo(live)
}

// storeLeavingAccessLevel stores the level and title setAccessLevel would
// have given target, which has begun leaving the world and so missed the
// change: the stored level must not depend on the target still playing. It
// runs once target's logout saves are queued (onPlayerOr), so it lands
// after them.
func (l *GameClientLink) storeLeavingAccessLevel(target *livePlayer, level int) {
	access := l.resolveAccessLevel(target.Character, level)
	title := target.Title()
	if level > 0 {
		title = player.CutTitle(access.Name)
	}
	l.storeAccessLevel(target.ObjectID(), access.Level, title)
}

// storeAccessLevel writes objectID's access level, and the title the change
// left it, on its persistence lane, ahead of any save its logout queues
// after.
func (l *GameClientLink) storeAccessLevel(objectID int32, level int, title string) {
	if l.accessLevels == nil {
		return
	}
	store := l.accessLevels
	l.holdCharacterWrite(objectID, "store access level", func(ctx context.Context) error {
		return store.SetAccessLevel(ctx, objectID, level, title)
	})
}

// Range of the stored access level column (MEDIUMINT).
const (
	minStoredAccessLevel = -1 << 23
	maxStoredAccessLevel = 1<<23 - 1
)

// storableAccessLevel reports whether level fits the stored access level
// column.
func storableAccessLevel(level int) bool {
	return level >= minStoredAccessLevel && level <= maxStoredAccessLevel
}

// storeOfflineAccessLevel writes level as the access level of objectID, a
// character out of the world, on its persistence lane; its title stays.
// The write is held until it lands; failed, when given, runs on the lane once,
// when the write is held: refused itself, or left waiting for an older save or
// write of the character that is (#5129).
func (l *GameClientLink) storeOfflineAccessLevel(objectID int32, level int, failed func()) {
	if l.accessLevels == nil {
		return
	}
	store := l.accessLevels
	// Only objectID's lane touches it.
	landed := false
	l.holdCharacterWrite(objectID, "store access level", func(ctx context.Context) error {
		if err := store.SetAccessLevelKeepingTitle(ctx, objectID, level); err != nil {
			return err
		}
		landed = true
		return nil
	})
	if failed == nil {
		return
	}
	// Queued behind the write's own job, so it runs once that gave up.
	l.persist.Enqueue(objectID, func() {
		if !landed {
			failed()
		}
	})
}

// errNoLoginLink is the failure of a request to the login server while no
// link to it is up.
var errNoLoginLink = errors.New("no login server link")

// sendAccountAccessLevel asks the login server to give account level. A
// request the link cannot send is logged and its error returned, so the
// command that asked can say so (#5127). admitted reports that the login
// server admitted account on this link and so applies the request; any
// other it may refuse (#5480).
func (l *GameClientLink) sendAccountAccessLevel(account string, level int32) (admitted bool, err error) {
	var link *LoginLink
	if l.loginLink != nil {
		link = l.loginLink()
	}
	err = errNoLoginLink
	if link != nil {
		admitted = link.Admitted(account)
		err = link.SendAccessLevelChange(account, level)
	}
	if err != nil {
		l.log.Error().Err(err).Str("account", account).Int32("level", level).Msg("send account access level")
	}
	return admitted, err
}

// accessRequestSent answers a GM whose access level request for account,
// a ban or an unban as kind says, was sent. Unless the login server admitted
// the account here it may refuse the request, without telling this server,
// and the answer says so.
func accessRequestSent(kind, account string, admitted bool) string {
	text := kind + " request sent for account " + account + "."
	if !admitted {
		text += " The login server applies it only if it lets this server change that account."
	}
	return text
}
