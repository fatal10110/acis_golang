// Opcodes of the packets a login server sends to a client.

package opcode

// LoginServerAccountKicked is the wire opcode for AccountKicked, sent to
// force-disconnect a client already logged in elsewhere or under sanction.
const LoginServerAccountKicked = 0x02

// LoginServerGGAuth is the wire opcode for GGAuth, the (no-op) GameGuard
// challenge response.
const LoginServerGGAuth = 0x0b

// LoginServerInit is the wire opcode for Init, the first packet the server sends
// after a client connects.
const LoginServerInit = 0x00

// LoginServerLoginFail is the wire opcode for LoginFail, sent when login
// authentication is rejected.
const LoginServerLoginFail = 0x01

// LoginServerLoginOk is the wire opcode for LoginOk, sent after a successful
// login authentication.
const LoginServerLoginOk = 0x03

// LoginServerPlayFail is the wire opcode for PlayFail, sent when a client may not
// play on the chosen game server.
const LoginServerPlayFail = 0x06

// LoginServerPlayOk is the wire opcode for PlayOk, sent after a client selects a
// game server it may play on.
const LoginServerPlayOk = 0x07

// LoginServerServerList is the wire opcode for ServerList, listing the game
// servers a client may choose from.
const LoginServerServerList = 0x04
