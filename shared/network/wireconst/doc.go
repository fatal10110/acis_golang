// Package wireconst holds the numbers the game server's packets carry that
// are not opcodes: the system message ids, the kinds of their parameters,
// and the type, state and flag values a packet field takes. Each value is
// declared here and nowhere else.
//
// A constant's prefix names the field or the message it belongs to. Two
// prefixes reusing a number are two different values.
package wireconst
