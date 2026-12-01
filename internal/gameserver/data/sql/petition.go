package sql

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/fatal10110/acis_golang/internal/gameserver/handler/chat"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
)

// petitionFeedbackWidth is the petition.feedback column's width in
// characters. Nothing bounds the feedback a petitioner sends, so Save cuts
// it to fit rather than let one over-long feedback fail the whole save.
const petitionFeedbackWidth = 512

// PetitionStore reads and writes the petition and petition_message tables.
type PetitionStore struct {
	db *sql.DB
}

// NewPetitionStore returns a PetitionStore backed by db.
func NewPetitionStore(db *sql.DB) *PetitionStore {
	return &PetitionStore{db: db}
}

// Load returns every stored petition in id order with its chat lines. A
// row it cannot read stops the load: the petitions read before it are
// returned with the error, without their chat lines when the bad row is a
// petition.
func (s *PetitionStore) Load(ctx context.Context) ([]petition.Record, error) {
	records, err := s.loadPetitions(ctx)
	if err != nil {
		return records, err
	}
	return records, s.loadMessages(ctx, records)
}

func (s *PetitionStore) loadPetitions(ctx context.Context) ([]petition.Record, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT oid, type, petitioner_oid, submit_date, content, is_unread, state, rate, feedback, responders FROM petition ORDER BY oid ASC`)
	if err != nil {
		return nil, fmt.Errorf("load petitions: %w", err)
	}
	defer rows.Close()
	var out []petition.Record
	for rows.Next() {
		var (
			r                            petition.Record
			typ, state, rate, responders string
			unread                       int
		)
		if err := rows.Scan(&r.ID, &typ, &r.Petitioner, &r.SubmitDate, &r.Content, &unread, &state, &rate, &r.Feedback, &responders); err != nil {
			return out, fmt.Errorf("load petitions: %w", err)
		}
		var ok bool
		if r.Type, ok = petition.ParseType(typ); !ok {
			return out, fmt.Errorf("load petition %d: unknown type %q", r.ID, typ)
		}
		if r.State, ok = petition.ParseState(state); !ok {
			return out, fmt.Errorf("load petition %d: unknown state %q", r.ID, state)
		}
		if r.Rate, ok = petition.ParseRate(rate); !ok {
			return out, fmt.Errorf("load petition %d: unknown rate %q", r.ID, rate)
		}
		r.Unread = unread != 0
		if responders != "" {
			for _, field := range strings.Split(responders, ";") {
				id, err := strconv.ParseInt(field, 10, 32)
				if err != nil {
					return out, fmt.Errorf("load petition %d: responders %q: %w", r.ID, responders, err)
				}
				r.Responders = append(r.Responders, int32(id))
			}
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return out, fmt.Errorf("load petitions: %w", err)
	}
	return out, nil
}

// loadMessages files each stored chat line on its petition in records, in
// the order the lines were said.
func (s *PetitionStore) loadMessages(ctx context.Context, records []petition.Record) error {
	index := make(map[int32]int, len(records))
	for i, r := range records {
		index[r.ID] = i
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT petition_oid, player_oid, type, player_name, content FROM petition_message ORDER BY id ASC, petition_oid ASC`)
	if err != nil {
		return fmt.Errorf("load petition messages: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			petitionID int32
			msg        petition.Message
			channel    string
		)
		if err := rows.Scan(&petitionID, &msg.ObjectID, &channel, &msg.Name, &msg.Text); err != nil {
			return fmt.Errorf("load petition messages: %w", err)
		}
		i, ok := index[petitionID]
		if !ok {
			continue
		}
		if msg.Channel, ok = chat.TypeByName(channel); !ok {
			return fmt.Errorf("load petition %d message: unknown channel %q", petitionID, channel)
		}
		records[i].Messages = append(records[i].Messages, msg)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("load petition messages: %w", err)
	}
	return nil
}

