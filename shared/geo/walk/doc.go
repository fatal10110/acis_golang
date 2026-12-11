// Package walk is the step arithmetic of a move: where each position update
// lands a walker on the geodata floor, and where a step the geodata refuses
// stops it. The server moves its actors with it, so a client that runs it
// knows where a move it is about to send will end.
//
// A walk is a chain of position updates along a straight leg. Step runs one
// update of a ground walker; Steps runs a player's whole chain. Swimming and
// flying measure their legs with Advance and settle their own heights.
package walk
