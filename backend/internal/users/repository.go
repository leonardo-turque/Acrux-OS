package users

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrDuplicateUser = errors.New("email ou cpf já cadastrados")
var ErrUserNotFound = errors.New("usuário não encontrado")
var ErrDuplicateRegistration = errors.New("solicitação pendente duplicada")
var ErrRegistrationNotFound = errors.New("solicitação não encontrada")
var ErrInvalidRegistrationState = errors.New("estado da solicitação não permite a operação")

const (
	RegistrationPendingEmailVerification = "pending_email_verification"
	RegistrationPendingAdminApproval     = "pending_admin_approval"
	RegistrationApproved                 = "approved"
	RegistrationRejected                 = "rejected"
	UserStatusApproved                   = "approved"
	UserStatusActive                     = "active"
)

var AllowedAreas = map[string]string{
	"programacao":     "Programação",
	"projetos":        "Projetos",
	"engenharia":      "Engenharia",
	"gestao":          "Gestão",
	"social_media":    "Social Media",
	"prototipagem_3d": "Prototipagem 3D",
}

type Repository struct {
	db *sql.DB
}

type User struct {
	ID                  string
	Email               string
	CPFHash             string
	CPFLast4            string
	CPFNormalized       sql.NullString
	CPFDisplay          sql.NullString
	FullName            string
	BirthDate           time.Time
	Phone               string
	PhoneNormalized     sql.NullString
	PhoneDisplay        sql.NullString
	Area                sql.NullString
	Status              string
	Role                string
	FaceEnrolled        bool
	EmailVerifiedAt     sql.NullTime
	CreatedAt           time.Time
	BlockedUntil        sql.NullTime
	DisabledAt          sql.NullTime
	DeletedAt           sql.NullTime
	ResponsibleFullName string
	ResponsibleEmail    string
	ResponsibleCPF      string
	ResponsiblePhone    string
}

type LookupResult struct {
	User         User
	PasswordHash string
}

