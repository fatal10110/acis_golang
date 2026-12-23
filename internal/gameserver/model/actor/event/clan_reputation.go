package event

// ClanReputationChanged reports that a clan's reputation score moved: its
// online members are to be shown the new score. The clan service emits it
// once per change, after the change is applied.
type ClanReputationChanged struct {
	ClanID int32
	// Score is the new score. Crossed is +1 when it rose above 0, -1 when it
	// fell to 0 or below, else 0.
	Score, Crossed int
	// ActorID names the member whose own action moved the score, or 0 when no
	// member's did.
	ActorID int32
	// ActorLeft reports that the same action took ActorID off the roster; it
	// is shown the change all the same.
	ActorLeft bool
	// ActorDied reports that the score is the price of ActorID's death.
	ActorDied bool
}

func (ClanReputationChanged) event() {}
