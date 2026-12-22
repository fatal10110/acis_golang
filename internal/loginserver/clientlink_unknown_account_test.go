package loginserver

import (
	"bytes"
	"net"
	"sync"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/fatal10110/acis_golang/internal/loginserver/model"
	"github.com/fatal10110/acis_golang/shared/login/serverpackets"
)

// passwordChecks records the stored hashes a ClientLink checks passwords
// against.
type passwordChecks struct {
	mu     sync.Mutex
	hashes []string
}

func (p *passwordChecks) record(l *ClientLink) {
	check := l.checkPassword
	l.checkPassword = func(hash, password string) (bool, error) {
		p.mu.Lock()
		p.hashes = append(p.hashes, hash)
		p.mu.Unlock()
		return check(hash, password)
	}
}

func (p *passwordChecks) take() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	hashes := p.hashes
	p.hashes = nil
	return hashes
}

// With auto-creation off, an unknown account and a wrong password are one
// answer: the same reply bytes, one password check each at the same bcrypt
// cost, and the same count toward the IP ban.
func TestClientLinkUnknownAccountAnswersAsWrongPassword(t *testing.T) {
	stored := mustHashPassword(t, "s3cret")
	accounts := newFakeAccountStore(model.NewAccount("player1", stored, 0, 1))
	checks := &passwordChecks{}
	addr, l, _, _, bans := newTestClientLink(t, accounts, false, checks.record)
	ip := net.ParseIP("127.0.0.1")

	attempt := func(login string) []byte {
		t.Helper()
		c := dialLoginClient(t, addr)
		c.gameGuard()
		c.send(encodeRequestAuthLogin(&l.loginKeyPair().Private.PublicKey, login, "wrong"))
		reply := c.read()
		c.expectClosed()
		return reply
	}

	wrong := attempt("player1")
	if got := loginFailReason(t, wrong); wrong[0] != serverpackets.OpcodeLoginFail || got != serverpackets.LoginFailPasswordWrong {
		t.Fatalf("wrong password reply = %#x, want LoginFail REASON_PASS_WRONG", wrong)
	}
	if got := checks.take(); len(got) != 1 || got[0] != stored {
		t.Fatalf("wrong password checked %q, want the stored hash once", got)
	}

	unknown := attempt("ghost")
	if !bytes.Equal(unknown, wrong) {
		t.Fatalf("unknown account reply = %#x, want %#x", unknown, wrong)
	}
	got := checks.take()
	if len(got) != 1 || got[0] != l.decoyHash {
		t.Fatalf("unknown account checked %q, want the decoy hash once", got)
	}
	gotCost, gotErr := bcrypt.Cost([]byte(got[0]))
	wantCost, wantErr := bcrypt.Cost([]byte(stored))
	if gotErr != nil || wantErr != nil || gotCost != wantCost {
		t.Fatalf("decoy cost = %d (%v), want the stored hash's %d (%v)", gotCost, gotErr, wantCost, wantErr)
	}
	if n := failedAttemptsFor(l, ip.String(), "ghost"); n != 1 {
		t.Fatalf("failures counted for the unknown account = %d, want 1", n)
	}

	for i := 3; i <= DefaultLoginTryBeforeBan; i++ {
		if bans.IsBanned(ip) {
			t.Fatalf("IP banned before failure %d", i)
		}
		attempt("ghost")
	}
	if !bans.IsBanned(ip) {
		t.Fatal("unknown accounts and wrong passwords did not add up to an IP ban")
	}
	if n := accounts.creations(); n != 0 {
		t.Fatalf("CreateAccount called %d times with auto-creation off", n)
	}
}

// The production decoy is a usable hash at the cost accounts are hashed at,
// so checking it costs what checking a stored password does.
func TestNewClientLinkDecoyHashAtPasswordCost(t *testing.T) {
	l := newBareClientLink(nil)
	hashed, err := l.hashPassword("s3cret")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	want, err := bcrypt.Cost([]byte(hashed))
	if err != nil {
		t.Fatalf("cost of a new hash: %v", err)
	}
	got, err := bcrypt.Cost([]byte(l.decoyHash))
	if err != nil {
		t.Fatalf("cost of the decoy hash: %v", err)
	}
	if got != want {
		t.Fatalf("decoy cost = %d, want %d", got, want)
	}
	for _, password := range []string{"", "s3cret"} {
		if match, err := l.checkPassword(l.decoyHash, password); err != nil || match {
			t.Fatalf("checkPassword(decoy, %q) = %v, %v; want a plain mismatch", password, match, err)
		}
	}
}
