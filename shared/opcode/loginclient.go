// Opcodes of the packets a client sends to a login server.

package opcode

// LoginClientAuthGameGuard is the wire opcode for AuthGameGuard, sent by the
// client immediately after connecting.
const LoginClientAuthGameGuard = 0x07

// LoginClientRequestAuthLogin is the wire opcode for RequestAuthLogin, valid once
// the client has answered the GameGuard challenge.
const LoginClientRequestAuthLogin = 0x00

// LoginClientRequestServerList is the wire opcode for RequestServerList, valid
// once the client has authenticated its login/password.
const LoginClientRequestServerList = 0x05

// LoginClientRequestServerLogin is the wire opcode for RequestServerLogin, valid
// once the client has authenticated its login/password.
const LoginClientRequestServerLogin = 0x02
