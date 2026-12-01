package sql

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
)

// AccountAccessLevels returns the stored access levels of the characters
// on account, none when it has none.
func (s *CharacterStore) AccountAccessLevels(ctx context.Context, account string) ([]int, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT COALESCE(accesslevel,0) FROM characters WHERE account_name = ?", account)
	if err != nil {
		return nil, fmt.Errorf("access levels of account %q: %w", account, err)
	}
	defer rows.Close()
	var levels []int
	for rows.Next() {
		var level int
		if err := rows.Scan(&level); err != nil {
			return nil, fmt.Errorf("access levels of account %q: %w", account, err)
		}
		levels = append(levels, level)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("access levels of account %q: %w", account, err)
	}
	return levels, nil
}

// FindByName returns the character named name, matched case-insensitively.
// It reports false when no character has that name.
func (s *CharacterStore) FindByName(ctx context.Context, name string) (relation.Named, bool, error) {
	if name == "" {
		return relation.Named{}, false, nil
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT obj_Id, char_name, COALESCE(accesslevel,0) FROM characters WHERE char_name = ? ORDER BY obj_Id", name)
	if err != nil {
		return relation.Named{}, false, fmt.Errorf("find character %q: %w", name, err)
	}
	defer rows.Close()
	for rows.Next() {
		var ref relation.Named
		if err := rows.Scan(&ref.ID, &ref.Name, &ref.AccessLevel); err != nil {
			return relation.Named{}, false, fmt.Errorf("find character %q: %w", name, err)
		}
		// The collation folds more than case; only a case-only difference
		// names the same character.
		if strings.EqualFold(ref.Name, name) {
			return ref, true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return relation.Named{}, false, fmt.Errorf("find character %q: %w", name, err)
	}
	return relation.Named{}, false, nil
}

// namesBatch is the most ids one names query binds; a longer list is read
// in batches, each well under the server's placeholder limit (#5102).
const namesBatch = 1000

// Names returns the stored name of each of ids that names a character; an
// id with no characters row is absent from the map.
func (s *CharacterStore) Names(ctx context.Context, ids []int32) (map[int32]string, error) {
	out := make(map[int32]string, len(ids))
	for batch := range slices.Chunk(ids, namesBatch) {
		if err := s.names(ctx, batch, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// names adds the stored names of ids, at least one, to out.
func (s *CharacterStore) names(ctx context.Context, ids []int32, out map[int32]string) error {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	query := "SELECT obj_Id, char_name FROM characters WHERE obj_Id IN (?" + strings.Repeat(",?", len(ids)-1) + ")"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("character names: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id   int32
			name string
		)
		if err := rows.Scan(&id, &name); err != nil {
			return fmt.Errorf("character names: %w", err)
		}
		out[id] = name
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("character names: %w", err)
	}
	return nil
}
