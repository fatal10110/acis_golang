package admin

import (
	"context"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestHeldBookmarksLandInOrder pins #5734 for //bk and //delbk: a bookmark
// saved, and one saved and deleted, while the database refuses the rows are
// answered as ever, kept, and land in the order they were made.
func TestHeldBookmarksLandInOrder(t *testing.T) {
	t.Parallel()
	srv, gmID := bootAdmin(t, adminLevel, gameservertest.WithHTMLPages(shippedAdminPages(t, "bk.htm")))
	gm := srv.Client
	enterWorld(t, gm)
	if _, err := srv.DB.ExecContext(context.Background(), "INSERT INTO bookmarks (name, obj_Id, x, y, z) VALUES ('Old', ?, 1, 2, 3)", gmID); err != nil {
		t.Fatal(err)
	}

	allow := srv.RefuseWrites(t, "bookmarks", "INSERT", "UPDATE", "DELETE")
	for _, cmd := range []string{"bk Home", "bk Gone", "delbk Gone", "delbk Old"} {
		if frames := exchange(t, gm, encodeBuildCmd(cmd)); len(frames) != 1 {
			t.Fatalf("//%s answered %d frames, want its page", cmd, len(frames))
		}
	}
	srv.RequireHeld(t, 4)
	if got := bookmarkNames(t, srv, gmID); !slices.Equal(got, []string{"Old 1 2 3"}) {
		t.Fatalf("bookmarks rows while refused = %q, want Old alone", got)
	}

	allow()
	srv.RetryHeldWrites(t)
	srv.RequireHeld(t, 0)
	if got := bookmarkNames(t, srv, gmID); !slices.Equal(got, []string{"Home 10 20 30"}) {
		t.Fatalf("bookmarks rows after the retry = %q, want Home alone", got)
	}
}

// TestUnstorableBookmarkIsNotHeld: a bookmark whose name the column cannot
// take is listed for the session but not held, so the game master's later
// writes land.
func TestUnstorableBookmarkIsNotHeld(t *testing.T) {
	t.Parallel()
	srv, gmID := bootAdmin(t, adminLevel, gameservertest.WithHTMLPages(shippedAdminPages(t, "bk.htm")))
	gm := srv.Client
	enterWorld(t, gm)
	if _, err := srv.DB.ExecContext(context.Background(), "ALTER TABLE bookmarks CONVERT TO CHARACTER SET latin1"); err != nil {
		t.Fatal(err)
	}
	exchange(t, gm, encodeBuildCmd("bk \U0001F5E1"))
	exchange(t, gm, encodeBuildCmd("bk Home"))
	srv.RequireHeld(t, 0)
	if got := bookmarkNames(t, srv, gmID); !slices.Equal(got, []string{"Home 10 20 30"}) {
		t.Fatalf("bookmarks rows = %q, want Home alone", got)
	}
}
