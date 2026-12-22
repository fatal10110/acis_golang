package bbs

import (
	"context"
	"slices"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// refuseRows creates the trigger name, failing every row the database
// would take in event, and returns the call that drops it.
func refuseRows(t *testing.T, srv *gameservertest.Server, name, event, signal string) func() {
	t.Helper()
	if _, err := srv.DB.ExecContext(context.Background(), "CREATE TRIGGER "+name+" BEFORE "+event+" FOR EACH ROW SIGNAL "+signal); err != nil {
		t.Fatalf("create trigger %s: %v", name, err)
	}
	drop := func() {
		if _, err := srv.DB.ExecContext(context.Background(), "DROP TRIGGER IF EXISTS "+name); err != nil {
			t.Errorf("drop trigger %s: %v", name, err)
		}
	}
	t.Cleanup(drop)
	return drop
}

// outage is a failure the database may stop raising, so the write is held.
const outage = "SQLSTATE '45000'"

// TestFailedMailAndFavoriteWritesAreHeld pins #5734 for the mail and the
// favorites: a row the database fails is written again until it lands, and
// a mail opened before its row landed is stored opened.
func TestFailedMailAndFavoriteWritesAreHeld(t *testing.T) {
	p := bootPair(t, gameservertest.WithCommunityBoard(boardOn))
	p.enterAll(t)
	dropMail := refuseRows(t, p.srv, "held_bbs_mail", "INSERT ON bbs_mail", outage)
	dropFavorite := refuseRows(t, p.srv, "held_bbs_favorite", "INSERT ON bbs_favorite", outage)

	p.alice.Send(encodeWrite("Mail", "Send", "%postId%", "Bobby", "Held", "text"))
	drainFrames(t, p.alice)
	drainFrames(t, p.bobby)
	command(t, p.bobby, "_bbsmail;view;1")
	command(t, p.alice, "_bbsgetfav_add")
	if mail, favs := mailRows(t, p.srv), favoriteRows(t, p.srv); len(mail) != 0 || len(favs) != 0 {
		t.Fatalf("rows while the inserts fail = %+v and %q, want none", mail, favs)
	}
	if p.srv.HeldWrites() == 0 {
		t.Fatal("no write is held")
	}

	dropMail()
	dropFavorite()
	p.srv.RetryHeldWrites(t)
	inbox := mailRow{id: 1, receiver: p.bobbyID, sender: p.aliceID, location: "inbox", recipients: "Bobby", subject: "Held", message: "text"}
	sent := mailRow{id: 2, receiver: p.aliceID, sender: p.aliceID, location: "sentbox", recipients: "Bobby", subject: "Held", message: "text"}
	if got, want := mailRows(t, p.srv), []mailRow{inbox, sent}; !slices.Equal(got, want) {
		t.Fatalf("bbs_mail = %+v, want %+v", got, want)
	}
	if got := favoriteRows(t, p.srv); len(got) != 1 {
		t.Fatalf("bbs_favorite = %q, want the added favorite", got)
	}
	if n := p.srv.HeldWrites(); n != 0 {
		t.Fatalf("held writes after the retry = %d, want 0", n)
	}
}

// TestFailedForumWritesAreHeld pins #5734 for the forums: a topic whose
// post failed is stored once with its post, and a topic opened in a forum
// whose own row failed lands after it.
func TestFailedForumWritesAreHeld(t *testing.T) {
	p := bootPair(t, gameservertest.WithCommunityBoard(boardOn))
	p.enterAll(t)
	command(t, p.alice, "_bbsmemo")

	dropPost := refuseRows(t, p.srv, "held_bbs_post", "INSERT ON bbs_post", outage)
	write(t, p.alice, "Topic", "crea", "1", "ignored", "first text", "First")
	if got, want := topicPostRows(t, p.srv, 1), []string{"1|First|Alice|<none>"}; !slices.Equal(got, want) {
		t.Fatalf("topics while the post fails = %q, want %q", got, want)
	}
	dropForum := refuseRows(t, p.srv, "held_bbs_forum", "INSERT ON bbs_forum", outage)
	command(t, p.bobby, "_bbsmemo")
	write(t, p.bobby, "Topic", "crea", "2", "ignored", "second text", "Second")
	if got := topicPostRows(t, p.srv, 2); len(got) != 0 {
		t.Fatalf("topics of a forum not stored yet = %q, want none", got)
	}

	dropPost()
	dropForum()
	p.srv.RetryHeldWrites(t)
	for forum, want := range map[int]string{1: "1|First|Alice|first text", 2: "1|Second|Bobby|second text"} {
		if got := topicPostRows(t, p.srv, forum); !slices.Equal(got, []string{want}) {
			t.Fatalf("topics of forum %d = %q, want %q", forum, got, want)
		}
	}
	if got := forumRows(t, p.srv); len(got) != 2 || got[1] != (forumRow{2, "MEMO", "ALL", p.bobbyID}) {
		t.Fatalf("bbs_forum = %+v, want both memo forums", got)
	}
	if n := p.srv.HeldWrites(); n != 0 {
		t.Fatalf("held writes after the retry = %d, want 0", n)
	}
}

// TestRefusedBoardRowsHoldNothing pins that a row no retry can store, its
// key taken or its data refused, is given up: nothing is held behind it and
// the stored row stays.
func TestRefusedBoardRowsHoldNothing(t *testing.T) {
	p := bootPair(t, gameservertest.WithCommunityBoard(boardOn))
	p.enterAll(t)
	for _, q := range []string{
		"INSERT INTO bbs_favorite (id, player_id, title, bypass, date) VALUES (1, 999, 'Theirs', '_bbsmail', '2026-01-06 08:00:00')",
		"INSERT INTO bbs_forum (id, type, access, owner_id) VALUES (1, 'MEMO', 'ALL', 999)",
		"INSERT INTO bbs_mail (id, receiver_id, sender_id, location, recipients, subject, message, sent_date) VALUES (1, 999, 999, 'inbox', '', '', '', '2026-01-06 08:00:00')",
	} {
		if _, err := p.srv.DB.ExecContext(context.Background(), q); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	refuseRows(t, p.srv, "refused_bbs_post", "INSERT ON bbs_post", "SQLSTATE '22001' SET MYSQL_ERRNO = 1406")

	command(t, p.alice, "_bbsgetfav_add")
	p.alice.Send(encodeWrite("Mail", "Send", "%postId%", "Bobby", "Taken", "text"))
	drainFrames(t, p.alice)
	drainFrames(t, p.bobby)
	command(t, p.alice, "_bbsmemo")
	// The forum's id is the taken one, so the topic goes in under it.
	write(t, p.alice, "Topic", "crea", strconv.Itoa(1), "ignored", "text", "First")

	if got := favoriteRows(t, p.srv); len(got) != 1 || got[0][:6] != "1|999|" {
		t.Fatalf("bbs_favorite = %q, want the stored row alone", got)
	}
	if got := mailRows(t, p.srv); len(got) != 2 || got[0].receiver != 999 {
		t.Fatalf("bbs_mail = %+v, want the stored row and the sent copy", got)
	}
	if got := forumRows(t, p.srv); len(got) != 1 || got[0] != (forumRow{1, "MEMO", "ALL", 999}) {
		t.Fatalf("bbs_forum = %+v, want the stored row alone", got)
	}
	if n := p.srv.HeldWrites(); n != 0 {
		t.Fatalf("held writes = %d, want 0", n)
	}
}
