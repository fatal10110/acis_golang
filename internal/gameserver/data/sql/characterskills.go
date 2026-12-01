package sql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// CharacterSkillStore reads learned skill levels from character_skills.
type CharacterSkillStore struct {
	db *sql.DB
}

// NewCharacterSkillStore returns a CharacterSkillStore backed by db.
func NewCharacterSkillStore(db *sql.DB) *CharacterSkillStore {
	return &CharacterSkillStore{db: db}
}

// ListKnownSkills returns the learned skill levels for one character class.
func (s *CharacterSkillStore) ListKnownSkills(ctx context.Context, charObjID int32, classIndex int32) (player.SkillLevels, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT skill_id, skill_level FROM character_skills WHERE char_obj_id = ? AND class_index = ?`,
		charObjID, classIndex,
	)
	if err != nil {
		return nil, fmt.Errorf("list known skills for character %d class %d: %w", charObjID, classIndex, err)
	}
	defer rows.Close()

	levels := player.SkillLevels{}
	for rows.Next() {
		var id, level int
		if err := rows.Scan(&id, &level); err != nil {
			return nil, fmt.Errorf("list known skills for character %d class %d: %w", charObjID, classIndex, err)
		}
		levels[id] = level
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list known skills for character %d class %d: %w", charObjID, classIndex, err)
	}
	return levels, nil
}

// SetKnownSkill persists one learned skill level for one character class.
func (s *CharacterSkillStore) SetKnownSkill(ctx context.Context, charObjID int32, classIndex int32, skillID int, level int) error {
	return setKnownSkill(ctx, s.db, charObjID, classIndex, skillID, level)
}

// SetKnownSkillPaid persists one learned skill level together with the level,
// exp and sp of the class that paid for it, as one transaction: the
// characters row for the base class (class index 0), the class's
// character_subclasses row otherwise. Either both land or neither does, so a
// later load never finds the skill without its cost taken, or the cost taken
// without the skill.
func (s *CharacterSkillStore) SetKnownSkillPaid(ctx context.Context, charObjID int32, classIndex int32, skillID int, level int, paid player.Progression) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set paid skill %d for character %d: begin: %w", skillID, charObjID, err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := setKnownSkill(ctx, tx, charObjID, classIndex, skillID, level); err != nil {
		return err
	}
	query := `UPDATE characters SET level = ?, exp = ?, sp = ? WHERE obj_Id = ?`
	args := []any{paid.CharLevel, paid.Exp, paid.SP, charObjID}
	if classIndex > 0 {
		query = `UPDATE character_subclasses SET level = ?, exp = ?, sp = ? WHERE char_obj_id = ? AND class_index = ?`
		args = append(args, classIndex)
	}
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("set paid skill %d for character %d class %d: progression: %w", skillID, charObjID, classIndex, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("set paid skill %d for character %d: commit: %w", skillID, charObjID, err)
	}
	return nil
}

func setKnownSkill(ctx context.Context, db execer, charObjID int32, classIndex int32, skillID int, level int) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO character_skills (char_obj_id, skill_id, skill_level, class_index)
		 VALUES (?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE skill_level = VALUES(skill_level)`,
		charObjID, skillID, level, classIndex,
	)
	if err != nil {
		return fmt.Errorf("set known skill %d level %d for character %d class %d: %w", skillID, level, charObjID, classIndex, err)
	}
	return nil
}

// DeleteKnownSkill drops one learned skill from one character class.
func (s *CharacterSkillStore) DeleteKnownSkill(ctx context.Context, charObjID int32, classIndex int32, skillID int) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM character_skills WHERE char_obj_id = ? AND skill_id = ? AND class_index = ?`,
		charObjID, skillID, classIndex,
	)
	if err != nil {
		return fmt.Errorf("delete known skill %d for character %d class %d: %w", skillID, charObjID, classIndex, err)
	}
	return nil
}
