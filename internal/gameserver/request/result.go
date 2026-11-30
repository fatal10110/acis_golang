package request

// RequestStatus describes the outcome of creating a direct-trade request.
type RequestStatus uint8

const (
	// RequestStarted means the target now has a pending request.
	RequestStarted RequestStatus = iota
	// RequestRequesterBusy means the requester already has a pending or active trade.
	RequestRequesterBusy
	// RequestTargetBusy means the target already has a pending or active trade.
	RequestTargetBusy
	// RequestRefused means neither side was busy but a check outside the
	// book refused the request (RequestUnless); nothing was recorded.
	RequestRefused
	// RequestNotAuthorized means the requester's access level forbids
	// trading; nothing was recorded.
	RequestNotAuthorized
)

// RequestResult is returned after a direct-trade request attempt.
type RequestResult struct {
	Status RequestStatus
}

// AnswerStatus describes the outcome of answering a direct-trade request.
type AnswerStatus uint8

const (
	// AnswerMissing means no live request was found for the target: none was
	// made, or the one made has expired.
	AnswerMissing AnswerStatus = iota
	// AnswerDenied means the target refused a live request.
	AnswerDenied
	// AnswerAccepted means an active trade session was created.
	AnswerAccepted
	// AnswerNotAuthorized means the answering target's access level forbids
	// trading; the request stays pending, as if no answer came.
	AnswerNotAuthorized
)

// AnswerResult is returned after a direct-trade answer.
type AnswerResult struct {
	Status      AnswerStatus
	RequesterID int32
	TargetID    int32
	// RequesterLeft reports that the requester left the world after asking:
	// a login now holding RequesterID never asked and must hear nothing of
	// the answer.
	RequesterLeft bool
}

// AddStatus describes the outcome of adding an item to an active offer.
type AddStatus uint8

const (
	// AddAccepted means the item was added to the player's offer.
	AddAccepted AddStatus = iota
	// AddNoSession means the player has no mutable active session.
	AddNoSession
	// AddSelfConfirmed means the player already confirmed the trade.
	AddSelfConfirmed
	// AddPartnerConfirmed means the partner already confirmed the trade.
	AddPartnerConfirmed
	// AddInvalidItem means the player may not move the requested item at
	// all: it is missing, not the player's, worn or bound where it is.
	AddInvalidItem
	// AddNotOffered means the player may move the item but not offer it as
	// asked: a non-positive count or more than held, more than one of an
	// item that does not stack, or an item that cannot change hands. The
	// add is dropped without an answer.
	AddNotOffered
	// AddNotAuthorized means the player's access level forbids trading;
	// nothing was added.
	AddNotAuthorized
)

// AddResult is returned after adding an item to a direct-trade offer.
type AddResult struct {
	Status         AddStatus
	PartnerID      int32
	Item           ItemSnapshot
	AddedCount     int
	AvailableCount int
	Entries        []ItemUpdateEntry
}

// DoneStatus describes the outcome of confirming or completing a trade.
type DoneStatus uint8

const (
	// DoneNoSession means the player has no active session.
	DoneNoSession DoneStatus = iota
	// DoneAlreadyConfirmed means the player had already confirmed this session.
	DoneAlreadyConfirmed
	// DoneConfirmed means one side has confirmed and the other side must still answer.
	DoneConfirmed
	// DoneReady means both sides confirmed and the returned session is ready to commit.
	DoneReady
	// DonePartnerLeft means the partner left the world with the window
	// still open; nothing was confirmed.
	DonePartnerLeft
	// DoneNotAuthorized means the player's access level forbids trading;
	// nothing was confirmed and the session stays open.
	DoneNotAuthorized
)

// DoneResult is returned after a player confirms a trade.
type DoneResult struct {
	Status    DoneStatus
	PartnerID int32
	Session   Session
}

// CancelStatus describes whether an active session was canceled.
type CancelStatus uint8

const (
	// CancelMissing means no cancelable active session was found.
	CancelMissing CancelStatus = iota
	// CancelDone means a session was canceled.
	CancelDone
)

// CancelResult is returned after canceling an active session.
type CancelResult struct {
	Status  CancelStatus
	Session Session
}

// ReceiverStatus describes whether a receiver can accept an offer.
type ReceiverStatus uint8

const (
	// ReceiverOK means the receiver can accept the offer.
	ReceiverOK ReceiverStatus = iota
	// ReceiverWeightExceeded means the offer would exceed the receiver's weight limit.
	ReceiverWeightExceeded
	// ReceiverSlotsFull means the offer would exceed the receiver's slot limit.
	ReceiverSlotsFull
)

// SettlementStatus describes whether a ready direct-trade session was exchanged.
type SettlementStatus uint8

const (
	// SettlementOK means both offers were exchanged.
	SettlementOK SettlementStatus = iota
	// SettlementEmpty means neither participant offered an item.
	SettlementEmpty
	// SettlementInvalidItems means an offered item is no longer valid.
	SettlementInvalidItems
	// SettlementWeightExceeded means a receiver cannot carry the partner's offer.
	SettlementWeightExceeded
	// SettlementSlotsFull means a receiver lacks slots for the partner's offer.
	SettlementSlotsFull
	// SettlementCountOverflow means a receiver's stack would pass the item
	// count limit with the partner's offer added.
	SettlementCountOverflow
	// SettlementTransferFailed means an inventory mutation failed during exchange.
	SettlementTransferFailed
)

// SettlementResult is returned after committing a ready direct-trade session.
type SettlementResult struct {
	Status SettlementStatus
}
