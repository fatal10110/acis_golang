package network

import (
	"errors"

	"github.com/fatal10110/acis_golang/internal/gameserver/access"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
)

var _ access.Player = (*livePlayer)(nil)

// AccessRights is the access level p plays under, as access.Service changes
// it.
func (p *livePlayer) AccessRights() *access.Rights { return &p.rights }

// accessLevel is the access level p plays under.
func (p *livePlayer) accessLevel() admin.AccessLevel { return p.rights.Level() }

// rankLevel is the access level the access hierarchy ranks p by
// (admin_hierarchy.go). Safe from any goroutine.
func (p *livePlayer) rankLevel() int { return p.rights.Rank() }

// IsGM reports whether p plays under a game master's access level: what a
// script's player handle reads.
func (p *livePlayer) IsGM() bool { return p.accessLevel().IsGM }

// errNoLoginLink is the failure of a request to the login server while no
// link to it is up.
var errNoLoginLink = errors.New("no login server link")

// sendAccountAccessLevel asks the login server to give account level. A
// request the link cannot send is logged and its error returned, so the
// command that asked can say so (#5127). admitted reports that the login
// server admitted account on this link and so applies the request; any
// other it may refuse (#5480).
func (l *GameClientLink) sendAccountAccessLevel(account string, level int32) (admitted bool, err error) {
	var link LoginLink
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
