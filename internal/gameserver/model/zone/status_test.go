package zone

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"

// A player character reads its zones from its flag ledger.
var _ player.ZoneStatus = (*Flags)(nil)
