// Package playerinfo defines the model-owned value snapshots of a player
// that the player-describing packets serialize. Each snapshot is read from
// the live character once, when the packet is built, so a frame never holds
// the character and never mixes values read at different times.
package playerinfo

// Body is the visible state UserInfo and CharInfo share: what any client
// draws for the player.
type Body struct {
	ObjectID int32
	Name     string
	Title    string

	X, Y, Z int
	Heading int

	Race           int
	Sex            int
	VisibleClassID int
	ClassID        int

	Face, HairStyle, HairColor int

	ClanID      int32
	PledgeClass int

	PvPFlag int

	MAtkSpd, PAtkSpd         int
	RunSpd, WalkSpd, SwimSpd int
	Flying                   bool
	Running                  bool
	// MoveMultiplier and AtkSpdMultiplier scale the client's movement and
	// attack animation speed.
	MoveMultiplier   float32
	AtkSpdMultiplier float32
	CollisionRadius  float64
	CollisionHeight  float64

	MountType   int32
	OperateType int32
	CubicIDs    []int
	PartyRoom   int32

	AbnormalEffect int

	RecommendationsLeft int
	RecommendationsHave int

	MaxCP, CurrentCP float64

	DuelTeam int
	Noble    bool
	Hero     bool

	Fishing             bool
	BaitX, BaitY, BaitZ int

	NameColor, TitleColor int32
	CursedWeaponStage     int32
}

// Char is CharInfo's player: the Body other players see plus the state
// only their view carries.
type Char struct {
	Body
	BoatObjectID int32
	Karma        int
	Standing     bool
	InCombat     bool
	AlikeDead    bool
}

// User is the player's own status as UserInfo and the game master's
// character view show it.
type User struct {
	Body

	STR, DEX, CON, INT, WIT, MEN int

	MaxHP, CurrentHP float64
	MaxMP, CurrentMP float64

	Level    int
	Exp      int64
	SP       int
	Karma    int
	PKKills  int
	PvPKills int

	CurrentWeight int
	WeightLimit   int

	PAtk, PDef, MAtk, MDef float64
	Evasion, Accuracy      int
	CriticalRate           float64

	// Morphed reports an NPC form is active; MorphName is that form's name.
	Morphed   bool
	MorphName string

	SiegeAttacker bool
	SiegeDefender bool

	// CanCrystallize reports the player holds the crystallize skill.
	CanCrystallize bool
	Invisible      bool
	MountNPCID     int32
	InventoryLimit int
}

// Morph is a polymorphed player drawn as its NPC form.
type Morph struct {
	ObjectID int32
	X, Y, Z  int
	Heading  int

	MAtkSpd, PAtkSpd         int
	RunSpd, WalkSpd, SwimSpd int
	MoveMultiplier           float32
	AtkSpdMultiplier         float32

	Running, InCombat, AlikeDead bool
	AbnormalEffect               int
	MoveType                     int

	// The form's npc id, hands and collision size.
	NPCID               int32
	RightHand, LeftHand int32
	CollisionRadius     float64
	CollisionHeight     float64
}

// Selected is the character the selection screen enters the world with.
type Selected struct {
	ObjectID int32
	Name     string
	Title    string
	ClanID   int32

	Sex     int
	Race    int
	ClassID int

	X, Y, Z              int
	CurrentHP, CurrentMP float64

	Level   int
	Exp     int64
	SP      int
	Karma   int
	PKKills int

	STR, DEX, CON, INT, WIT, MEN int
}

// StorageLimits is the slot capacity of each of a player's storages.
type StorageLimits struct {
	Inventory    int
	Warehouse    int
	Freight      int
	PrivateSell  int
	PrivateBuy   int
	DwarfRecipe  int
	CommonRecipe int
}
