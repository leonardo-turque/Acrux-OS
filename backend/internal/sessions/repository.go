package sessions

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Repository struct {
	db *sql.DB
}

type Session struct {
	ID               string
	UserID           string
	RefreshTokenHash string
	ExpiresAt        time.Time
	RevokedAt        sql.NullTime
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, s Session) error {
	const query = `
		INSERT INTO user_sessions (id, user_id, refresh_token_hash, user_agent, ip_address, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query, s.ID, s.UserID, s.RefreshTokenHash, "", "", s.ExpiresAt)
	if err != nil {
		return fmt.Errorf("criar sessão: %w", err)
	}
	_, _ = r.db.ExecContext(ctx, `
		INSERT INTO auth_sessions (id, user_id, refresh_token_hash, user_agent, ip_address, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO NOTHING
	`, s.ID, s.UserID, s.RefreshTokenHash, "", "", s.ExpiresAt)
	return nil
}

func (r *Repository) GetByID(ctx context.Context, sessionID string) (Session, error) {
	const query = `
		SELECT id, user_id, refresh_token_hash, expires_at, revoked_at
		FROM user_sessions
		WHERE id = $1
	`
	var s Session
	if err := r.db.QueryRowContext(ctx, query, sessionID).Scan(
		&s.ID,
		&s.UserID,
		&s.RefreshTokenHash,
		&s.ExpiresAt,
		&s.RevokedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return Session{}, err
		}
		return Session{}, fmt.Errorf("buscar sessão: %w", err)
	}
	return s, nil
}

func (r *Repository) Revoke(ctx context.Context, sessionID string) error {
	const query = `UPDATE user_sessions SET revoked_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, sessionID)
	if err != nil {
		return fmt.Errorf("revogar sessão: %w", err)
	}
	return nil
}