type FaceTemplate struct {
	ID              string
	UserID          string
	Model           string
	DetectorBackend string
	DistanceMetric  string
	Embedding       []float64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type RegistrationRequest struct {
	ID                    string
	RegistrationTokenHash string
	FullName              string
	CPFHash               string
	CPFLast4              string
	CPFNormalized         sql.NullString
	CPFDisplay            sql.NullString
	BirthDate             time.Time
	Phone                 string
	PhoneNormalized       sql.NullString
	PhoneDisplay          sql.NullString
	ResponsibleFullName   string
	ResponsibleEmail      string
	ResponsibleCPF        string
	ResponsiblePhone      string
	Email                 string
	PasswordHash          string
	Status                string
	EmailVerifiedAt       sql.NullTime
	FaceEnrolled          bool
	FaceModel             sql.NullString
	FaceDetectorBackend   sql.NullString
	FaceDistanceMetric    sql.NullString
	FaceEmbedding         []float64
	RejectedReason        sql.NullString
	ApprovedUserID        sql.NullString
	ApprovedArea          sql.NullString
	ReviewedAt            sql.NullTime
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type RegistrationInput struct {
	ID                    string
	RegistrationTokenHash string
	FullName              string
	CPFHash               string
	CPFLast4              string
	CPFNormalized         string
	CPFDisplay            string
	BirthDate             time.Time
	Phone                 string
	PhoneNormalized       string
	PhoneDisplay          string
	ResponsibleFullName   string
	ResponsibleEmail      string
	ResponsibleCPF        string
	ResponsiblePhone      string
	Email                 string
	PasswordHash          string
}

type AreaAssignmentInput struct {
	AreaSlug  string
	IsManager bool
}

type PasswordResetCode struct {
	ID             string
	Email          string
	CodeHash       string
	ExpiresAt      time.Time
	ConsumedAt     sql.NullTime
	Attempts       int
	ResetTokenHash sql.NullString
}

const registrationSelectColumns = `
	id, registration_token_hash, full_name, cpf_hash, cpf_last4, cpf_normalized, cpf_display,
	birth_date, phone, phone_normalized, phone_display, responsible_full_name, responsible_email,
	responsible_cpf, responsible_phone, email, password_hash, status, email_verified_at,
	face_enrolled, face_model, face_detector_backend, face_distance_metric, face_embedding,
	rejected_reason, approved_user_id, approved_area, reviewed_at, created_at, updated_at
`

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ExistsByEmailOrCPFHash(ctx context.Context, email, cpfHash string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM users
			WHERE email = $1 OR cpf_hash = $2
		)
	`
	var exists bool
	if err := r.db.QueryRowContext(ctx, query, email, cpfHash).Scan(&exists); err != nil {
		return false, fmt.Errorf("verificar duplicidade de usuário: %w", err)
	}
	return exists, nil
}

func (r *Repository) EmailInUse(ctx context.Context, email, excludeUserID string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM users
			WHERE email = $1
			  AND deleted_at IS NULL
			  AND ($2 = '' OR id::text <> $2)
		)
	`
	var exists bool
	if err := r.db.QueryRowContext(ctx, query, email, strings.TrimSpace(excludeUserID)).Scan(&exists); err != nil {
		return false, fmt.Errorf("verificar email em uso: %w", err)
	}
	return exists, nil
}

func (r *Repository) ExistsPendingRegistration(ctx context.Context, email, cpfHash string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM registration_requests
			WHERE status IN ('pending_email_verification', 'pending_admin_approval')
			  AND (email = $1 OR cpf_hash = $2)
		)
	`
	var exists bool
	if err := r.db.QueryRowContext(ctx, query, email, cpfHash).Scan(&exists); err != nil {
		return false, fmt.Errorf("verificar solicitação pendente: %w", err)
	}
	return exists, nil
}

func (r *Repository) CreateRegistrationRequest(ctx context.Context, input RegistrationInput) (RegistrationRequest, error) {
	const query = `
		INSERT INTO registration_requests (
			id, registration_token_hash, full_name, cpf_hash, cpf_last4, cpf_normalized, cpf_display,
			birth_date, phone, phone_normalized, phone_display, responsible_full_name, responsible_email,
			responsible_cpf, responsible_phone, email, password_hash, status
		)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''),
			$8, $9, NULLIF($10, ''), NULLIF($11, ''), $12, $13, $14, $15, $16, $17, 'pending_email_verification')
		RETURNING ` + registrationSelectColumns
	return r.scanRegistration(r.db.QueryRowContext(ctx, query,
		input.ID,
		input.RegistrationTokenHash,
		input.FullName,
		input.CPFHash,
		input.CPFLast4,
		input.CPFNormalized,
		input.CPFDisplay,
		input.BirthDate,
		input.Phone,
		input.PhoneNormalized,
		input.PhoneDisplay,
		input.ResponsibleFullName,
		input.ResponsibleEmail,
		input.ResponsibleCPF,
		input.ResponsiblePhone,
		input.Email,
		input.PasswordHash,
	))
}

func (r *Repository) GetRegistrationByTokenHash(ctx context.Context, tokenHash string) (RegistrationRequest, error) {
	const query = `
		SELECT ` + registrationSelectColumns + `
		FROM registration_requests
		WHERE registration_token_hash = $1
	`
	return r.scanRegistration(r.db.QueryRowContext(ctx, query, tokenHash))
}

func (r *Repository) GetRegistrationByID(ctx context.Context, id string) (RegistrationRequest, error) {
	const query = `
		SELECT ` + registrationSelectColumns + `
		FROM registration_requests
		WHERE id = $1
	`
	return r.scanRegistration(r.db.QueryRowContext(ctx, query, id))
}

func (r *Repository) ListRegistrations(ctx context.Context, status string) ([]RegistrationRequest, error) {
	query := `
		SELECT ` + registrationSelectColumns + `
		FROM registration_requests
		WHERE ($1 = '' OR status = $1)
		ORDER BY created_at DESC
		LIMIT 300
	`
	rows, err := r.db.QueryContext(ctx, query, status)
	if err != nil {
		return nil, fmt.Errorf("listar solicitações: %w", err)
	}
	defer rows.Close()
	out := []RegistrationRequest{}
	for rows.Next() {
		item, err := scanRegistrationRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) SaveEmailVerificationCode(ctx context.Context, registrationID, email, codeHash string, expiresAt time.Time) error {
	const invalidate = `UPDATE email_verification_codes SET consumed_at = NOW() WHERE registration_request_id = $1 AND consumed_at IS NULL`
	if _, err := r.db.ExecContext(ctx, invalidate, registrationID); err != nil {
		return fmt.Errorf("invalidar códigos antigos: %w", err)
	}
	const query = `
		INSERT INTO email_verification_codes (registration_request_id, email, code_hash, expires_at)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.ExecContext(ctx, query, registrationID, email, codeHash, expiresAt)
	if err != nil {
		return fmt.Errorf("salvar código de email: %w", err)
	}
	return nil
}

func (r *Repository) DeleteRegistrationRequest(ctx context.Context, registrationID string) error {
	const query = `
		DELETE FROM registration_requests
		WHERE id = $1 AND status = 'pending_email_verification'
	`
	if _, err := r.db.ExecContext(ctx, query, registrationID); err != nil {
		return fmt.Errorf("remover solicitação de cadastro: %w", err)
	}
	return nil
}