// Save replaces the stored petitions and their chat lines with records, in
// one transaction: a failed save leaves the previous rows in place, so one
// failing row never loses every petition, and a feedback is cut to its
// column (parity exception, #5010).
func (s *PetitionStore) Save(ctx context.Context, records []petition.Record) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("save petitions: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	for _, table := range []string{"petition", "petition_message"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table); err != nil {
			return fmt.Errorf("save petitions: clear %s: %w", table, err)
		}
	}
	petitions, err := tx.PrepareContext(ctx, insertPetition)
	if err != nil {
		return fmt.Errorf("save petitions: %w", err)
	}
	defer petitions.Close()
	messages, err := tx.PrepareContext(ctx, insertPetitionMessage)
	if err != nil {
		return fmt.Errorf("save petitions: %w", err)
	}
	defer messages.Close()
	for _, r := range records {
		if _, err := petitions.ExecContext(ctx, petitionArgs(r)...); err != nil {
			return fmt.Errorf("save petition %d: %w", r.ID, err)
		}
		for i, msg := range r.Messages {
			if _, err := messages.ExecContext(ctx, messageArgs(r.ID, i, msg)...); err != nil {
				return fmt.Errorf("save petition %d message %d: %w", r.ID, i, err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("save petitions: %w", err)
	}
	committed = true
	return nil
}

const (
	insertPetition        = `INSERT INTO petition (oid, type, petitioner_oid, submit_date, content, is_unread, state, rate, feedback, responders) VALUES (?,?,?,?,?,?,?,?,?,?)`
	insertPetitionMessage = `INSERT INTO petition_message (id, petition_oid, player_oid, type, player_name, content) VALUES (?,?,?,?,?,?)`
)

// petitionArgs returns r's petition row in insertPetition's order.
func petitionArgs(r petition.Record) []any {
	responders := make([]string, len(r.Responders))
	for i, id := range r.Responders {
		responders[i] = strconv.Itoa(int(id))
	}
	unread := 0
	if r.Unread {
		unread = 1
	}
	return []any{
		r.ID, r.Type.String(), r.Petitioner, r.SubmitDate, r.Content, unread,
		r.State.String(), r.Rate.String(), truncateRunes(r.Feedback, petitionFeedbackWidth), strings.Join(responders, ";"),
	}
}

// messageArgs returns the i-th chat line of petition id in
// insertPetitionMessage's order.
func messageArgs(id int32, i int, msg petition.Message) []any {
	return []any{i, id, msg.ObjectID, msg.Channel.String(), msg.Name, msg.Text}
}

// SavePetition writes r as a petition changed during the run, in one
// transaction: its row is inserted or replaced, and its chat lines from the
// from-th on are stored, with from 0 replacing every stored line. A line
// already stored is replaced rather than refused, so a line the shutdown
// save wrote first does not fail the write.
func (s *PetitionStore) SavePetition(ctx context.Context, r petition.Record, from int) error {
	return s.inTx(ctx, fmt.Sprintf("save petition %d", r.ID), func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, insertPetition+
			` ON DUPLICATE KEY UPDATE type = VALUES(type), petitioner_oid = VALUES(petitioner_oid), submit_date = VALUES(submit_date), content = VALUES(content), is_unread = VALUES(is_unread), state = VALUES(state), rate = VALUES(rate), feedback = VALUES(feedback), responders = VALUES(responders)`,
			petitionArgs(r)...); err != nil {
			return err
		}
		if from == 0 {
			if _, err := tx.ExecContext(ctx, `DELETE FROM petition_message WHERE petition_oid = ?`, r.ID); err != nil {
				return err
			}
		}
		for i := from; i < len(r.Messages); i++ {
			if _, err := tx.ExecContext(ctx, insertPetitionMessage+
				` ON DUPLICATE KEY UPDATE player_oid = VALUES(player_oid), type = VALUES(type), player_name = VALUES(player_name), content = VALUES(content)`,
				messageArgs(r.ID, i, r.Messages[i])...); err != nil {
				return fmt.Errorf("message %d: %w", i, err)
			}
		}
		return nil
	})
}

// DeletePetition drops petition id and its chat lines in one transaction.
func (s *PetitionStore) DeletePetition(ctx context.Context, id int32) error {
	return s.inTx(ctx, fmt.Sprintf("delete petition %d", id), func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM petition WHERE oid = ?`, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM petition_message WHERE petition_oid = ?`, id)
		return err
	})
}

// inTx runs fn in a transaction, committing it when fn succeeds.
func (s *PetitionStore) inTx(ctx context.Context, what string, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", what, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}

// truncateRunes returns s cut to at most n characters.
func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
