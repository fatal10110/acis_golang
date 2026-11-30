package request

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
)

// trader is an access level that may trade; forbidden is one that may not.
var (
	trader    = admin.AccessLevel{AllowTransaction: true}
	forbidden = admin.AccessLevel{AllowTransaction: false}
)

// TestBookRefusesForbiddenRights pins that every trade mutator refuses an
// access level without the transaction right first and changes nothing: a
// refused request records nothing, a refused answer leaves the request
// pending, a refused add offers nothing and a refused confirm leaves the
// session open and unconfirmed.
func TestBookRefusesForbiddenRights(t *testing.T) {
	book := NewBook(time.Now)
	if res := book.Request(1, 2, forbidden); res.Status != RequestNotAuthorized {
		t.Fatalf("forbidden Request status = %v, want not authorized", res.Status)
	}
	if book.HoldsRequest(2) || book.ProcessingTransaction(1) {
		t.Fatal("forbidden Request recorded a request")
	}
	if res := book.RequestUnless(1, 2, true, forbidden); res.Status != RequestNotAuthorized {
		t.Fatalf("forbidden RequestUnless status = %v, want not authorized before the outside refusal", res.Status)
	}

	if res := book.Request(1, 2, trader); res.Status != RequestStarted {
		t.Fatalf("Request status = %v, want started", res.Status)
	}
	if res := book.Answer(2, true, forbidden); res.Status != AnswerNotAuthorized {
		t.Fatalf("forbidden Answer status = %v, want not authorized", res.Status)
	}
	if res := book.Answer(2, true, trader); res.Status != AnswerAccepted {
		t.Fatalf("Answer after a forbidden one status = %v, want accepted: the request stays pending", res.Status)
	}

	if res := book.AddItem(1, nil, nil, 1000, 1, forbidden); res.Status != AddNotAuthorized {
		t.Fatalf("forbidden AddItem status = %v, want not authorized", res.Status)
	}
	if res := book.Confirm(1, forbidden); res.Status != DoneNotAuthorized {
		t.Fatalf("forbidden Confirm status = %v, want not authorized", res.Status)
	}
	s, ok := book.Session(1)
	if !ok {
		t.Fatal("forbidden Confirm closed the session")
	}
	if s.FirstConfirmed || len(s.Offer(1).Items) != 0 {
		t.Fatalf("session after forbidden add and confirm = %+v, want nothing offered or confirmed", s)
	}
}
