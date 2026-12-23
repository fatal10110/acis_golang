package sql

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/bbs"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
)

// TestHeldInsertsRunAgain runs each board and clan hall insert a second
// time, as a write that landed unreported is: the rows stay as the first run
// left them. An insert whose table has a key reports the row refused, which
// its caller gives up on.
func TestHeldInsertsRunAgain(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	mail, forums, favorites, halls := NewMailStore(db), NewForumStore(db), NewFavoriteStore(db), NewClanHallStore(db)
	now := time.Date(2026, 3, 4, 5, 6, 7, 0, time.Local)
	topic := bbs.Topic{ID: 1, ForumID: 7001, Name: "Topic", Date: now.UnixMilli(), OwnerName: "Alice", OwnerID: 7}
	post := bbs.Post{OwnerName: "Alice", OwnerID: 7, Date: now.UnixMilli(), TopicID: 1, ForumID: 7001, Text: "text"}

	for _, tc := range []struct {
		name    string
		run     func() error
		refused error
		count   string
	}{
		{"mail", func() error {
			return mail.InsertMail(ctx, bbs.Mail{ID: 7001, ReceiverID: 7, SenderID: 8, Folder: bbs.Inbox, Subject: "s", Message: "m", Sent: now, Unread: true})
		}, bbs.ErrRowRefused, "SELECT COUNT(*) FROM bbs_mail WHERE id = 7001"},
		{"forum", func() error {
			return forums.InsertForum(ctx, bbs.Forum{ID: 7001, Type: bbs.ForumMemo, Access: bbs.AccessAll, OwnerID: 7})
		}, bbs.ErrRowRefused, "SELECT COUNT(*) FROM bbs_forum WHERE id = 7001"},
		{
			"topic", func() error { return forums.InsertTopic(ctx, topic, post) }, nil,
			"SELECT (SELECT COUNT(*) FROM bbs_topic WHERE forum_id = 7001) * (SELECT COUNT(*) FROM bbs_post WHERE forum_id = 7001)",
		},
		{"favorite", func() error {
			return favorites.InsertFavorite(ctx, bbs.Favorite{ID: 7001, PlayerID: 7, Title: "t", Bypass: "_bbshome", Date: now})
		}, bbs.ErrRowRefused, "SELECT COUNT(*) FROM bbs_favorite WHERE id = 7001"},
		{
			"rainbow decree", func() error { return halls.AddRainbowDecree(ctx, clanhall.DecreeRow{ClanID: 7001, Count: 3}) },
			clanhall.ErrRowRefused, "SELECT COUNT(*) FROM rainbowsprings_attacker_list WHERE clanId = 7001",
		},
		{"flag war clan", func() error {
			return halls.InsertFlagWarClan(ctx, clanhall.FlagWarClanRow{HallID: 35, Flag: 7001, ClanID: 7001})
		}, clanhall.ErrRowRefused, "SELECT COUNT(*) FROM clanhall_flagwar_attackers WHERE flag = 7001"},
		{"flag war member", func() error {
			return halls.InsertFlagWarMember(ctx, clanhall.FlagWarMemberRow{HallID: 35, ClanID: 7001, ObjectID: 7})
		}, nil, "SELECT COUNT(*) FROM clanhall_flagwar_members WHERE clan_id = 7001"},
		{"flag war owner npc", func() error {
			return halls.InsertFlagWarOwnerNPC(ctx, clanhall.FlagWarOwnerNPCRow{HallID: 63, NPCID: 35429, ClanID: 7001})
		}, clanhall.ErrRowRefused, "SELECT COUNT(*) FROM clanhall_flagwar_owner_npcs WHERE clanhall_id = 63"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); err != nil {
				t.Fatalf("first run: %v", err)
			}
			err := tc.run()
			if tc.refused == nil && err != nil || tc.refused != nil && !errors.Is(err, tc.refused) {
				t.Fatalf("second run = %v, want %v", err, tc.refused)
			}
			var n int
			if err := db.QueryRowContext(ctx, tc.count).Scan(&n); err != nil {
				t.Fatalf("count: %v", err)
			}
			if n != 1 {
				t.Fatalf("rows after the second run = %d, want 1", n)
			}
		})
	}
}