func (r *Repository) VerifyEmailCode(ctx context.Context, registrationID, codeHash string, now time.Time) (RegistrationRequest, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return RegistrationRequest{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	const selectCode = `
		SELECT id, code_hash, expires_at, consumed_at, attempts
		FROM email_verification_codes
		WHERE registration_request_id = $1 AND consumed_at IS NULL
		ORDER BY created_at DESC
		LIMIT 1
		FOR UPDATE
	`
	var id, storedHash string
	var expiresAt time.Time
	var consumed sql.NullTime
	var attempts int
	if err = tx.QueryRowContext(ctx, selectCode, registrationID).Scan(&id, &storedHash, &expiresAt, &consumed, &attempts); err != nil {
		return RegistrationRequest{}, err
	}
	if attempts >= 5 || consumed.Valid || now.After(expiresAt) || storedHash != codeHash {
		_, _ = tx.ExecContext(ctx, `UPDATE email_verification_codes SET attempts = attempts + 1 WHERE id = $1`, id)
		err = ErrInvalidRegistrationState
		return RegistrationRequest{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE email_verification_codes SET consumed_at = NOW() WHERE id = $1`, id); err != nil {
		return RegistrationRequest{}, err
	}
	const updateRequest = `
		UPDATE registration_requests
		SET email_verified_at = NOW(), status = 'pending_admin_approval', updated_at = NOW()
		WHERE id = $1 AND status = 'pending_email_verification' AND face_enrolled = TRUE
		RETURNING ` + registrationSelectColumns
	request, err := scanRegistrationRow(tx.QueryRowContext(ctx, updateRequest, registrationID))
	if err != nil {
		return RegistrationRequest{}, err
	}
	if err = tx.Commit(); err != nil {
		return RegistrationRequest{}, err
	}
	return request, nil
}

func (r *Repository) AttachFaceToRegistration(ctx context.Context, tokenHash string, template FaceTemplate) (RegistrationRequest, error) {
	embeddingJSON, err := json.Marshal(template.Embedding)
	if err != nil {
		return RegistrationRequest{}, err
	}
	const query = `
		UPDATE registration_requests
		SET face_enrolled = TRUE, face_model = $2, face_detector_backend = $3, face_distance_metric = $4, face_embedding = $5::jsonb, updated_at = NOW()
		WHERE registration_token_hash = $1 AND status = 'pending_email_verification'
		RETURNING ` + registrationSelectColumns
	return r.scanRegistration(r.db.QueryRowContext(ctx, query, tokenHash, template.Model, template.DetectorBackend, template.DistanceMetric, string(embeddingJSON)))
}

func (r *Repository) ApproveRegistration(ctx context.Context, id, area string) (User, error) {
	return r.ApproveRegistrationWithAreas(ctx, id, []AreaAssignmentInput{{AreaSlug: area}})
}

func (r *Repository) ApproveRegistrationWithAreas(ctx context.Context, id string, assignments []AreaAssignmentInput) (User, error) {
	if len(assignments) == 0 || len(assignments) > 2 {
		return User{}, ErrInvalidRegistrationState
	}
	seen := map[string]struct{}{}
	managerCount := 0
	for i := range assignments {
		assignments[i].AreaSlug = strings.TrimSpace(assignments[i].AreaSlug)
		if _, ok := AllowedAreas[assignments[i].AreaSlug]; !ok {
			return User{}, ErrInvalidRegistrationState
		}
		if _, ok := seen[assignments[i].AreaSlug]; ok {
			return User{}, ErrInvalidRegistrationState
		}
		seen[assignments[i].AreaSlug] = struct{}{}
		if assignments[i].IsManager {
			managerCount++
		}
	}
	if managerCount > 1 {
		return User{}, ErrInvalidRegistrationState
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	request, err := scanRegistrationRow(tx.QueryRowContext(ctx, `
		SELECT `+registrationSelectColumns+`
		FROM registration_requests WHERE id = $1 FOR UPDATE
	`, id))
	if err != nil {
		return User{}, err
	}
	if request.Status != RegistrationPendingAdminApproval || !request.FaceEnrolled || !request.EmailVerifiedAt.Valid || len(request.FaceEmbedding) == 0 {
		err = ErrInvalidRegistrationState
		return User{}, err
	}
	_ = tx.QueryRowContext(ctx, `
		SELECT cpf_normalized, cpf_display, phone_normalized, phone_display
		FROM registration_requests
		WHERE id = $1
	`, id).Scan(&request.CPFNormalized, &request.CPFDisplay, &request.PhoneNormalized, &request.PhoneDisplay)

	var exists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE (email=$1 OR cpf_hash=$2) AND deleted_at IS NULL)`, request.Email, request.CPFHash).Scan(&exists); err != nil {
		return User{}, err
	}
	if exists {
		err = ErrDuplicateUser
		return User{}, err
	}

	var user User
	primaryArea := assignments[0].AreaSlug
	role := "member"
	const insertUser = `
		INSERT INTO users (id, email, cpf_hash, cpf_last4, cpf_normalized, cpf_display, full_name, birth_date, phone, phone_normalized, phone_display, area, status, role, face_enrolled, email_verified_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $8, $9, $10, 'approved', $11, true, $12)
		RETURNING id, email, cpf_hash, cpf_last4, full_name, birth_date, phone, area, status, face_enrolled, email_verified_at, created_at, blocked_until, disabled_at, deleted_at
	`
	if err = tx.QueryRowContext(ctx, insertUser, request.Email, request.CPFHash, request.CPFLast4, request.CPFNormalized.String, request.CPFDisplay.String, request.FullName, request.BirthDate, request.Phone, request.PhoneDisplay.String, primaryArea, role, request.EmailVerifiedAt.Time).Scan(
		&user.ID, &user.Email, &user.CPFHash, &user.CPFLast4, &user.FullName, &user.BirthDate, &user.Phone, &user.Area, &user.Status, &user.FaceEnrolled, &user.EmailVerifiedAt, &user.CreatedAt, &user.BlockedUntil, &user.DisabledAt, &user.DeletedAt,
	); err != nil {
		return User{}, err
	}
	user.Role = role
	user.CPFNormalized = request.CPFNormalized
	user.CPFDisplay = request.CPFDisplay
	user.PhoneNormalized = request.PhoneNormalized
	user.PhoneDisplay = request.PhoneDisplay
	user.ResponsibleFullName = request.ResponsibleFullName
	user.ResponsibleEmail = request.ResponsibleEmail
	user.ResponsibleCPF = request.ResponsibleCPF
	user.ResponsiblePhone = request.ResponsiblePhone
	if _, err = tx.ExecContext(ctx, `INSERT INTO user_credentials (user_id, password_hash) VALUES ($1, $2)`, user.ID, request.PasswordHash); err != nil {
		return User{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO password_credentials (user_id, password_hash) VALUES ($1, $2) ON CONFLICT (user_id) DO UPDATE SET password_hash = EXCLUDED.password_hash, updated_at = NOW()`, user.ID, request.PasswordHash); err != nil {
		return User{}, err
	}
	for _, assignment := range assignments {
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO user_area_assignments (user_id, area_id, is_primary, is_manager)
			SELECT $1, id, $3, $4 FROM team_areas WHERE slug=$2
			ON CONFLICT DO NOTHING
		`, user.ID, assignment.AreaSlug, assignment.AreaSlug == primaryArea, assignment.IsManager); err != nil {
			return User{}, err
		}
		if assignment.IsManager {
			if _, err = tx.ExecContext(ctx, `
				INSERT INTO user_manager_assignments (user_id, area_id)
				SELECT $1, id FROM team_areas WHERE slug=$2
				ON CONFLICT DO NOTHING
			`, user.ID, assignment.AreaSlug); err != nil {
				return User{}, err
			}
		}
	}
	embeddingJSON, _ := json.Marshal(request.FaceEmbedding)
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO user_face_templates (user_id, model, detector_backend, distance_metric, embedding)
		VALUES ($1, $2, $3, $4, $5::jsonb)
	`, user.ID, request.FaceModel.String, request.FaceDetectorBackend.String, request.FaceDistanceMetric.String, string(embeddingJSON)); err != nil {
		return User{}, err
	}
	approvedArea := primaryArea
	if _, err = tx.ExecContext(ctx, `UPDATE registration_requests SET status = 'approved', approved_user_id = $2, approved_area = $3, reviewed_at = NOW(), updated_at = NOW() WHERE id = $1`, id, user.ID, approvedArea); err != nil {
		return User{}, err
	}
	if err = tx.Commit(); err != nil {
		return User{}, err
	}
	return user, nil
}

func (r *Repository) RejectRegistration(ctx context.Context, id, reason string) error {
	const query = `
		UPDATE registration_requests
		SET status = 'rejected', rejected_reason = $2, reviewed_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND status IN ('pending_email_verification', 'pending_admin_approval')
	`
	res, err := r.db.ExecContext(ctx, query, id, reason)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrRegistrationNotFound
	}
	return nil
}

func (r *Repository) CreateWithCredentialsAndFaceTemplate(ctx context.Context, user User, passwordHash string, template FaceTemplate) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("abrir transação: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	const insertUser = `
		INSERT INTO users (id, email, cpf_hash, cpf_last4, full_name, birth_date, phone, area, status, face_enrolled, email_verified_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, true, $10)
	`
	if _, err = tx.ExecContext(ctx, insertUser, user.ID, user.Email, user.CPFHash, user.CPFLast4, user.FullName, user.BirthDate, user.Phone, user.Area, user.Status, user.EmailVerifiedAt); err != nil {
		return fmt.Errorf("inserir usuário: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO user_credentials (user_id, password_hash) VALUES ($1, $2)`, user.ID, passwordHash); err != nil {
		return fmt.Errorf("inserir credencial: %w", err)
	}
	embeddingJSON, err := json.Marshal(template.Embedding)
	if err != nil {
		return fmt.Errorf("serializar template facial: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO user_face_templates (id, user_id, model, detector_backend, distance_metric, embedding) VALUES (gen_random_uuid(), $1, $2, $3, $4, $5::jsonb)`, user.ID, template.Model, template.DetectorBackend, template.DistanceMetric, string(embeddingJSON)); err != nil {
		return fmt.Errorf("inserir template facial: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("confirmar transação: %w", err)
	}
	return nil
}

func (r *Repository) FindForPasswordLogin(ctx context.Context, identifierEmail string, cpfHash string, useCPF bool) (LookupResult, error) {
	base := `
		SELECT u.id, u.email, u.cpf_hash, u.cpf_last4, u.full_name, u.birth_date, u.phone, u.area, u.status, u.role, u.face_enrolled, u.email_verified_at, u.created_at, u.blocked_until, u.disabled_at, u.deleted_at, pc.password_hash
		FROM users u
		JOIN user_credentials pc ON pc.user_id = u.id
		WHERE %s
	`
	where := "u.email = $1"
	arg := identifierEmail
	if useCPF {
		where = "u.cpf_hash = $1"
		arg = cpfHash
	}
	query := fmt.Sprintf(base, where)
	var out LookupResult
	if err := r.db.QueryRowContext(ctx, query, arg).Scan(&out.User.ID, &out.User.Email, &out.User.CPFHash, &out.User.CPFLast4, &out.User.FullName, &out.User.BirthDate, &out.User.Phone, &out.User.Area, &out.User.Status, &out.User.Role, &out.User.FaceEnrolled, &out.User.EmailVerifiedAt, &out.User.CreatedAt, &out.User.BlockedUntil, &out.User.DisabledAt, &out.User.DeletedAt, &out.PasswordHash); err != nil {
		return LookupResult{}, err
	}
	return out, nil
}

func (r *Repository) FindUserByID(ctx context.Context, userID string) (User, error) {
	const query = `
		SELECT id, email, cpf_hash, cpf_last4, full_name, birth_date, phone, area, status, role, face_enrolled, email_verified_at, created_at, blocked_until, disabled_at, deleted_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`
	var u User
	if err := r.db.QueryRowContext(ctx, query, userID).Scan(&u.ID, &u.Email, &u.CPFHash, &u.CPFLast4, &u.FullName, &u.BirthDate, &u.Phone, &u.Area, &u.Status, &u.Role, &u.FaceEnrolled, &u.EmailVerifiedAt, &u.CreatedAt, &u.BlockedUntil, &u.DisabledAt, &u.DeletedAt); err != nil {
		return User{}, err
	}
	return u, nil
}

func (r *Repository) FindForFaceLogin(ctx context.Context, identifierEmail string, cpfHash string, useCPF bool) (User, error) {
	base := `
		SELECT id, email, cpf_hash, cpf_last4, full_name, birth_date, phone, area, status, role, face_enrolled, email_verified_at, created_at, blocked_until, disabled_at, deleted_at
		FROM users
		WHERE %s AND deleted_at IS NULL
	`
	where := "email = $1"
	arg := identifierEmail
	if useCPF {
		where = "cpf_hash = $1"
		arg = cpfHash
	}
	query := fmt.Sprintf(base, where)
	return scanUser(r.db.QueryRowContext(ctx, query, arg))
}

func (r *Repository) GetActiveFaceTemplateByUserID(ctx context.Context, userID string) (FaceTemplate, error) {
	const query = `
		SELECT id, user_id, model, detector_backend, distance_metric, embedding, created_at, updated_at
		FROM user_face_templates
		WHERE user_id = $1 AND active = TRUE AND deleted_at IS NULL
	`
	return scanFaceTemplate(r.db.QueryRowContext(ctx, query, userID))
}

func (r *Repository) SaveUserFaceTemplate(ctx context.Context, userID string, template FaceTemplate) error {
	embeddingJSON, err := json.Marshal(template.Embedding)
	if err != nil {
		return fmt.Errorf("serializar template facial: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("abrir transação: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	result, err := tx.ExecContext(ctx, `UPDATE users SET face_enrolled=TRUE, updated_at=NOW() WHERE id=$1 AND deleted_at IS NULL`, userID)
	if err != nil {
		return fmt.Errorf("marcar facial do usuário: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificar usuário: %w", err)
	}
	if affected == 0 {
		return ErrUserNotFound
	}
	if _, err = tx.ExecContext(ctx, `UPDATE user_face_templates SET active=FALSE, deleted_at=NOW(), updated_at=NOW() WHERE user_id=$1 AND deleted_at IS NULL`, userID); err != nil {
		return fmt.Errorf("desativar templates faciais anteriores: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO user_face_templates (id, user_id, model, detector_backend, distance_metric, embedding, active)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5::jsonb, TRUE)
	`, userID, template.Model, template.DetectorBackend, template.DistanceMetric, string(embeddingJSON)); err != nil {
		return fmt.Errorf("inserir template facial: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("confirmar template facial: %w", err)
	}
	return nil
}

func (r *Repository) DeleteUserFaceTemplate(ctx context.Context, userID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("abrir transação: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	result, err := tx.ExecContext(ctx, `UPDATE users SET face_enrolled=FALSE, updated_at=NOW() WHERE id=$1 AND deleted_at IS NULL`, userID)
	if err != nil {
		return fmt.Errorf("marcar facial removida: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificar usuário: %w", err)
	}
	if affected == 0 {
		return ErrUserNotFound
	}
	if _, err = tx.ExecContext(ctx, `UPDATE user_face_templates SET active=FALSE, deleted_at=NOW(), updated_at=NOW() WHERE user_id=$1 AND deleted_at IS NULL`, userID); err != nil {
		return fmt.Errorf("remover templates faciais: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("confirmar remoção facial: %w", err)
	}
	return nil
}

func (r *Repository) ListActiveFaceTemplates(ctx context.Context) ([]FaceTemplate, error) {
	const query = `
		SELECT ft.id, ft.user_id, ft.model, ft.detector_backend, ft.distance_metric, ft.embedding, ft.created_at, ft.updated_at
		FROM user_face_templates ft
		JOIN users u ON u.id = ft.user_id
		WHERE ft.active = TRUE AND ft.deleted_at IS NULL AND u.face_enrolled = TRUE AND u.status IN ('approved', 'active') AND u.deleted_at IS NULL AND u.disabled_at IS NULL AND (u.blocked_until IS NULL OR u.blocked_until < NOW()) AND NOT EXISTS (SELECT 1 FROM access_blocks ab WHERE ab.user_id=u.id AND ab.active=TRUE AND (ab.ends_at IS NULL OR ab.ends_at > NOW()))
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FaceTemplate{}
	for rows.Next() {
		item, err := scanFaceTemplateRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, email, cpf_hash, cpf_last4, full_name, birth_date, phone, area, status, role, face_enrolled, email_verified_at, created_at, blocked_until, disabled_at, deleted_at FROM users WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 300`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.CPFHash, &u.CPFLast4, &u.FullName, &u.BirthDate, &u.Phone, &u.Area, &u.Status, &u.Role, &u.FaceEnrolled, &u.EmailVerifiedAt, &u.CreatedAt, &u.BlockedUntil, &u.DisabledAt, &u.DeletedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *Repository) ListUsersForAdmin(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			u.id, u.email, u.cpf_hash, u.cpf_last4, u.cpf_normalized, u.cpf_display,
			u.full_name, u.birth_date, u.phone, u.phone_normalized, u.phone_display,
			u.area, u.status, u.role, u.face_enrolled, u.email_verified_at, u.created_at,
			u.blocked_until, u.disabled_at, u.deleted_at,
			COALESCE(rr.responsible_full_name, ''),
			COALESCE(rr.responsible_email, ''),
			COALESCE(rr.responsible_cpf, ''),
			COALESCE(rr.responsible_phone, '')
		FROM users u
		LEFT JOIN LATERAL (
			SELECT responsible_full_name, responsible_email, responsible_cpf, responsible_phone
			FROM registration_requests rr
			WHERE rr.approved_user_id = u.id
			ORDER BY rr.reviewed_at DESC NULLS LAST, rr.created_at DESC
			LIMIT 1
		) rr ON TRUE
		WHERE u.deleted_at IS NULL
		ORDER BY u.created_at DESC
		LIMIT 300
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.CPFHash,
			&u.CPFLast4,
			&u.CPFNormalized,
			&u.CPFDisplay,
			&u.FullName,
			&u.BirthDate,
			&u.Phone,
			&u.PhoneNormalized,
			&u.PhoneDisplay,
			&u.Area,
			&u.Status,
			&u.Role,
			&u.FaceEnrolled,
			&u.EmailVerifiedAt,
			&u.CreatedAt,
			&u.BlockedUntil,
			&u.DisabledAt,
			&u.DeletedAt,
			&u.ResponsibleFullName,
			&u.ResponsibleEmail,
			&u.ResponsibleCPF,
			&u.ResponsiblePhone,
		); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *Repository) DashboardStats(ctx context.Context) (map[string]int, error) {
	stats := map[string]int{"pending": 0, "approved_users": 0, "rejected": 0}
	rows, err := r.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM registration_requests GROUP BY status`)
	if err != nil {
		return stats, err
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return stats, err
		}
		if status == RegistrationPendingAdminApproval || status == RegistrationPendingEmailVerification {
			stats["pending"] += count
		}
		if status == RegistrationRejected {
			stats["rejected"] = count
		}
	}
	if err := rows.Err(); err != nil {
		return stats, err
	}
	approvedUsers := stats["approved_users"]
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE status IN ('approved', 'active') AND deleted_at IS NULL`).Scan(&approvedUsers); err != nil {
		return stats, err
	}
	stats["approved_users"] = approvedUsers
	return stats, nil
}

func (r *Repository) CreatePasswordResetCode(ctx context.Context, email, codeHash string, expiresAt time.Time) error {
	_, _ = r.db.ExecContext(ctx, `UPDATE password_reset_codes SET consumed_at = NOW() WHERE email = $1 AND consumed_at IS NULL`, email)
	_, err := r.db.ExecContext(ctx, `INSERT INTO password_reset_codes (email, code_hash, expires_at) VALUES ($1, $2, $3)`, email, codeHash, expiresAt)
	return err
}

func (r *Repository) VerifyPasswordResetCode(ctx context.Context, email, codeHash, resetTokenHash string, now time.Time) error {
	const selectCode = `SELECT id, code_hash, expires_at, consumed_at, attempts FROM password_reset_codes WHERE email = $1 AND consumed_at IS NULL ORDER BY created_at DESC LIMIT 1`
	var id, storedHash string
	var expiresAt time.Time
	var consumed sql.NullTime
	var attempts int
	if err := r.db.QueryRowContext(ctx, selectCode, email).Scan(&id, &storedHash, &expiresAt, &consumed, &attempts); err != nil {
		return err
	}
	if attempts >= 5 || consumed.Valid || now.After(expiresAt) || storedHash != codeHash {
		_, _ = r.db.ExecContext(ctx, `UPDATE password_reset_codes SET attempts = attempts + 1 WHERE id = $1`, id)
		return ErrInvalidRegistrationState
	}
	_, err := r.db.ExecContext(ctx, `UPDATE password_reset_codes SET reset_token_hash = $2 WHERE id = $1`, id, resetTokenHash)
	return err
}

func (r *Repository) ResetPassword(ctx context.Context, email, resetTokenHash, passwordHash string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	var userID string
	if err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE email = $1 AND status IN ('approved', 'active')`, email).Scan(&userID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE user_credentials SET password_hash = $3, updated_at = NOW() WHERE user_id = $1 AND EXISTS (SELECT 1 FROM password_reset_codes WHERE email = $2 AND reset_token_hash = $4 AND consumed_at IS NULL AND expires_at > NOW())`, userID, email, passwordHash, resetTokenHash); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE password_credentials SET password_hash = $2, updated_at = NOW() WHERE user_id = $1`, userID, passwordHash); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE password_reset_codes SET consumed_at = NOW() WHERE email = $1 AND reset_token_hash = $2 AND consumed_at IS NULL`, email, resetTokenHash); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) UserCanAccess(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM users u
			WHERE u.id=$1
			  AND u.status IN ('approved', 'active')
			  AND u.deleted_at IS NULL
			  AND u.disabled_at IS NULL
			  AND (u.blocked_until IS NULL OR u.blocked_until < NOW())
			  AND NOT EXISTS (SELECT 1 FROM access_blocks ab WHERE ab.user_id=u.id AND ab.active=TRUE AND (ab.ends_at IS NULL OR ab.ends_at > NOW()))
		)
	`, userID).Scan(&ok)
	return ok, err
}

func (r *Repository) SaveAccountEmailChangeCode(ctx context.Context, userID, email, codeHash string, expiresAt time.Time) error {
	_, _ = r.db.ExecContext(ctx, `UPDATE email_verification_codes SET consumed_at = NOW() WHERE user_id=$1 AND purpose='account_email_change' AND consumed_at IS NULL`, userID)
	_, err := r.db.ExecContext(ctx, `INSERT INTO email_verification_codes (user_id, email, code_hash, expires_at, purpose) VALUES ($1,$2,$3,$4,'account_email_change')`, userID, email, codeHash, expiresAt)
	return err
}

func (r *Repository) VerifyAccountEmailChange(ctx context.Context, userID, email, codeHash string, now time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	var id, storedHash string
	var expiresAt time.Time
	var consumed sql.NullTime
	var attempts int
	if err = tx.QueryRowContext(ctx, `SELECT id, code_hash, expires_at, consumed_at, attempts FROM email_verification_codes WHERE user_id=$1 AND email=$2 AND purpose='account_email_change' AND consumed_at IS NULL ORDER BY created_at DESC LIMIT 1 FOR UPDATE`, userID, email).Scan(&id, &storedHash, &expiresAt, &consumed, &attempts); err != nil {
		return err
	}
	if attempts >= 5 || consumed.Valid || now.After(expiresAt) || storedHash != codeHash {
		_, _ = tx.ExecContext(ctx, `UPDATE email_verification_codes SET attempts=attempts+1 WHERE id=$1`, id)
		err = ErrInvalidRegistrationState
		return err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE users
		SET email=$2, updated_at=NOW()
		WHERE id=$1
		  AND deleted_at IS NULL
		  AND NOT EXISTS (
			SELECT 1 FROM users existing
			WHERE existing.email=$2
			  AND existing.id<>users.id
			  AND existing.deleted_at IS NULL
		  )
	`, userID, email)
	if err != nil {
		return err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		err = ErrDuplicateUser
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE email_verification_codes SET consumed_at=NOW() WHERE id=$1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) ChangePassword(ctx context.Context, userID, passwordHash string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	result, err := tx.ExecContext(ctx, `UPDATE user_credentials SET password_hash=$2, updated_at=NOW() WHERE user_id=$1`, userID, passwordHash)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		err = ErrUserNotFound
		return err
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO password_credentials (user_id, password_hash)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET password_hash=EXCLUDED.password_hash, updated_at=NOW()
	`, userID, passwordHash); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) AdminUpdateEmail(ctx context.Context, userID, email string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET email=$2, updated_at=NOW()
		WHERE id=$1
		  AND deleted_at IS NULL
		  AND NOT EXISTS (
			SELECT 1 FROM users existing
			WHERE existing.email=$2
			  AND existing.id<>users.id
			  AND existing.deleted_at IS NULL
		  )
	`, userID, email)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var exists bool
		if err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id=$1 AND deleted_at IS NULL)`, userID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrUserNotFound
		}
		return ErrDuplicateUser
	}
	return nil
}

func scanUser(row interface{ Scan(dest ...any) error }) (User, error) {
	var u User
	if err := row.Scan(&u.ID, &u.Email, &u.CPFHash, &u.CPFLast4, &u.FullName, &u.BirthDate, &u.Phone, &u.Area, &u.Status, &u.Role, &u.FaceEnrolled, &u.EmailVerifiedAt, &u.CreatedAt, &u.BlockedUntil, &u.DisabledAt, &u.DeletedAt); err != nil {
		return User{}, err
	}
	return u, nil
}

func (r *Repository) scanRegistration(row interface{ Scan(dest ...any) error }) (RegistrationRequest, error) {
	return scanRegistrationRow(row)
}

func scanRegistrationRow(row interface{ Scan(dest ...any) error }) (RegistrationRequest, error) {
	var item RegistrationRequest
	var embeddingJSON []byte
	if err := row.Scan(
		&item.ID,
		&item.RegistrationTokenHash,
		&item.FullName,
		&item.CPFHash,
		&item.CPFLast4,
		&item.CPFNormalized,
		&item.CPFDisplay,
		&item.BirthDate,
		&item.Phone,
		&item.PhoneNormalized,
		&item.PhoneDisplay,
		&item.ResponsibleFullName,
		&item.ResponsibleEmail,
		&item.ResponsibleCPF,
		&item.ResponsiblePhone,
		&item.Email,
		&item.PasswordHash,
		&item.Status,
		&item.EmailVerifiedAt,
		&item.FaceEnrolled,
		&item.FaceModel,
		&item.FaceDetectorBackend,
		&item.FaceDistanceMetric,
		&embeddingJSON,
		&item.RejectedReason,
		&item.ApprovedUserID,
		&item.ApprovedArea,
		&item.ReviewedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RegistrationRequest{}, ErrRegistrationNotFound
		}
		return RegistrationRequest{}, err
	}
	if len(embeddingJSON) > 0 {
		_ = json.Unmarshal(embeddingJSON, &item.FaceEmbedding)
	}
	return item, nil
}

func scanRegistrationRows(rows *sql.Rows) (RegistrationRequest, error) {
	return scanRegistrationRow(rows)
}

func scanFaceTemplate(row interface{ Scan(dest ...any) error }) (FaceTemplate, error) {
	var item FaceTemplate
	var embeddingJSON []byte
	if err := row.Scan(&item.ID, &item.UserID, &item.Model, &item.DetectorBackend, &item.DistanceMetric, &embeddingJSON, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return FaceTemplate{}, err
	}
	if err := json.Unmarshal(embeddingJSON, &item.Embedding); err != nil {
		return FaceTemplate{}, fmt.Errorf("decodificar template facial: %w", err)
	}
	return item, nil
}

func scanFaceTemplateRows(rows *sql.Rows) (FaceTemplate, error) { return scanFaceTemplate(rows) }
