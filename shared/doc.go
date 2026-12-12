// Package shared is the root of a module that the servers and clients
// outside this repository both import: the wire encoding, the packet opcodes,
// the system message ids and other values server packets carry, the layouts
// of the game client packets, of some game server packets and of the login
// packets in both directions, the login, link and game ciphers, geodata (the
// region format, the region loader, the terrain engine, the pathfinder and the
// step arithmetic of a move over them), the
// item and skill types, the combat arithmetic over them, the final stats of a
// creature (see skill/creaturestat, which also builds one from plain values),
// the static door templates, a player character's race, and the datapack
// loaders of recipes, shop lists, hennas, multisells and teleports with the
// types they fill.
//
// It never imports a server package. Its exported names and their behavior
// are a public API: changing one is a new version for a consumer.
package shared
