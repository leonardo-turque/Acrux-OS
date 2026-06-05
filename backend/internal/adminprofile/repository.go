package adminprofile

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Profile struct {
	Email           string
	PasswordHash    string
	FaceEnrolled    bool
	FaceModel       sql.NullString
	DetectorBackend sql.NullString
	DistanceMetric  sql.NullString
	FaceEmbedding   []byte
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Ensure(ctx context.Context, email, passwordHash string) error {
	if r.db == nil {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO admin_profiles (singleton, email, password_hash)
		VALUES (TRUE, $1, $2)
		ON CONFLICT (singleton) DO NOTHING
	`, strings.ToLower(strings.TrimSpace(email)), passwordHash)
	if err != nil {
		return fmt.Errorf("inicializar perfil administrativo: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context) (Profile, error) {
	if r.db == nil {
		return Profile{}, sql.ErrNoRows
	}
	var profile Profile
	err := r.db.QueryRowContext(ctx, `
		SELECT email, password_hash, face_enrolled, face_model, face_detector_backend,
			face_distance_metric, face_embedding, created_at, updated_at
		FROM admin_profiles
		WHERE singleton = TRUE
	`).Scan(
		&profile.Email,
		&profile.PasswordHash,
		&profile.FaceEnrolled,
		&profile.FaceModel,
		&profile.DetectorBackend,
		&profile.DistanceMetric,
		&profile.FaceEmbedding,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return Profile{}, err
	}
	return profile, nil
}

func (r *Repository) UpdateEmail(ctx context.Context, email string) error {
	return r.update(ctx, `UPDATE admin_profiles SET email=$1, updated_at=NOW() WHERE singleton=TRUE`, strings.ToLower(strings.TrimSpace(email)))
}

func (r *Repository) UpdatePassword(ctx context.Context, passwordHash string) error {
	return r.update(ctx, `UPDATE admin_profiles SET password_hash=$1, updated_at=NOW() WHERE singleton=TRUE`, passwordHash)
}

func (r *Repository) SaveFace(ctx context.Context, encrypted []byte, model, detectorBackend, distanceMetric string) error {
	return r.update(ctx, `
		UPDATE admin_profiles
		SET face_enrolled=TRUE, face_embedding=$1, face_model=$2, face_detector_backend=$3,
			face_distance_metric=$4, updated_at=NOW()
		WHERE singleton=TRUE
	`, encrypted, model, detectorBackend, distanceMetric)
}

func (r *Repository) DeleteFace(ctx context.Context) error {
	return r.update(ctx, `
		UPDATE admin_profiles
		SET face_enrolled=FALSE, face_embedding=NULL, face_model=NULL, face_detector_backend=NULL,
			face_distance_metric=NULL, updated_at=NOW()
		WHERE singleton=TRUE
	`)
}

func (r *Repository) update(ctx context.Context, query string, args ...any) error {
	if r.db == nil {
		return errors.New("banco de dados indisponível")
	}
	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
