package event

// CastleSeized reports the clan ClanID given a castle: its members see
// their clan header carry it and hear the siege victory music.
// FormerLeaderID leads the clan that lost the castle, 0 for none, and gets
// off the wyvern only a castle's lord rides.
type CastleSeized struct{ ClanID, FormerLeaderID int32 }

func (CastleSeized) event() {}
