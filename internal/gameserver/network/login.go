package network

import "github.com/fatal10110/acis_golang/internal/link"

// LoginLink is the established link to the login server, as client
// connections use it. A func() LoginLink returns a nil interface, never one
// holding a nil link, while no link is up.
type LoginLink interface {
	// Done is closed once the link has ended.
	Done() <-chan struct{}
	// SendPlayerAuthRequest asks the login server to validate a client's
	// session keys; the answer arrives apart (see PlayerAuthAnswers).
	SendPlayerAuthRequest(req link.PlayerAuthRequest) error
	// Admit records that the login server's approval of account reached the
	// client that asked for it, and Admitted reports whether it did and no
	// logout was sent since.
	Admit(account string)
	Admitted(account string) bool
	SendPlayerInGame(accounts []string) error
	SendPlayerLogout(account string) error
	SendAccessLevelChange(account string, level int32) error
}

// LoginStatus is how the login server lists this server, as the GM commands
// read and change it. A change is pushed to the login server at once.
type LoginStatus interface {
	Type() link.ServerType
	ServerName() string
	MaxPlayers() int32
	SetMaxPlayers(n int32)
	SetGMOnly(on bool)
}
