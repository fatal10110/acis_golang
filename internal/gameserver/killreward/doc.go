// Package killreward pays for a monster's death: the raid credit, the
// festival offerings, the cursed weapon roll, the item drops and the exp and
// sp shared between the attackers, their parties and their pets.
//
// It knows neither who spawns the NPC nor how a client hears of a reward.
// The spawner wires a Rewarder into the NPC's runtime, and the services a
// reward goes through (parties, command channels, raid points, cursed
// weapons) are the small interfaces of Config.
//
// A death is paid once, on the goroutine that lands the killing blow, before
// the death is broadcast, and always in the same order: raid credit, settings
// read once, top dealer chosen, festival offerings, cursed weapon roll, every
// item drop rolled, each rolled item handed out in turn (one that falls takes
// its id first, then its scatter), then exp and sp. The random draws and the
// packets of a kill follow that order.
package killreward