// TestRefusedHallRowsAreReported: a hall's sale, row and bid whose data the
// columns refuse are reported refused, which their caller gives up on.
func TestRefusedHallRowsAreReported(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	halls := NewClanHallStore(db)
	if _, err := db.ExecContext(ctx, "INSERT IGNORE INTO clanhall (id) VALUES (22)"); err != nil {
		t.Fatalf("seed hall: %v", err)
	}
	for name, run := range map[string]func() error{
		"sale": func() error { return halls.UpdateSale(ctx, 22, clanhall.Seller{Bid: -5}, 1) },
		"hall": func() error { return halls.UpdateHall(ctx, clanhall.HallRow{ID: 22, SellerBid: -5}) },
		"bid":  func() error { return halls.SaveBid(ctx, clanhall.BidRow{HallID: 22, ClanID: 7001, Bid: -5}) },
	} {
		if err := run(); !errors.Is(err, clanhall.ErrRowRefused) {
			t.Errorf("%s = %v, want %v", name, err, clanhall.ErrRowRefused)
		}
	}
}

// TestConcurrentTopicInsertsAllLand: topics four lanes insert at once are all
// stored, none deadlocking against another's not-stored-yet check. InsertTopic
// runs nothing again, so one deadlock fails the test.
func TestConcurrentTopicInsertsAllLand(t *testing.T) {
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	forums := NewForumStore(db)
	const lanes, each = 4, 150
	var wg sync.WaitGroup
	for lane := range lanes {
		wg.Go(func() {
			forumID := int32(7100 + lane)
			for i := range each {
				id := int32(i + 1)
				topic := bbs.Topic{ID: id, ForumID: forumID, Name: "Topic", Date: int64(id), OwnerName: "Alice", OwnerID: 7}
				post := bbs.Post{OwnerName: "Alice", OwnerID: 7, Date: int64(id), TopicID: id, ForumID: forumID, Text: "text"}
				if err := forums.InsertTopic(ctx, topic, post); err != nil {
					t.Errorf("forum %d topic %d: %v", forumID, id, err)
					return
				}
			}
		})
	}
	wg.Wait()
	for _, table := range []string{"bbs_topic", "bbs_post"} {
		var n int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE forum_id BETWEEN 7100 AND 7103").Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if n != lanes*each {
			t.Fatalf("%s rows stored = %d, want %d", table, n, lanes*each)
		}
	}
}

// TestTopicInsertWaitEndsWithContext: an insert waiting behind another one
// gives up with its context and stores nothing.
func TestTopicInsertWaitEndsWithContext(t *testing.T) {
	db := sqltest.SharedDB(t)
	forums := NewForumStore(db)
	forums.insertTurn <- struct{}{} // another insert is running
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	topic := bbs.Topic{ID: 1, ForumID: 7201, Name: "Topic", Date: 1, OwnerName: "Alice", OwnerID: 7}
	post := bbs.Post{OwnerName: "Alice", OwnerID: 7, Date: 1, TopicID: 1, ForumID: 7201, Text: "text"}
	if err := forums.InsertTopic(ctx, topic, post); !errors.Is(err, context.Canceled) {
		t.Fatalf("insert = %v, want %v", err, context.Canceled)
	}
	var n int
	if err := db.QueryRowContext(context.Background(), "SELECT (SELECT COUNT(*) FROM bbs_topic WHERE forum_id = 7201) + (SELECT COUNT(*) FROM bbs_post WHERE forum_id = 7201)").Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Fatalf("rows stored = %d, want 0", n)
	}
}
