// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package storage // import "miniflux.app/v2/internal/storage"

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"miniflux.app/v2/internal/model"
)

// CreateAppSessionWithUserPrefs creates a new application session with the given user preferences.
func (s *Storage) CreateAppSessionWithUserPrefs(ctx context.Context, userID int64) (*model.Session, error) {
	user, err := s.UserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	session := model.Session{
		ID: rand.Text(),
		Data: &model.SessionData{
			CSRF:     rand.Text(),
			Theme:    user.Theme,
			Language: user.Language,
		},
	}

	return s.createAppSession(ctx, &session)
}

// CreateAppSession creates a new application session.
func (s *Storage) CreateAppSession(ctx context.Context) (*model.Session, error) {
	session := model.Session{
		ID: rand.Text(),
		Data: &model.SessionData{
			CSRF: rand.Text(),
		},
	}

	return s.createAppSession(ctx, &session)
}

func (s *Storage) createAppSession(ctx context.Context, session *model.Session) (*model.Session, error) {
	query := `INSERT INTO sessions (id, data) VALUES ($1, $2)`
	_, err := s.db.Exec(ctx, query, session.ID, session.Data)
	if err != nil {
		return nil, fmt.Errorf(`store: unable to create app session: %v`, err)
	}

	return session, nil
}

// SetAppSessionTextField sets a text field in the session data.
func (s *Storage) SetAppSessionTextField(ctx context.Context, sessionID, field string, value any) error {
	query := `
		UPDATE
			sessions
		SET
			data = jsonb_set(data, ARRAY[$2::text], to_jsonb($1::text), true)
		WHERE
			id=$3
	`
	_, err := s.db.Exec(ctx, query, value, field, sessionID)
	if err != nil {
		return fmt.Errorf(`store: unable to update session text field %q: %v`, field, err)
	}

	return nil
}

// SetAppSessionJSONField sets a JSON field in the session data.
func (s *Storage) SetAppSessionJSONField(ctx context.Context, sessionID, field string, value any) error {
	query := `
		UPDATE
			sessions
		SET
			data = jsonb_set(data, ARRAY[$2::text], $1, true)
		WHERE
			id=$3
	`
	_, err := s.db.Exec(ctx, query, value, field, sessionID)
	if err != nil {
		return fmt.Errorf(`store: unable to update session JSON field %q: %v`, field, err)
	}

	return nil
}

// AppSession returns the given session.
func (s *Storage) AppSession(ctx context.Context, id string) (*model.Session, error) {
	var session model.Session

	query := "SELECT id, data FROM sessions WHERE id=$1"
	err := s.db.QueryRow(ctx, query, id).Scan(
		&session.ID,
		&session.Data,
	)

	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, fmt.Errorf(`store: session not found: %s`, id)
	case err != nil:
		return nil, fmt.Errorf(`store: unable to fetch session: %v`, err)
	default:
		return &session, nil
	}
}

// FlushAllSessions removes all sessions from the database.
func (s *Storage) FlushAllSessions(ctx context.Context) (err error) {
	_, err = s.db.Exec(ctx, `DELETE FROM user_sessions`)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(ctx, `DELETE FROM sessions`)
	if err != nil {
		return err
	}

	return nil
}

// CleanOldSessions removes sessions older than specified interval (24h minimum).
func (s *Storage) CleanOldSessions(ctx context.Context, interval time.Duration) int64 {
	query := `
		DELETE FROM
			sessions
		WHERE
			created_at < now() - $1::interval
	`

	days := max(int(interval/(24*time.Hour)), 1)

	result, err := s.db.Exec(ctx, query, fmt.Sprintf("%d days", days))
	if err != nil {
		return 0
	}

	return result.RowsAffected()
}
