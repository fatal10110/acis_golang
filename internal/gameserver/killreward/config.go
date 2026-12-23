package killreward

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"

// Config is what a kill's rewards read besides the NPC: the settings in
// force and the services the rewards go through.
type Config struct {
	// Settings holds the reward settings in force; nil rewards under the
	// zero settings.
	Settings *Book
	// PlayerLevels is the exp table a reward levels a player up by.
	PlayerLevels *player.LevelTable
	// Parties resolves a rewarded player's party; nil rewards every
	// attacker alone.
	Parties Parties
	// RaidKills credits a raid or grand boss kill to the killer's side;
	// nil credits nobody.
	RaidKills RaidKillRecorder
	// Channels resolves the command channel that wins a raid or grand
	// boss's loot rights; nil lets no channel win them.
	Channels LootChannels
	// CursedWeapons rolls a monster kill's cursed weapon drop; nil drops
	// none.
	CursedWeapons CursedWeaponDrops
}

// CursedWeaponDrops rolls whether a monster kill drops a cursed weapon.
type CursedWeaponDrops interface {
	// DropCursedWeapon rolls killer's kill of the monster dropperID, which
	// died at (x, y, z).
	DropCursedWeapon(killer *player.Character, dropperID int32, x, y, z int)
}

// RaidKillRecorder credits a raid or grand boss kill.
type RaidKillRecorder interface {
	// RecordRaidKill credits the kill of the boss, of npc id bossID and
	// level bossLevel, by the player killer acts for.
	RecordRaidKill(killer *player.Character, bossID int32, bossLevel int)
}
