package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrMemberIdentityNotFound  = errors.New("registro de identidade não encontrado")
	ErrMemberIdentityDuplicate = errors.New("cpf já autorizado")
)

type Repository struct {
	db *sql.DB
}

type MemberIdentity struct {
	ID                 string
	CPF                string
	CPFNormalized      string
	CPFHash            string
	FullName           string
	FullNameNormalized string
	BirthDate          time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          sql.NullTime
}

type MemberIdentityInput struct {
	CPF                string
	CPFNormalized      string
	CPFHash            string
	FullName           string
	FullNameNormalized string
	BirthDate          time.Time
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ExistsActiveByCPF(ctx context.Context, cpfNormalized, cpfHash string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM member_identity_records
			WHERE deleted_at IS NULL
			  AND (
				cpf_normalized = $1
				OR cpf_hash = $2
			  )
		)
	`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, cpfNormalized, cpfHash).Scan(&exists); err != nil {
		return false, fmt.Errorf("consultar existência de identidade: %w", err)
	}
	return exists, nil
}

func (r *Repository) ListActive(ctx context.Context, search string) ([]MemberIdentity, error) {
	trimmed := strings.TrimSpace(search)
	searchCPF := NormalizeCPF(trimmed)
	searchName := NormalizeFullName(trimmed)

	const query = `
		SELECT
			id,
			COALESCE(cpf, ''),
			COALESCE(cpf_normalized, ''),
			COALESCE(cpf_hash, ''),
			COALESCE(full_name, full_name_normalized),
			full_name_normalized,
			birth_date,
			created_at,
			updated_at,
			deleted_at
		FROM member_identity_records
		WHERE deleted_at IS NULL
		  AND (
			$1 = ''
			OR ($2 <> '' AND COALESCE(cpf_normalized, '') LIKE '%' || $2 || '%')
			OR ($3 <> '' AND full_name_normalized LIKE '%' || $3 || '%')
		  )
		ORDER BY updated_at DESC, created_at DESC
		LIMIT 200
	`

	rows, err := r.db.QueryContext(ctx, query, trimmed, searchCPF, searchName)
	if err != nil {
		return nil, fmt.Errorf("listar identidades internas: %w", err)
	}
	defer rows.Close()

	out := make([]MemberIdentity, 0)
	for rows.Next() {
		var item MemberIdentity
		if err := rows.Scan(
			&item.ID,
			&item.CPF,
			&item.CPFNormalized,
			&item.CPFHash,
			&item.FullName,
			&item.FullNameNormalized,
			&item.BirthDate,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan identidade interna: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar identidades internas: %w", err)
	}
	return out, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (MemberIdentity, error) {
	const query = `
		SELECT
			id,
			COALESCE(cpf, ''),
			COALESCE(cpf_normalized, ''),
			COALESCE(cpf_hash, ''),
			COALESCE(full_name, full_name_normalized),
			full_name_normalized,
			birth_date,
			created_at,
			updated_at,
			deleted_at
		FROM member_identity_records
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	var item MemberIdentity
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.CPF,
		&item.CPFNormalized,
		&item.CPFHash,
		&item.FullName,
		&item.FullNameNormalized,
		&item.BirthDate,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.DeletedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MemberIdentity{}, ErrMemberIdentityNotFound
		}
		return MemberIdentity{}, fmt.Errorf("buscar identidade interna: %w", err)
	}
	return item, nil
}

func (r *Repository) CreateOrRestore(ctx context.Context, input MemberIdentityInput) (MemberIdentity, error) {
	existing, err := r.findByCPFHash(ctx, input.CPFHash)
	if err == nil {
		if !existing.DeletedAt.Valid {
			return MemberIdentity{}, ErrMemberIdentityDuplicate
		}
		return r.restore(ctx, existing.ID, input)
	}
	if !errors.Is(err, ErrMemberIdentityNotFound) {
		return MemberIdentity{}, err
	}

	const query = `
		INSERT INTO member_identity_records (
			id,
			cpf_hash,
			cpf,
			cpf_normalized,
			full_name,
			full_name_normalized,
			birth_date
		)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6)
		RETURNING
			id,
			cpf,
			cpf_normalized,
			cpf_hash,
			full_name,
			full_name_normalized,
			birth_date,
			created_at,
			updated_at,
			deleted_at
	`

	var created MemberIdentity
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.CPFHash,
		input.CPF,
		input.CPFNormalized,
		input.FullName,
		input.FullNameNormalized,
		input.BirthDate,
	).Scan(
		&created.ID,
		&created.CPF,
		&created.CPFNormalized,
		&created.CPFHash,
		&created.FullName,
		&created.FullNameNormalized,
		&created.BirthDate,
		&created.CreatedAt,
		&created.UpdatedAt,
		&created.DeletedAt,
	); err != nil {
		return MemberIdentity{}, fmt.Errorf("criar identidade interna: %w", err)
	}
	return created, nil
}

