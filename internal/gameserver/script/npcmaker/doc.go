// Package npcmaker is the contract between a running npcmaker and its maker:
// the group, spawns and NPCs a maker script works on, which the NPC
// population implements, and the maker hooks the population raises. It sits
// below both, so the population does not depend on the script engine.
package npcmaker
