package app

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/announcement"
	"github.com/fatal10110/acis_golang/internal/gameserver/bbs"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// social provides the players' relations: friends and blocks, petitions,
// couples, the community board, the announcements and the scheme buffer.
// Beside the shared stores, each composition root provides the
// announcements file and the buffs the scheme buffer offers.
var social = fx.Provide(
	NewRelations,
	NewPetitions,
	NewWedding,
	NewCommunityBoard,
	NewAnnouncements,
	NewSchemeBuffer,
)

// NewRelations loads the friend and block lists, writing each change on
// the persistence lanes as it is made (#4706). It takes the id source only
// to run after it: the allocator's boot cleanup drops the relation rows of
// characters that no longer exist.
func NewRelations(ctx BootContext, store *gamesql.RelationStore, _ ObjectIDs, worker *persist.Worker, log zerolog.Logger) (*relation.Manager, error) {
	rows, err := store.Load(ctx)
	if err != nil {
		return nil, err
	}
	log.Info().Int("relations", len(rows)).Msg("character relations loaded")
	return relation.NewManager(rows, relation.WithStore(store, worker, log)), nil
}

// NewPetitions loads the petitions and the names of their petitioners and
// responders, writing each changed petition on the persistence lanes as it
// changes (#4706). It takes the id source to number new petitions; the
// allocator's boot cleanup has dropped the petitions of characters that no
// longer exist. A row it cannot read stops boot, so that the shutdown save
// cannot replace petitions it never read (parity exception, #5072).
func NewPetitions(ctx BootContext, store *gamesql.PetitionStore, ids ObjectIDs, characters *gamesql.CharacterStore, gameplay GameplayConfig, worker *persist.Worker, log zerolog.Logger) (*petition.Manager, error) {
	records, err := store.Load(ctx)
	if err != nil {
		return nil, err
	}
	names, err := characters.Names(ctx, petition.People(records))
	if err != nil {
		return nil, err
	}
	log.Info().Int("petitions", len(records)).Msg("petitions loaded")
	return petition.NewManager(gameplay.Petition, ids, time.Now, records, names, petition.WithStore(store, worker, log)), nil
}

// NewWedding loads the couples stored in mods_wedding, numbering new ones
// from the id source, whose boot scan already counts the stored couple ids
// as used, and writing each couple on the persistence lanes as it is made
// or dissolved (#4706). A load that fails stops boot, so that the shutdown
// save cannot replace couples it never read.
func NewWedding(ctx BootContext, cfg SocialConfig, store *gamesql.CoupleStore, ids ObjectIDs, worker *persist.Worker, clocks Clocks, log zerolog.Logger) (*wedding.Manager, error) {
	couples, err := store.Load(ctx)
	if err != nil {
		return nil, err
	}
	log.Info().Int("count", len(couples)).Msg("wedding: loaded couples")
	return wedding.NewManager(cfg.Wedding, ids, couples, clocks.Wedding, wedding.WithStore(store, worker, log)), nil
}

// CommunityBoard is the community board's settings and, while the board is
// on, its mail, forums and favorites; ShowServerNews is the server news
// page shown at login.
type CommunityBoard struct {
	Config         bbs.Config
	Mailbox        *bbs.Mailbox
	Forums         *bbs.Forums
	Favorites      *bbs.Favorites
	ShowServerNews bool
}

// NewCommunityBoard returns the board and, when it is on, restores every
// stored mail, forum and favorite, after the id factory has dropped the
// rows of characters and clans that no longer exist, then gives every clan
// at level 2 or more its clan forums. Board writes go through the
// persistence worker.
func NewCommunityBoard(restorer Restorer, cfg SocialConfig, db *sql.DB, _ ObjectIDs, clans *clan.Service, worker *persist.Worker, log zerolog.Logger) (CommunityBoard, error) {
	board := CommunityBoard{Config: cfg.Board, ShowServerNews: cfg.ShowServerNews}
	if !cfg.Board.Enabled {
		// A disabled board keeps nothing: its forums and favorites hold no
		// store and restore no rows.
		board.Forums = bbs.NewForums(nil, nil, log)
		board.Favorites = bbs.NewFavorites(nil, nil, log)
		return board, nil
	}
	mailStore := gamesql.NewMailStore(db)
	forumStore := gamesql.NewForumStore(db)
	favoriteStore := gamesql.NewFavoriteStore(db)
	board.Mailbox = bbs.NewMailbox(mailStore, worker, log)
	board.Forums = bbs.NewForums(forumStore, worker, log)
	board.Favorites = bbs.NewFavorites(favoriteStore, worker, log)
	err := restorer.Restore(func(ctx context.Context) error {
		mails, skipped, err := mailStore.Load(ctx)
		if err != nil {
			return fmt.Errorf("restore mail: %w", err)
		}
		if skipped > 0 {
			log.Warn().Int("skipped", skipped).Msg("mail rows with an unknown folder or no send date skipped")
		}
		log.Info().Int("mails", len(mails)).Msg("mail loaded")
		board.Mailbox.Restore(mails)
		if err := restoreForums(ctx, forumStore, board.Forums, clans, log); err != nil {
			return err
		}
		favs, err := favoriteStore.Load(ctx)
		if err != nil {
			return fmt.Errorf("restore favorites: %w", err)
		}
		board.Favorites.Restore(favs)
		return nil
	})
	if err != nil {
		return CommunityBoard{}, err
	}
	return board, nil
}

// restoreForums loads the stored forums, then gives each clan at level 2
// or more, in ascending id order, the clan forums it lacks.
func restoreForums(ctx context.Context, store *gamesql.ForumStore, forums *bbs.Forums, clans *clan.Service, log zerolog.Logger) error {
	forumRows, topics, posts, err := store.Load(ctx)
	if err != nil {
		return fmt.Errorf("restore forums: %w", err)
	}
	if n, stopped := forums.Restore(forumRows, topics, posts); stopped {
		log.Error().Int("forums", n).Msg("forums: loading stopped at a row that does not read or belongs to no loaded forum or topic")
	} else {
		log.Info().Int("forums", n).Msg("forums loaded")
	}
	all := clans.Table().Clans()
	slices.SortFunc(all, func(a, b *clan.Clan) int { return cmp.Compare(a.ID(), b.ID()) })
	for _, cl := range all {
		forums.EnsureClanForums(cl.ID(), cl.Level())
	}
	return nil
}

// NewAnnouncements returns the server announcements, kept in file,
// scheduled on a queue of queues and delivered to every player in state.
func NewAnnouncements(file gamexml.AnnouncementFile, queues Executor, state *world.State, log zerolog.Logger) *announcement.Registry {
	return announcement.NewRegistry(file, network.NewAnnouncer(state), log, queues.NewQueue("announcements"))
}

// NewSchemeBuffer returns the scheme buffer offering buffs, writing each
// player's schemes on that player's persistence lane as they change
// (#4699). Each composition root restores the stored schemes before any
// character can log in.
func NewSchemeBuffer(cfg SocialConfig, data *Data, buffs *skill.BufferTable, db *sql.DB, worker *persist.Worker, log zerolog.Logger) *schemebuffer.Manager {
	return schemebuffer.New(cfg.SchemeBuffer, buffs, data.Skills, schemebuffer.WithStore(gamesql.NewBufferSchemeStore(db), worker, log))
}