func (r *Repository) Update(ctx context.Context, id string, input MemberIdentityInput) (MemberIdentity, error) {
	existing, err := r.findByCPFHash(ctx, input.CPFHash)
	if err == nil && existing.ID != id {
		if !existing.DeletedAt.Valid {
			return MemberIdentity{}, ErrMemberIdentityDuplicate
		}
		return MemberIdentity{}, ErrMemberIdentityDuplicate
	}
	if err != nil && !errors.Is(err, ErrMemberIdentityNotFound) {
		return MemberIdentity{}, err
	}

	const query = `
		UPDATE member_identity_records
		SET
			cpf_hash = $1,
			cpf = $2,
			cpf_normalized = $3,
			full_name = $4,
			full_name_normalized = $5,
			birth_date = $6,
			updated_at = NOW()
		WHERE id = $7
		  AND deleted_at IS NULL
		RETURNING
			id,
			cpf,
			cpf_normalized,
			cpf_hash,
			full_name,
			full_name_normalized,
			birth_date,
			created_at,
			updated_at,
			deleted_at
	`

	var updated MemberIdentity
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.CPFHash,
		input.CPF,
		input.CPFNormalized,
		input.FullName,
		input.FullNameNormalized,
		input.BirthDate,
		id,
	).Scan(
		&updated.ID,
		&updated.CPF,
		&updated.CPFNormalized,
		&updated.CPFHash,
		&updated.FullName,
		&updated.FullNameNormalized,
		&updated.BirthDate,
		&updated.CreatedAt,
		&updated.UpdatedAt,
		&updated.DeletedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MemberIdentity{}, ErrMemberIdentityNotFound
		}
		return MemberIdentity{}, fmt.Errorf("atualizar identidade interna: %w", err)
	}
	return updated, nil
}

func (r *Repository) SoftDelete(ctx context.Context, id string) error {
	const query = `
		UPDATE member_identity_records
		SET
			deleted_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
		  AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("desativar identidade interna: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("desativar identidade interna: %w", err)
	}
	if affected == 0 {
		return ErrMemberIdentityNotFound
	}
	return nil
}

func (r *Repository) UpsertMember(ctx context.Context, input MemberIdentityInput) error {
	const query = `
		INSERT INTO member_identity_records (
			id,
			cpf_hash,
			cpf,
			cpf_normalized,
			full_name,
			full_name_normalized,
			birth_date,
			deleted_at
		)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, NULL)
		ON CONFLICT (cpf_hash)
		DO UPDATE SET
			cpf = EXCLUDED.cpf,
			cpf_normalized = EXCLUDED.cpf_normalized,
			full_name = EXCLUDED.full_name,
			full_name_normalized = EXCLUDED.full_name_normalized,
			birth_date = EXCLUDED.birth_date,
			deleted_at = NULL,
			updated_at = NOW()
	`

	if _, err := r.db.ExecContext(
		ctx,
		query,
		input.CPFHash,
		input.CPF,
		input.CPFNormalized,
		input.FullName,
		input.FullNameNormalized,
		input.BirthDate,
	); err != nil {
		return fmt.Errorf("upsert identidade interna: %w", err)
	}
	return nil
}

func (r *Repository) restore(ctx context.Context, id string, input MemberIdentityInput) (MemberIdentity, error) {
	const query = `
		UPDATE member_identity_records
		SET
			cpf = $1,
			cpf_normalized = $2,
			cpf_hash = $3,
			full_name = $4,
			full_name_normalized = $5,
			birth_date = $6,
			deleted_at = NULL,
			updated_at = NOW()
		WHERE id = $7
		RETURNING
			id,
			cpf,
			cpf_normalized,
			cpf_hash,
			full_name,
			full_name_normalized,
			birth_date,
			created_at,
			updated_at,
			deleted_at
	`

	var restored MemberIdentity
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.CPF,
		input.CPFNormalized,
		input.CPFHash,
		input.FullName,
		input.FullNameNormalized,
		input.BirthDate,
		id,
	).Scan(
		&restored.ID,
		&restored.CPF,
		&restored.CPFNormalized,
		&restored.CPFHash,
		&restored.FullName,
		&restored.FullNameNormalized,
		&restored.BirthDate,
		&restored.CreatedAt,
		&restored.UpdatedAt,
		&restored.DeletedAt,
	); err != nil {
		return MemberIdentity{}, fmt.Errorf("reativar identidade interna: %w", err)
	}
	return restored, nil
}

func (r *Repository) findByCPFHash(ctx context.Context, cpfHash string) (MemberIdentity, error) {
	const query = `
		SELECT
			id,
			COALESCE(cpf, ''),
			COALESCE(cpf_normalized, ''),
			COALESCE(cpf_hash, ''),
			COALESCE(full_name, full_name_normalized),
			full_name_normalized,
			birth_date,
			created_at,
			updated_at,
			deleted_at
		FROM member_identity_records
		WHERE cpf_hash = $1
	`

	var item MemberIdentity
	if err := r.db.QueryRowContext(ctx, query, cpfHash).Scan(
		&item.ID,
		&item.CPF,
		&item.CPFNormalized,
		&item.CPFHash,
		&item.FullName,
		&item.FullNameNormalized,
		&item.BirthDate,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.DeletedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MemberIdentity{}, ErrMemberIdentityNotFound
		}
		return MemberIdentity{}, fmt.Errorf("buscar identidade interna por cpf: %w", err)
	}
	return item, nil
}
