package sql

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// recommendRefreshMemo is the server_memo variable naming the last daily
// refresh stored: the store's run and the day, separated by a space.
// server_memo names hold at most 20 characters.
const recommendRefreshMemo = "recommend_refresh"

// RecommendationStore reads and writes character_recommends rows and the
// characters table's rec_have and rec_left columns.
type RecommendationStore struct {
	db *sql.DB
	// run tells this store's refreshes from those of an earlier server run,
	// whose days were counted from the same start.
	run string
}

// NewRecommendationStore returns a RecommendationStore backed by db.
func NewRecommendationStore(db *sql.DB) *RecommendationStore {
	return &RecommendationStore{db: db, run: rand.Text()}
}

// ListRecommended returns the characters charID recommended since the last
// daily refresh.
func (s *RecommendationStore) ListRecommended(ctx context.Context, charID int32) ([]int32, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT target_id FROM character_recommends WHERE char_id = ?`, charID)
	if err != nil {
		return nil, fmt.Errorf("list recommendations of %d: %w", charID, err)
	}
	defer rows.Close()

	var out []int32
	for rows.Next() {
		var id int32
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("list recommendations of %d: %w", charID, err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list recommendations of %d: %w", charID, err)
	}
	return out, nil
}

// Counts returns the counters charID's row holds, and the last day whose
// refresh they include: 0 when no refresh was stored through s.
func (s *RecommendationStore) Counts(ctx context.Context, charID int32) (have, left, refreshedDay int, err error) {
	// One statement, so the counters and the day are of one moment.
	var memo string
	if err := s.db.QueryRowContext(ctx,
		`SELECT rec_have, rec_left, COALESCE((SELECT value FROM server_memo WHERE var = ?), '') FROM characters WHERE obj_Id = ?`,
		recommendRefreshMemo, charID).Scan(&have, &left, &memo); err != nil {
		return 0, 0, 0, fmt.Errorf("read recommendations of %d: %w", charID, err)
	}
	return have, left, s.refreshedDay(memo), nil
}

// refreshedDay returns the day memo names when s stored it, 0 otherwise.
func (s *RecommendationStore) refreshedDay(memo string) int {
	run, day, _ := strings.Cut(memo, " ")
	if run != s.run {
		return 0
	}
	n, err := strconv.Atoi(day)
	if err != nil {
		return 0
	}
	return n
}

// Give records that giverID recommended targetID and stores the giver's
// remaining count. Each write commits on its own and a failed record skips
// the count; a record stored already is left as it is, so giving again
// changes nothing. The target's count is raised separately by Receive.
func (s *RecommendationStore) Give(ctx context.Context, giverID, targetID int32, giverLeft int) error {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO character_recommends (char_id, target_id) VALUES (?, ?) ON DUPLICATE KEY UPDATE char_id = char_id`, giverID, targetID); err != nil {
		return fmt.Errorf("record recommendation of %d by %d: %w", targetID, giverID, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE characters SET rec_left = ? WHERE obj_Id = ?`, giverLeft, giverID); err != nil {
		return fmt.Errorf("save recommendations left of %d: %w", giverID, err)
	}
	return nil
}

// Receive raises targetID's stored count to have, what it held once it was
// recommended. The count only rises between two daily refreshes, so a higher
// one is kept: recommendations from several givers land correctly in
// whatever order their writes run, and one written again changes nothing.
func (s *RecommendationStore) Receive(ctx context.Context, targetID int32, have int) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE characters SET rec_have = GREATEST(rec_have, ?) WHERE obj_Id = ?`, have, targetID); err != nil {
		return fmt.Errorf("save recommendations of %d: %w", targetID, err)
	}
	return nil
}

// RefreshDaily applies the daily refresh of day to every stored character:
// the record of who recommended whom is emptied, and each row's counters are
// reset from its stored level as player.DailyRecommendations says. received
// is the counts held before the refresh that Receive has not stored, by
// character; each stands in for a lower stored one. Days count up from 1.
//
// The refresh is stored whole or, on an error, not at all, unless its commit
// landed unreported. It names its day in the same transaction, so running it
// again after either is safe: a day stored already is left as it is. It is
// run again here when the database rolls it back for a lock conflict.
func (s *RecommendationStore) RefreshDaily(ctx context.Context, day int, received map[int32]int) error {
	return retryLockConflict(ctx, func() error { return s.refreshDaily(ctx, day, received) })
}

func (s *RecommendationStore) refreshDaily(ctx context.Context, day int, received map[int32]int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("refresh recommendations: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// Locked, so an attempt given up on whose commit is still under way is
	// waited for rather than missed.
	var memo string
	if err := tx.QueryRowContext(ctx, `SELECT value FROM server_memo WHERE var = ? FOR UPDATE`, recommendRefreshMemo).Scan(&memo); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("refresh recommendations: read the day stored: %w", err)
	}
	if s.refreshedDay(memo) >= day {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM character_recommends`); err != nil {
		return fmt.Errorf("refresh recommendations: clear: %w", err)
	}
	refreshed, err := refreshedCounts(ctx, tx, received)
	if err != nil {
		return err
	}
	for c, ids := range refreshed {
		for chunk := range slices.Chunk(ids, refreshChunkSize) {
			args := make([]any, 0, len(chunk)+2)
			args = append(args, c.left, c.have)
			for _, id := range chunk {
				args = append(args, id)
			}
			if _, err := tx.ExecContext(ctx, `UPDATE characters SET rec_left = ?, rec_have = ? WHERE obj_Id IN (?`+strings.Repeat(",?", len(chunk)-1)+`)`, args...); err != nil {
				return fmt.Errorf("refresh recommendations: store %d left and %d held: %w", c.left, c.have, err)
			}
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO server_memo (var, value) VALUES (?, ?) ON DUPLICATE KEY UPDATE value = VALUES(value)`,
		recommendRefreshMemo, s.run+" "+strconv.Itoa(day)); err != nil {
		return fmt.Errorf("refresh recommendations: store the day: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("refresh recommendations: commit: %w", err)
	}
	return nil
}

// refreshChunkSize bounds the characters one statement of the refresh
// updates.
const refreshChunkSize = 1000

// recommendCounts are the counters a character has after a refresh.
type recommendCounts struct{ have, left int }

// refreshedCounts reads every character and returns them by the counters the
// refresh leaves them with. Most hold no recommendation, so few updates store
// them all, and a held refresh fits the short time a retry gets
// (persist.QueueWrite).
func refreshedCounts(ctx context.Context, tx *sql.Tx, received map[int32]int) (map[recommendCounts][]int32, error) {
	// The rows are locked as they are read: a character entering the world
	// writes its row at any time, and one written between a plain read and
	// the update after it would fail the whole refresh.
	rows, err := tx.QueryContext(ctx, `SELECT obj_Id, COALESCE(level, 0), rec_have FROM characters FOR UPDATE`)
	if err != nil {
		return nil, fmt.Errorf("refresh recommendations: list characters: %w", err)
	}
	defer rows.Close()
	out := make(map[recommendCounts][]int32)
	for rows.Next() {
		var id int32
		var level, have int
		if err := rows.Scan(&id, &level, &have); err != nil {
			return nil, fmt.Errorf("refresh recommendations: list characters: %w", err)
		}
		left, loss := player.DailyRecommendations(level)
		c := recommendCounts{have: max(max(have, received[id])-loss, 0), left: left}
		out[c] = append(out[c], id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("refresh recommendations: list characters: %w", err)
	}
	return out, nil
}
