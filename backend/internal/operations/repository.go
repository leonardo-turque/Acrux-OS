package operations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrForbidden = errors.New("acesso negado")
var ErrInvalidInput = errors.New("dados inválidos")
var ErrNotFound = errors.New("registro não encontrado")
var ErrConflict = errors.New("operação em conflito com o estado atual")
var ErrOpenSessionExists = errors.New("já existe jornada em andamento")

const (
	defaultUploadDir                = "uploads"
	defaultUploadMaxAttachments     = 10
	defaultUploadMaxAttachmentBytes = 2 * 1024 * 1024
)

type AttachmentStorageConfig struct {
	Dir                string
	MaxAttachments     int
	MaxAttachmentBytes int64
}

type RepositoryOption func(*Repository)

type Repository struct {
	db                *sql.DB
	attachmentStorage AttachmentStorageConfig
}

func NewRepository(db *sql.DB, opts ...RepositoryOption) *Repository {
	repo := &Repository{
		db:                db,
		attachmentStorage: defaultAttachmentStorageConfig(),
	}
	for _, opt := range opts {
		opt(repo)
	}
	repo.attachmentStorage = normalizeAttachmentStorageConfig(repo.attachmentStorage)
	return repo
}

func WithAttachmentStorage(dir string, maxAttachments int, maxAttachmentBytes int64) RepositoryOption {
	return func(repo *Repository) {
		repo.attachmentStorage = AttachmentStorageConfig{
			Dir:                dir,
			MaxAttachments:     maxAttachments,
			MaxAttachmentBytes: maxAttachmentBytes,
		}
	}
}

func defaultAttachmentStorageConfig() AttachmentStorageConfig {
	return AttachmentStorageConfig{
		Dir:                defaultUploadDir,
		MaxAttachments:     defaultUploadMaxAttachments,
		MaxAttachmentBytes: defaultUploadMaxAttachmentBytes,
	}
}

func normalizeAttachmentStorageConfig(cfg AttachmentStorageConfig) AttachmentStorageConfig {
	if strings.TrimSpace(cfg.Dir) == "" {
		cfg.Dir = defaultUploadDir
	}
	if cfg.MaxAttachments <= 0 {
		cfg.MaxAttachments = defaultUploadMaxAttachments
	}
	if cfg.MaxAttachmentBytes <= 0 {
		cfg.MaxAttachmentBytes = defaultUploadMaxAttachmentBytes
	}
	return cfg
}

type Area struct{ ID, Slug, Name string }
type UserArea struct {
	Area
	IsManager bool
}
type UserSummary struct {
	ID, FullName, Email, Phone, Status string
	Areas                              []UserArea
	HoursWorked                        float64 `json:"hours_worked"`
	MinimumHours                       float64 `json:"minimum_hours"`
	HoursBalance                       float64 `json:"hours_balance"`
	HoursMissing                       float64 `json:"hours_missing"`
	RequirementStatus                  string  `json:"requirement_status"`
}
type Event struct {
	ID, Title, Description, AreaID, AreaSlug, AreaName, CreatedByUserID, CreatedByName string
	EventType, TargetType, TargetUserID, Location, MeetingURL, Status                  string
	StartsAt                                                                           time.Time
	EndsAt                                                                             sql.NullTime
	Assignees                                                                          []UserSummary
}
type EventParticipant struct {
	UserID, FullName, Email, Status, AttendanceSource, AttendanceEntryID, Notes string
	CheckedInAt, CheckedOutAt                                                   sql.NullTime
	Live                                                                        bool
	PresenceMinutes                                                             float64
}
type EventAttendanceReport struct {
	Event                  Event              `json:"event"`
	TotalInvited           int                `json:"total_invited"`
	TotalAttended          int                `json:"total_attended"`
	TotalMissed            int                `json:"total_missed"`
	TotalExcused           int                `json:"total_excused"`
	LivePresent            int                `json:"live_present"`
	AttendancePercent      float64            `json:"attendance_percent"`
	TotalPresenceMinutes   float64            `json:"total_presence_minutes"`
	AveragePresenceMinutes float64            `json:"average_presence_minutes"`
	Criteria               string             `json:"criteria"`
	Participants           []EventParticipant `json:"participants"`
}
type EventParticipantUpdateInput struct {
	Status string
	Notes  string
}
type RequiredSchedule struct {
	ID, AreaID, AreaSlug, AreaName, UserID string
	Weekday                                int
	StartTime, EndTime                     string
	Scope                                  string
}
type WorkSession struct {
	ID, UserID, AreaID, AreaSlug, AreaName, Status string
	StartedAt                                      time.Time
	EndedAt                                        sql.NullTime
	StartVerifiedByFace, EndVerifiedByFace         bool
	ReportText                                     sql.NullString
	DurationHours                                  float64
	Links                                          []ReportLink
	Attachments                                    []Attachment
	Adjustments                                    []Adjustment
}
type ReportLink struct {
	ID            string    `json:"id"`
	WorkSessionID string    `json:"work_session_id"`
	URL           string    `json:"url"`
	CreatedAt     time.Time `json:"created_at"`
}
type Attachment struct {
	ID            string    `json:"id"`
	WorkSessionID string    `json:"work_session_id"`
	FileName      string    `json:"file_name"`
	MimeType      string    `json:"mime_type"`
	StoragePath   string    `json:"storage_path"`
	Size          int64     `json:"size"`
	CreatedAt     time.Time `json:"created_at"`
}
type Adjustment struct {
	ID                string         `json:"id"`
	WorkSessionID     string         `json:"work_session_id"`
	RequestedByUserID string         `json:"requested_by_user_id"`
	AreaID            string         `json:"area_id"`
	AreaName          string         `json:"area_name"`
	RequestedByName   string         `json:"requested_by_name"`
	Reason            string         `json:"reason"`
	Status            string         `json:"status"`
	ReviewNote        string         `json:"review_note"`
	RequestedStartAt  time.Time      `json:"requested_started_at"`
	RequestedEndAt    sql.NullTime   `json:"requested_finished_at"`
	ReviewedByUserID  sql.NullString `json:"reviewed_by_user_id"`
	ReviewedAt        sql.NullTime   `json:"reviewed_at"`
}

func (a Adjustment) MarshalJSON() ([]byte, error) {
	requestedEnd := any(nil)
	if a.RequestedEndAt.Valid {
		requestedEnd = a.RequestedEndAt.Time.UTC().Format(time.RFC3339)
	}
	reviewedBy := any(nil)
	if a.ReviewedByUserID.Valid {
		reviewedBy = a.ReviewedByUserID.String
	}
	reviewedAt := any(nil)
	if a.ReviewedAt.Valid {
		reviewedAt = a.ReviewedAt.Time.UTC().Format(time.RFC3339)
	}
	return json.Marshal(struct {
		ID                  string `json:"id"`
		WorkSessionID       string `json:"work_session_id"`
		RequestedByUserID   string `json:"requested_by_user_id"`
		AreaID              string `json:"area_id"`
		AreaName            string `json:"area_name"`
		RequestedByName     string `json:"requested_by_name"`
		Reason              string `json:"reason"`
		Status              string `json:"status"`
		ReviewNote          string `json:"review_note"`
		RequestedStartedAt  string `json:"requested_started_at"`
		RequestedFinishedAt any    `json:"requested_finished_at"`
		ReviewedByUserID    any    `json:"reviewed_by_user_id"`
		ReviewedAt          any    `json:"reviewed_at"`
	}{
		ID: a.ID, WorkSessionID: a.WorkSessionID, RequestedByUserID: a.RequestedByUserID, AreaID: a.AreaID,
		AreaName: a.AreaName, RequestedByName: a.RequestedByName, Reason: a.Reason, Status: a.Status, ReviewNote: a.ReviewNote,
		RequestedStartedAt: a.RequestedStartAt.UTC().Format(time.RFC3339), RequestedFinishedAt: requestedEnd,
		ReviewedByUserID: reviewedBy, ReviewedAt: reviewedAt,
	})
}

func (e Event) MarshalJSON() ([]byte, error) {
	endsAt := any(nil)
	if e.EndsAt.Valid {
		endsAt = e.EndsAt.Time.UTC().Format(time.RFC3339)
	}
	targetUserID := any(nil)
	if e.TargetUserID != "" {
		targetUserID = e.TargetUserID
	}
	meetingURL := any(nil)
	if e.MeetingURL != "" {
		meetingURL = e.MeetingURL
	}
	return json.Marshal(struct {
		ID              string        `json:"id"`
		Title           string        `json:"title"`
		Description     string        `json:"description"`
		AreaID          string        `json:"area_id"`
		AreaSlug        string        `json:"area_slug"`
		AreaName        string        `json:"area_name"`
		CreatedByUserID string        `json:"created_by_user_id"`
		CreatedByName   string        `json:"created_by_name"`
		EventType       string        `json:"event_type"`
		TargetType      string        `json:"target_type"`
		TargetUserID    any           `json:"target_user_id"`
		StartsAt        string        `json:"starts_at"`
		EndsAt          any           `json:"ends_at"`
		Location        string        `json:"location"`
		MeetingURL      any           `json:"meeting_url"`
		Status          string        `json:"status"`
		Assignees       []UserSummary `json:"assignees"`
	}{
		ID: e.ID, Title: e.Title, Description: e.Description, AreaID: e.AreaID, AreaSlug: e.AreaSlug, AreaName: e.AreaName,
		CreatedByUserID: e.CreatedByUserID, CreatedByName: e.CreatedByName, EventType: e.EventType, TargetType: e.TargetType,
		TargetUserID: targetUserID, StartsAt: e.StartsAt.UTC().Format(time.RFC3339), EndsAt: endsAt, Location: e.Location,
		MeetingURL: meetingURL, Status: e.Status, Assignees: e.Assignees,
	})
}

func (p EventParticipant) MarshalJSON() ([]byte, error) {
	checkedInAt := any(nil)
	if p.CheckedInAt.Valid {
		checkedInAt = p.CheckedInAt.Time.UTC().Format(time.RFC3339)
	}
	checkedOutAt := any(nil)
	if p.CheckedOutAt.Valid {
		checkedOutAt = p.CheckedOutAt.Time.UTC().Format(time.RFC3339)
	}
	attendanceEntryID := any(nil)
	if p.AttendanceEntryID != "" {
		attendanceEntryID = p.AttendanceEntryID
	}
	return json.Marshal(struct {
		UserID            string  `json:"user_id"`
		FullName          string  `json:"full_name"`
		Email             string  `json:"email"`
		Status            string  `json:"status"`
		AttendanceSource  string  `json:"attendance_source"`
		AttendanceEntryID any     `json:"attendance_entry_id"`
		CheckedInAt       any     `json:"checked_in_at"`
		CheckedOutAt      any     `json:"checked_out_at"`
		Notes             string  `json:"notes"`
		Live              bool    `json:"live"`
		PresenceMinutes   float64 `json:"presence_minutes"`
	}{
		UserID: p.UserID, FullName: p.FullName, Email: p.Email, Status: p.Status, AttendanceSource: p.AttendanceSource,
		AttendanceEntryID: attendanceEntryID, CheckedInAt: checkedInAt, CheckedOutAt: checkedOutAt, Notes: p.Notes,
		Live: p.Live, PresenceMinutes: p.PresenceMinutes,
	})
}

type ReportExportRow struct {
	MemberName  string
	MemberEmail string
	AreaName    string
	StartedAt   time.Time
	EndedAt     sql.NullTime
	Status      string
	Hours       float64
	ReportText  sql.NullString
}

type EventInput struct {
	Title, Description, AreaID, EventType, TargetType, TargetUserID, Location, MeetingURL string
	StartsAt                                                                              time.Time
	EndsAt                                                                                sql.NullTime
	AssigneeIDs                                                                           []string
}
type ScheduleInput struct {
	AreaID, UserID     string
	Weekday            int
	StartTime, EndTime string
}
type AdjustmentInput struct {
	WorkSessionID, AreaID, Reason string
	RequestedStartAt              time.Time
	RequestedEndAt                sql.NullTime
}
type FinishWorkSessionInput struct {
	AreaID      string
	ReportText  string
	Links       []string
	Attachments []AttachmentInput
}
type AttachmentInput struct {
	FileName   string `json:"file_name"`
	MimeType   string `json:"mime_type"`
	Size       int64  `json:"size"`
	DataBase64 string `json:"data_base64"`
}
type ActivityDay struct {
	Date         string  `json:"date"`
	TotalHours   float64 `json:"total_hours"`
	EntriesCount int     `json:"entries_count"`
	Intensity    int     `json:"intensity"`
}

func (s WorkSession) MarshalJSON() ([]byte, error) {
	endedAt := any(nil)
	if s.EndedAt.Valid {
		endedAt = s.EndedAt.Time.UTC().Format(time.RFC3339)
	}
	reportText := ""
	if s.ReportText.Valid {
		reportText = s.ReportText.String
	}
	return json.Marshal(struct {
		ID                  string       `json:"id"`
		UserID              string       `json:"user_id"`
		AreaID              string       `json:"area_id"`
		AreaSlug            string       `json:"area_slug"`
		AreaName            string       `json:"area_name"`
		Status              string       `json:"status"`
		StartedAt           string       `json:"started_at"`
		EndedAt             any          `json:"ended_at"`
		StartVerifiedByFace bool         `json:"start_verified_by_face"`
		EndVerifiedByFace   bool         `json:"end_verified_by_face"`
		ReportText          string       `json:"report_text"`
		DurationHours       float64      `json:"duration_hours"`
		Links               []ReportLink `json:"links"`
		Attachments         []Attachment `json:"attachments"`
		Adjustments         []Adjustment `json:"adjustments"`
	}{
		ID: s.ID, UserID: s.UserID, AreaID: s.AreaID, AreaSlug: s.AreaSlug, AreaName: s.AreaName, Status: s.Status,
		StartedAt: s.StartedAt.UTC().Format(time.RFC3339), EndedAt: endedAt,
		StartVerifiedByFace: s.StartVerifiedByFace, EndVerifiedByFace: s.EndVerifiedByFace, ReportText: reportText,
		DurationHours: s.DurationHours, Links: s.Links, Attachments: s.Attachments, Adjustments: s.Adjustments,
	})
}

func (r *Repository) ListAreas(ctx context.Context) ([]Area, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, slug, name FROM team_areas WHERE slug IN ('programacao','projetos','engenharia','gestao','social_media','prototipagem_3d') ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Area{}
	for rows.Next() {
		var a Area
		if err := rows.Scan(&a.ID, &a.Slug, &a.Name); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) ListAreasForActor(ctx context.Context, actorID string, admin bool) ([]Area, error) {
	if admin {
		return r.ListAreas(ctx)
	}
	allAreas, err := r.CanAccessAllAreas(ctx, actorID, admin)
	if err != nil {
		return nil, err
	}
	if allAreas {
		return r.ListAreas(ctx)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT a.id, a.slug, a.name
		FROM user_area_assignments ua
		JOIN team_areas a ON a.id = ua.area_id
		WHERE ua.user_id = $1
		  AND ua.deleted_at IS NULL
		  AND a.slug IN ('programacao','projetos','engenharia','gestao','social_media','prototipagem_3d')
		ORDER BY a.name
	`, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Area{}
	for rows.Next() {
		var a Area
		if err := rows.Scan(&a.ID, &a.Slug, &a.Name); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) ListManagedAreasForActor(ctx context.Context, actorID string, admin bool) ([]Area, error) {
	if admin {
		return r.ListAreas(ctx)
	}
	allAreas, err := r.CanAccessAllAreas(ctx, actorID, admin)
	if err != nil {
		return nil, err
	}
	if allAreas {
		return r.ListAreas(ctx)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT a.id, a.slug, a.name
		FROM team_areas a
		WHERE a.slug IN ('programacao','projetos','engenharia','gestao','social_media','prototipagem_3d')
		  AND (
		    EXISTS (
		      SELECT 1 FROM user_manager_assignments uma
		      WHERE uma.user_id=$1 AND uma.area_id=a.id AND uma.deleted_at IS NULL
		    )
		    OR EXISTS (
		      SELECT 1 FROM user_area_assignments ua
		      WHERE ua.user_id=$1 AND ua.area_id=a.id AND ua.is_manager=TRUE AND ua.deleted_at IS NULL
		    )
		  )
		ORDER BY a.name
	`, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Area{}
	for rows.Next() {
		var a Area
		if err := rows.Scan(&a.ID, &a.Slug, &a.Name); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) UserAreas(ctx context.Context, userID string) ([]UserArea, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.slug, a.name,
		       EXISTS (
		         SELECT 1
		         FROM user_manager_assignments uma
		         WHERE uma.user_id = ua.user_id
		           AND uma.area_id = ua.area_id
		           AND uma.deleted_at IS NULL
		       ) OR ua.is_manager
		FROM user_area_assignments ua
		JOIN team_areas a ON a.id=ua.area_id
		WHERE ua.user_id=$1 AND ua.deleted_at IS NULL
		ORDER BY a.name
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UserArea{}
	for rows.Next() {
		var a UserArea
		if err := rows.Scan(&a.ID, &a.Slug, &a.Name, &a.IsManager); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) IsManagerForArea(ctx context.Context, userID, areaID string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM user_manager_assignments
			WHERE user_id=$1 AND area_id=$2 AND deleted_at IS NULL
		) OR EXISTS (
			SELECT 1 FROM user_area_assignments
			WHERE user_id=$1 AND area_id=$2 AND is_manager=TRUE AND deleted_at IS NULL
		)
	`, userID, areaID).Scan(&ok)
	return ok, err
}

func (r *Repository) IsManagementAreaMember(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM users u
			LEFT JOIN user_area_assignments ua ON ua.user_id=u.id AND ua.deleted_at IS NULL
			LEFT JOIN team_areas a ON a.id=ua.area_id
			WHERE u.id=$1
			  AND u.deleted_at IS NULL
			  AND u.disabled_at IS NULL
			  AND (
			    lower(COALESCE(a.slug, '')) = 'gestao'
			    OR lower(COALESCE(u.area, '')) IN ('gestao', 'gestão') OR lower(COALESCE(u.area, '')) LIKE 'gestao%' OR lower(COALESCE(u.area, '')) LIKE 'gestão%'
			    OR lower(COALESCE(a.name, '')) IN ('gestao', 'gestão') OR lower(COALESCE(a.name, '')) LIKE 'gestao%' OR lower(COALESCE(a.name, '')) LIKE 'gestão%'
			  )
		)
	`, userID).Scan(&ok)
	return ok, err
}

func (r *Repository) CanAccessAllAreas(ctx context.Context, userID string, admin bool) (bool, error) {
	if admin {
		return true, nil
	}
	return r.IsManagementAreaMember(ctx, userID)
}

func (r *Repository) CanManageArea(ctx context.Context, userID, areaID string, admin bool) (bool, error) {
	if admin {
		return true, nil
	}
	allAreas, err := r.CanAccessAllAreas(ctx, userID, admin)
	if err != nil || allAreas {
		return allAreas, err
	}
	return r.IsManagerForArea(ctx, userID, areaID)
}

func (r *Repository) CanViewFinance(ctx context.Context, actorID string, admin bool) (bool, error) {
	if admin {
		return true, nil
	}
	return strings.TrimSpace(actorID) != "", nil
}

func (r *Repository) CanManageFinance(ctx context.Context, actorID string, admin bool) (bool, error) {
	if admin {
		return true, nil
	}
	return r.IsManagementAreaMember(ctx, actorID)
}

func (r *Repository) UserInArea(ctx context.Context, userID, areaID string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM user_area_assignments WHERE user_id=$1 AND area_id=$2 AND deleted_at IS NULL)`, userID, areaID).Scan(&ok)
	return ok, err
}

func (r *Repository) UserExists(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id=$1 AND deleted_at IS NULL)`, userID).Scan(&ok)
	return ok, err
}

func (r *Repository) AreaExists(ctx context.Context, areaID string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM team_areas WHERE id=$1)`, areaID).Scan(&ok)
	return ok, err
}

func (r *Repository) AreaMembers(ctx context.Context, actorID, areaID string, admin bool) ([]UserSummary, error) {
	if !admin {
		ok, err := r.CanManageArea(ctx, actorID, areaID, admin)
		if err != nil || !ok {
			return nil, ErrForbidden
		}
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT u.id,u.full_name,u.email,u.phone,u.status,
		       COALESCE(SUM(CASE
		         WHEN ws.status IN ('completed','adjusted')
		          AND ws.ended_at IS NOT NULL
		          AND ws.ended_at > ws.started_at
		          AND ws.area_id = $1
		          AND ws.started_at >= date_trunc('week', NOW() AT TIME ZONE 'America/Sao_Paulo') AT TIME ZONE 'America/Sao_Paulo'
		         THEN EXTRACT(EPOCH FROM (ws.ended_at - ws.started_at))/3600
		         ELSE 0
		       END), 0) AS hours_worked,
		       COALESCE(req.minimum_hours, 0) AS minimum_hours
		FROM users u
		JOIN user_area_assignments ua ON ua.user_id=u.id
		LEFT JOIN work_sessions ws ON ws.user_id=u.id
		LEFT JOIN area_member_hour_requirements req ON req.user_id=u.id AND req.area_id=$1 AND req.period='weekly' AND req.deleted_at IS NULL
		WHERE ua.area_id=$1 AND ua.deleted_at IS NULL AND u.deleted_at IS NULL
		GROUP BY u.id,u.full_name,u.email,u.phone,u.status,req.minimum_hours
		ORDER BY u.full_name
		LIMIT 300
	`, areaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UserSummary{}
	for rows.Next() {
		var u UserSummary
		if err := rows.Scan(&u.ID, &u.FullName, &u.Email, &u.Phone, &u.Status, &u.HoursWorked, &u.MinimumHours); err != nil {
			return nil, err
		}
		u.HoursBalance = u.HoursWorked - u.MinimumHours
		if u.HoursBalance < 0 {
			u.HoursMissing = -u.HoursBalance
			u.RequirementStatus = "behind"
		} else {
			u.RequirementStatus = "ok"
		}
		areas, _ := r.UserAreas(ctx, u.ID)
		u.Areas = areas
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *Repository) CreateEvent(ctx context.Context, actorID string, admin bool, input EventInput) (Event, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.TargetType = strings.TrimSpace(input.TargetType)
	input.TargetUserID = strings.TrimSpace(input.TargetUserID)
	input.Location = strings.TrimSpace(input.Location)
	input.MeetingURL = strings.TrimSpace(input.MeetingURL)
	if input.Title == "" || input.AreaID == "" || input.StartsAt.IsZero() || !input.EndsAt.Valid || !input.EndsAt.Time.After(input.StartsAt) {
		return Event{}, ErrInvalidInput
	}
	if input.TargetType == "" {
		if input.EventType == "individual" || len(input.AssigneeIDs) == 1 {
			input.TargetType = "member"
		} else {
			input.TargetType = "area"
		}
	}
	if input.TargetType != "area" && input.TargetType != "member" {
		return Event{}, ErrInvalidInput
	}
	if input.EventType == "" {
		if input.TargetType == "member" {
			input.EventType = "individual"
		} else {
			input.EventType = "team"
		}
	}
	if input.EventType != "team" && input.EventType != "individual" && input.EventType != "mixed" {
		return Event{}, ErrInvalidInput
	}
	areaExists, err := r.AreaExists(ctx, input.AreaID)
	if err != nil {
		return Event{}, err
	}
	if !areaExists {
		return Event{}, ErrInvalidInput
	}
	canManageArea, err := r.CanManageArea(ctx, actorID, input.AreaID, admin)
	if err != nil {
		return Event{}, err
	}
	if !canManageArea {
		return Event{}, ErrForbidden
	}
	allAreas := false
	if !admin {
		allAreas, err = r.CanAccessAllAreas(ctx, actorID, admin)
		if err != nil {
			return Event{}, err
		}
	}
	participantIDs := []string{}
	if input.TargetType == "member" {
		if input.TargetUserID == "" && len(input.AssigneeIDs) == 1 {
			input.TargetUserID = input.AssigneeIDs[0]
		}
		if input.TargetUserID == "" {
			return Event{}, ErrInvalidInput
		}
		var ok bool
		var err error
		if admin || allAreas {
			ok, err = r.UserExists(ctx, input.TargetUserID)
		} else {
			ok, err = r.UserInArea(ctx, input.TargetUserID, input.AreaID)
		}
		if err != nil || !ok {
			return Event{}, ErrForbidden
		}
		participantIDs = append(participantIDs, input.TargetUserID)
	} else {
		rows, err := r.db.QueryContext(ctx, `
			SELECT u.id::text
			FROM users u
			JOIN user_area_assignments ua ON ua.user_id=u.id
			WHERE ua.area_id=$1 AND ua.deleted_at IS NULL AND u.deleted_at IS NULL
			ORDER BY u.full_name
		`, input.AreaID)
		if err != nil {
			return Event{}, err
		}
		defer rows.Close()
		for rows.Next() {
			var userID string
			if err := rows.Scan(&userID); err != nil {
				return Event{}, err
			}
			participantIDs = append(participantIDs, userID)
		}
		if err := rows.Err(); err != nil {
			return Event{}, err
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Event{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	var id string
	targetUserID := sql.NullString{String: input.TargetUserID, Valid: input.TargetUserID != ""}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO calendar_events (title,description,area_id,created_by_user_id,target_type,target_user_id,starts_at,ends_at,location,meeting_url,status,event_type)
		VALUES ($1,$2,$3,NULLIF($4,'00000000-0000-0000-0000-000000000000')::uuid,$5,$6::uuid,$7,$8,$9,NULLIF($10,''),'active',$11)
		RETURNING id
	`, input.Title, input.Description, input.AreaID, actorID, input.TargetType, targetUserID, input.StartsAt, input.EndsAt, input.Location, input.MeetingURL, input.EventType).Scan(&id)
	if err != nil {
		return Event{}, err
	}
	for _, uid := range participantIDs {
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO calendar_event_assignees (event_id,user_id,area_id,status,attendance_source)
			VALUES ($1,$2,$3,'invited','system')
			ON CONFLICT (event_id,user_id) DO NOTHING
		`, id, uid, input.AreaID); err != nil {
			return Event{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Event{}, err
	}
	_ = r.Audit(ctx, "user", actorID, "calendar_event.created", "calendar_event", id, "", map[string]any{"area_id": input.AreaID})
	return r.GetEvent(ctx, actorID, admin, id)
}

func (r *Repository) UpdateEvent(ctx context.Context, actorID string, admin bool, id string, input EventInput) (Event, error) {
	current, err := r.GetManagerEvent(ctx, actorID, admin, id)
	if err != nil {
		return Event{}, err
	}
	input.Title = strings.TrimSpace(input.Title)
	input.TargetType = strings.TrimSpace(input.TargetType)
	input.TargetUserID = strings.TrimSpace(input.TargetUserID)
	input.Location = strings.TrimSpace(input.Location)
	input.MeetingURL = strings.TrimSpace(input.MeetingURL)
	if input.Title == "" || input.AreaID == "" || input.StartsAt.IsZero() || !input.EndsAt.Valid || !input.EndsAt.Time.After(input.StartsAt) {
		return Event{}, ErrInvalidInput
	}
	if input.TargetType != "area" && input.TargetType != "member" {
		return Event{}, ErrInvalidInput
	}
	canManageArea, err := r.CanManageArea(ctx, actorID, input.AreaID, admin)
	if err != nil {
		return Event{}, err
	}
	if !canManageArea {
		return Event{}, ErrForbidden
	}
	allAreas := false
	if !admin {
		allAreas, err = r.CanAccessAllAreas(ctx, actorID, admin)
		if err != nil {
			return Event{}, err
		}
	}
	areaExists, err := r.AreaExists(ctx, input.AreaID)
	if err != nil {
		return Event{}, err
	}
	if !areaExists {
		return Event{}, ErrInvalidInput
	}
	participantIDs := []string{}
	if input.TargetType == "member" {
		if input.TargetUserID == "" {
			return Event{}, ErrInvalidInput
		}
		var ok bool
		if admin || allAreas {
			ok, err = r.UserExists(ctx, input.TargetUserID)
		} else {
			ok, err = r.UserInArea(ctx, input.TargetUserID, input.AreaID)
		}
		if err != nil || !ok {
			return Event{}, ErrForbidden
		}
		participantIDs = append(participantIDs, input.TargetUserID)
	} else {
		rows, err := r.db.QueryContext(ctx, `
			SELECT u.id::text
			FROM users u
			JOIN user_area_assignments ua ON ua.user_id=u.id
			WHERE ua.area_id=$1 AND ua.deleted_at IS NULL AND u.deleted_at IS NULL
			ORDER BY u.full_name
		`, input.AreaID)
		if err != nil {
			return Event{}, err
		}
		defer rows.Close()
		for rows.Next() {
			var userID string
			if err := rows.Scan(&userID); err != nil {
				return Event{}, err
			}
			participantIDs = append(participantIDs, userID)
		}
		if err := rows.Err(); err != nil {
			return Event{}, err
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Event{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	eventType := "team"
	if input.TargetType == "member" {
		eventType = "individual"
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE calendar_events
		SET title=$2,description=$3,area_id=$4,target_type=$5,target_user_id=$6::uuid,
		    starts_at=$7,ends_at=$8,location=$9,meeting_url=NULLIF($10,''),event_type=$11,updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL
	`, id, input.Title, input.Description, input.AreaID, input.TargetType, sql.NullString{String: input.TargetUserID, Valid: input.TargetUserID != ""}, input.StartsAt, input.EndsAt, input.Location, input.MeetingURL, eventType)
	if err != nil {
		return Event{}, err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return Event{}, ErrNotFound
	}
	if current.AreaID != input.AreaID || current.TargetType != input.TargetType || current.TargetUserID != input.TargetUserID {
		if _, err = tx.ExecContext(ctx, `DELETE FROM calendar_event_assignees WHERE event_id=$1`, id); err != nil {
			return Event{}, err
		}
		for _, uid := range participantIDs {
			if _, err = tx.ExecContext(ctx, `
				INSERT INTO calendar_event_assignees (event_id,user_id,area_id,status,attendance_source)
				VALUES ($1,$2,$3,'invited','system')
				ON CONFLICT (event_id,user_id) DO NOTHING
			`, id, uid, input.AreaID); err != nil {
				return Event{}, err
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return Event{}, err
	}
	committed = true
	_ = r.Audit(ctx, "user", actorID, "calendar_event.updated", "calendar_event", id, "", map[string]any{"area_id": input.AreaID})
	return r.GetManagerEvent(ctx, actorID, admin, id)
}

func (r *Repository) GetEvent(ctx context.Context, actorID string, admin bool, id string) (Event, error) {
	items, err := r.ListEvents(ctx, actorID, admin, "", "", "", "", id)
	if err != nil {
		return Event{}, err
	}
	if len(items) == 0 {
		return Event{}, ErrNotFound
	}
	return items[0], nil
}

func (r *Repository) ListEvents(ctx context.Context, actorID string, admin bool, areaID, memberID, from, to, eventID string) ([]Event, error) {
	args := []any{actorID, admin, areaID, memberID, from, to, eventID}
	rows, err := r.db.QueryContext(ctx, `
		SELECT e.id,e.title,e.description,e.area_id,a.slug,a.name,COALESCE(e.created_by_user_id::text,''),COALESCE(u.full_name,''),
		       e.event_type,e.target_type,COALESCE(e.target_user_id::text,''),e.starts_at,e.ends_at,e.location,COALESCE(e.meeting_url,''),e.status
		FROM calendar_events e
		JOIN team_areas a ON a.id=e.area_id
		LEFT JOIN users u ON u.id=e.created_by_user_id
		WHERE e.deleted_at IS NULL
		  AND ($7='' OR e.id::text=$7)
		  AND ($3='' OR e.area_id::text=$3)
		  AND ($5='' OR e.starts_at >= $5::timestamptz)
		  AND ($6='' OR e.starts_at <= $6::timestamptz)
		  AND (
		    $2::bool
		    OR EXISTS (
		      SELECT 1
		      FROM users pu
		      LEFT JOIN user_area_assignments pua ON pua.user_id=pu.id AND pua.deleted_at IS NULL
		      LEFT JOIN team_areas pa ON pa.id=pua.area_id
		      WHERE pu.id=$1::uuid
		        AND pu.deleted_at IS NULL
		        AND pu.disabled_at IS NULL
		        AND (lower(COALESCE(pa.slug,''))='gestao' OR lower(COALESCE(pu.area,'')) IN ('gestao','gestão') OR lower(COALESCE(pu.area,'')) LIKE 'gestao%' OR lower(COALESCE(pu.area,'')) LIKE 'gestão%' OR lower(COALESCE(pa.name,'')) IN ('gestao','gestão') OR lower(COALESCE(pa.name,'')) LIKE 'gestao%' OR lower(COALESCE(pa.name,'')) LIKE 'gestão%')
		    )
		    OR EXISTS (
		      SELECT 1 FROM user_area_assignments ua
		      WHERE ua.user_id=$1::uuid AND ua.area_id=e.area_id AND ua.deleted_at IS NULL AND e.target_type='area'
		    )
		    OR EXISTS (SELECT 1 FROM calendar_event_assignees ea WHERE ea.event_id=e.id AND ea.user_id=$1::uuid)
		  )
		  AND ($4='' OR EXISTS (SELECT 1 FROM calendar_event_assignees ea WHERE ea.event_id=e.id AND ea.user_id::text=$4))
		ORDER BY e.starts_at ASC LIMIT 500`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Title, &e.Description, &e.AreaID, &e.AreaSlug, &e.AreaName, &e.CreatedByUserID, &e.CreatedByName, &e.EventType, &e.TargetType, &e.TargetUserID, &e.StartsAt, &e.EndsAt, &e.Location, &e.MeetingURL, &e.Status); err != nil {
			return nil, err
		}
		assignees, _ := r.eventAssignees(ctx, e.ID)
		e.Assignees = assignees
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) HasManagedArea(ctx context.Context, actorID string, admin bool) (bool, error) {
	if admin {
		return true, nil
	}
	allAreas, err := r.CanAccessAllAreas(ctx, actorID, admin)
	if err != nil || allAreas {
		return allAreas, err
	}
	areas, err := r.UserAreas(ctx, actorID)
	if err != nil {
		return false, err
	}
	for _, area := range areas {
		if area.IsManager {
			return true, nil
		}
	}
	return false, nil
}

func (r *Repository) ListManagerEvents(ctx context.Context, actorID string, admin bool) ([]Event, error) {
	ok, err := r.HasManagedArea(ctx, actorID, admin)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrForbidden
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT e.id,e.title,e.description,e.area_id,a.slug,a.name,COALESCE(e.created_by_user_id::text,''),COALESCE(u.full_name,''),
		       e.event_type,e.target_type,COALESCE(e.target_user_id::text,''),e.starts_at,e.ends_at,e.location,COALESCE(e.meeting_url,''),e.status
		FROM calendar_events e
		JOIN team_areas a ON a.id=e.area_id
		LEFT JOIN users u ON u.id=e.created_by_user_id
		WHERE e.deleted_at IS NULL
		  AND (
		    $2::bool
		    OR EXISTS (
		      SELECT 1
		      FROM users pu
		      LEFT JOIN user_area_assignments pua ON pua.user_id=pu.id AND pua.deleted_at IS NULL
		      LEFT JOIN team_areas pa ON pa.id=pua.area_id
		      WHERE pu.id=$1::uuid
		        AND pu.deleted_at IS NULL
		        AND pu.disabled_at IS NULL
		        AND (lower(COALESCE(pa.slug,''))='gestao' OR lower(COALESCE(pu.area,'')) IN ('gestao','gestão') OR lower(COALESCE(pu.area,'')) LIKE 'gestao%' OR lower(COALESCE(pu.area,'')) LIKE 'gestão%' OR lower(COALESCE(pa.name,'')) IN ('gestao','gestão') OR lower(COALESCE(pa.name,'')) LIKE 'gestao%' OR lower(COALESCE(pa.name,'')) LIKE 'gestão%')
		    )
		    OR EXISTS (SELECT 1 FROM user_manager_assignments uma WHERE uma.user_id=$1::uuid AND uma.area_id=e.area_id AND uma.deleted_at IS NULL)
		    OR EXISTS (SELECT 1 FROM user_area_assignments ua WHERE ua.user_id=$1::uuid AND ua.area_id=e.area_id AND ua.is_manager=TRUE AND ua.deleted_at IS NULL)
		  )
		ORDER BY e.starts_at DESC LIMIT 500
	`, actorID, admin)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Title, &e.Description, &e.AreaID, &e.AreaSlug, &e.AreaName, &e.CreatedByUserID, &e.CreatedByName, &e.EventType, &e.TargetType, &e.TargetUserID, &e.StartsAt, &e.EndsAt, &e.Location, &e.MeetingURL, &e.Status); err != nil {
			return nil, err
		}
		assignees, _ := r.eventAssignees(ctx, e.ID)
		e.Assignees = assignees
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repository) GetManagerEvent(ctx context.Context, actorID string, admin bool, id string) (Event, error) {
	event, err := r.GetEvent(ctx, actorID, true, id)
	if err != nil {
		return Event{}, err
	}
	if !admin {
		ok, err := r.CanManageArea(ctx, actorID, event.AreaID, admin)
		if err != nil || !ok {
			return Event{}, ErrForbidden
		}
	}
	return event, nil
}

func (r *Repository) EventAttendanceReport(ctx context.Context, actorID string, admin bool, id string) (EventAttendanceReport, error) {
	event, err := r.GetManagerEvent(ctx, actorID, admin, id)
	if err != nil {
		return EventAttendanceReport{}, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT ea.user_id::text,u.full_name,u.email,ea.status,ea.attendance_source,COALESCE(ea.attendance_entry_id::text,''),
		       ea.checked_in_at,ea.checked_out_at,COALESCE(ea.notes,'')
		FROM calendar_event_assignees ea
		JOIN users u ON u.id=ea.user_id
		WHERE ea.event_id=$1
		ORDER BY u.full_name
	`, id)
	if err != nil {
		return EventAttendanceReport{}, err
	}
	defer rows.Close()
	participants := []EventParticipant{}
	for rows.Next() {
		var p EventParticipant
		if err := rows.Scan(&p.UserID, &p.FullName, &p.Email, &p.Status, &p.AttendanceSource, &p.AttendanceEntryID, &p.CheckedInAt, &p.CheckedOutAt, &p.Notes); err != nil {
			return EventAttendanceReport{}, err
		}
		if p.AttendanceSource != "manual" && event.Status != "cancelled" {
			entryID, startedAt, endedAt, ok, err := r.findOverlappingWorkSession(ctx, p.UserID, event.AreaID, event.StartsAt, event.EndsAt)
			if err != nil {
				return EventAttendanceReport{}, err
			}
			if ok {
				p.Status = "attended"
				p.AttendanceSource = "attendance_entry"
				p.AttendanceEntryID = entryID
				p.CheckedInAt = sql.NullTime{Time: startedAt, Valid: true}
				p.CheckedOutAt = endedAt
				p.Live = !endedAt.Valid
				p.PresenceMinutes = overlapMinutes(startedAt, endedAt, event.StartsAt, event.EndsAt)
			} else if p.Status == "invited" {
				p.Status = "missed"
				p.AttendanceSource = "system"
			}
		}
		if p.AttendanceSource == "manual" && p.Status == "attended" && p.CheckedInAt.Valid {
			p.Live = !p.CheckedOutAt.Valid
			p.PresenceMinutes = overlapMinutes(p.CheckedInAt.Time, p.CheckedOutAt, event.StartsAt, event.EndsAt)
		}
		if event.Status == "cancelled" && p.AttendanceSource != "manual" {
			p.Status = "cancelled"
		}
		participants = append(participants, p)
	}
	if err := rows.Err(); err != nil {
		return EventAttendanceReport{}, err
	}
	report := EventAttendanceReport{
		Event:        event,
		TotalInvited: len(participants),
		Criteria:     "Presente quando há jornada aberta, concluída ou ajustada que sobrepõe o período do evento na mesma área. Ajustes manuais do gestor têm prioridade.",
		Participants: participants,
	}
	for _, participant := range participants {
		switch participant.Status {
		case "attended":
			report.TotalAttended++
			report.TotalPresenceMinutes += participant.PresenceMinutes
			if participant.Live {
				report.LivePresent++
			}
		case "excused":
			report.TotalExcused++
		case "missed":
			report.TotalMissed++
		}
	}
	if report.TotalInvited > 0 {
		report.AttendancePercent = float64(report.TotalAttended) / float64(report.TotalInvited) * 100
	}
	if report.TotalAttended > 0 {
		report.AveragePresenceMinutes = report.TotalPresenceMinutes / float64(report.TotalAttended)
	}
	return report, nil
}

func overlapMinutes(sessionStart time.Time, sessionEnd sql.NullTime, eventStart time.Time, eventEnd sql.NullTime) float64 {
	end := time.Now()
	if sessionEnd.Valid {
		end = sessionEnd.Time
	}
	if eventEnd.Valid && eventEnd.Time.Before(end) {
		end = eventEnd.Time
	}
	start := sessionStart
	if eventStart.After(start) {
		start = eventStart
	}
	if !end.After(start) {
		return 0
	}
	return end.Sub(start).Minutes()
}

func (r *Repository) findOverlappingWorkSession(ctx context.Context, userID, areaID string, startsAt time.Time, endsAt sql.NullTime) (string, time.Time, sql.NullTime, bool, error) {
	end := time.Now()
	if endsAt.Valid {
		end = endsAt.Time
	}
	var id string
	var started time.Time
	var ended sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT id::text, started_at, ended_at
		FROM work_sessions
		WHERE user_id=$1 AND area_id=$2
		  AND status IN ('open','completed','adjusted')
		  AND started_at < $4
		  AND COALESCE(ended_at, NOW()) > $3
		ORDER BY started_at ASC
		LIMIT 1
	`, userID, areaID, startsAt, end).Scan(&id, &started, &ended)
	if errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, sql.NullTime{}, false, nil
	}
	if err != nil {
		return "", time.Time{}, sql.NullTime{}, false, err
	}
	return id, started, ended, true, nil
}

func (r *Repository) UpdateEventParticipant(ctx context.Context, actorID string, admin bool, eventID, userID string, input EventParticipantUpdateInput) (EventAttendanceReport, error) {
	status := strings.TrimSpace(input.Status)
	if status != "attended" && status != "missed" && status != "excused" && status != "cancelled" && status != "invited" {
		return EventAttendanceReport{}, ErrInvalidInput
	}
	event, err := r.GetManagerEvent(ctx, actorID, admin, eventID)
	if err != nil {
		return EventAttendanceReport{}, err
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE calendar_event_assignees
		SET status=$3, attendance_source='manual', notes=$4, updated_at=NOW()
		WHERE event_id=$1 AND user_id=$2
	`, eventID, userID, status, strings.TrimSpace(input.Notes))
	if err != nil {
		return EventAttendanceReport{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return EventAttendanceReport{}, ErrNotFound
	}
	_ = r.Audit(ctx, "user", actorID, "calendar_event.participant_updated", "calendar_event", eventID, userID, map[string]any{"status": status, "area_id": event.AreaID})
	return r.EventAttendanceReport(ctx, actorID, admin, eventID)
}

func (r *Repository) CancelEvent(ctx context.Context, actorID string, admin bool, id string) error {
	event, err := r.GetManagerEvent(ctx, actorID, admin, id)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		UPDATE calendar_events SET status='cancelled', updated_at=NOW() WHERE id=$1 AND deleted_at IS NULL;
		UPDATE calendar_event_assignees SET status='cancelled', updated_at=NOW() WHERE event_id=$1 AND attendance_source <> 'manual';
	`, id)
	if err == nil {
		_ = r.Audit(ctx, "user", actorID, "calendar_event.cancelled", "calendar_event", id, "", map[string]any{"area_id": event.AreaID})
	}
	return err
}

func (r *Repository) eventAssignees(ctx context.Context, eventID string) ([]UserSummary, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT u.id,u.full_name,u.email,u.phone,u.status FROM calendar_event_assignees ea JOIN users u ON u.id=ea.user_id WHERE ea.event_id=$1 ORDER BY u.full_name`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UserSummary{}
	for rows.Next() {
		var u UserSummary
		if err := rows.Scan(&u.ID, &u.FullName, &u.Email, &u.Phone, &u.Status); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *Repository) DeleteEvent(ctx context.Context, actorID string, admin bool, id string) error {
	var areaID string
	if err := r.db.QueryRowContext(ctx, `SELECT area_id::text FROM calendar_events WHERE id=$1 AND deleted_at IS NULL`, id).Scan(&areaID); err != nil {
		return err
	}
	if !admin {
		ok, err := r.CanManageArea(ctx, actorID, areaID, admin)
		if err != nil || !ok {
			return ErrForbidden
		}
	}
	_, err := r.db.ExecContext(ctx, `UPDATE calendar_events SET deleted_at=NOW(), updated_at=NOW() WHERE id=$1`, id)
	_ = r.Audit(ctx, "user", actorID, "calendar_event.deleted", "calendar_event", id, "", nil)
	return err
}

func (r *Repository) CreateAreaSchedule(ctx context.Context, actorID string, admin bool, in ScheduleInput) (RequiredSchedule, error) {
	if in.AreaID == "" || in.Weekday < 0 || in.Weekday > 6 || in.StartTime == "" {
		return RequiredSchedule{}, ErrInvalidInput
	}
	if !admin {
		ok, err := r.CanManageArea(ctx, actorID, in.AreaID, admin)
		if err != nil || !ok {
			return RequiredSchedule{}, ErrForbidden
		}
	}
	var id string
	if err := r.db.QueryRowContext(ctx, `INSERT INTO area_required_schedules (area_id,weekday,start_time,end_time,created_by_user_id) VALUES ($1,$2,$3::time,NULLIF($4,'')::time,NULLIF($5,'00000000-0000-0000-0000-000000000000')::uuid) RETURNING id`, in.AreaID, in.Weekday, in.StartTime, in.EndTime, actorID).Scan(&id); err != nil {
		return RequiredSchedule{}, err
	}
	_ = r.Audit(ctx, "user", actorID, "required_schedule.area.created", "area_required_schedule", id, "", nil)
	return r.GetSchedule(ctx, id, "area")
}

func (r *Repository) CreateMemberSchedule(ctx context.Context, actorID string, admin bool, in ScheduleInput) (RequiredSchedule, error) {
	if in.AreaID == "" || in.UserID == "" || in.Weekday < 0 || in.Weekday > 6 || in.StartTime == "" {
		return RequiredSchedule{}, ErrInvalidInput
	}
	if !admin {
		ok, err := r.CanManageArea(ctx, actorID, in.AreaID, admin)
		if err != nil || !ok {
			return RequiredSchedule{}, ErrForbidden
		}
	}
	inArea, err := r.UserInArea(ctx, in.UserID, in.AreaID)
	if err != nil || !inArea {
		return RequiredSchedule{}, ErrForbidden
	}
	var id string
	if err := r.db.QueryRowContext(ctx, `INSERT INTO member_required_schedules (user_id,area_id,weekday,start_time,end_time,created_by_user_id) VALUES ($1,$2,$3,$4::time,NULLIF($5,'')::time,NULLIF($6,'00000000-0000-0000-0000-000000000000')::uuid) RETURNING id`, in.UserID, in.AreaID, in.Weekday, in.StartTime, in.EndTime, actorID).Scan(&id); err != nil {
		return RequiredSchedule{}, err
	}
	_ = r.Audit(ctx, "user", actorID, "required_schedule.member.created", "member_required_schedule", id, "", nil)
	return r.GetSchedule(ctx, id, "member")
}

func (r *Repository) GetSchedule(ctx context.Context, id, scope string) (RequiredSchedule, error) {
	var s RequiredSchedule
	s.Scope = scope
	if scope == "member" {
		err := r.db.QueryRowContext(ctx, `SELECT ms.id,ms.user_id,ms.area_id,a.slug,a.name,ms.weekday,ms.start_time::text,COALESCE(ms.end_time::text,'') FROM member_required_schedules ms JOIN team_areas a ON a.id=ms.area_id WHERE ms.id=$1`, id).Scan(&s.ID, &s.UserID, &s.AreaID, &s.AreaSlug, &s.AreaName, &s.Weekday, &s.StartTime, &s.EndTime)
		return s, err
	}
	err := r.db.QueryRowContext(ctx, `SELECT ars.id,ars.area_id,a.slug,a.name,ars.weekday,ars.start_time::text,COALESCE(ars.end_time::text,'') FROM area_required_schedules ars JOIN team_areas a ON a.id=ars.area_id WHERE ars.id=$1`, id).Scan(&s.ID, &s.AreaID, &s.AreaSlug, &s.AreaName, &s.Weekday, &s.StartTime, &s.EndTime)
	return s, err
}

func (r *Repository) ListRequiredSchedules(ctx context.Context, actorID string, admin bool, areaID, userID string) ([]RequiredSchedule, error) {
	out := []RequiredSchedule{}
	rows, err := r.db.QueryContext(ctx, `SELECT ars.id,ars.area_id,a.slug,a.name,ars.weekday,ars.start_time::text,COALESCE(ars.end_time::text,'') FROM area_required_schedules ars JOIN team_areas a ON a.id=ars.area_id WHERE ars.deleted_at IS NULL AND ($1='' OR ars.area_id::text=$1) AND ($2::bool OR EXISTS (SELECT 1 FROM user_area_assignments ua WHERE ua.user_id=$3::uuid AND ua.area_id=ars.area_id AND ua.deleted_at IS NULL)) ORDER BY a.name, ars.weekday`, areaID, admin, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s RequiredSchedule
		s.Scope = "area"
		if err := rows.Scan(&s.ID, &s.AreaID, &s.AreaSlug, &s.AreaName, &s.Weekday, &s.StartTime, &s.EndTime); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	rows2, err := r.db.QueryContext(ctx, `SELECT ms.id,ms.user_id,ms.area_id,a.slug,a.name,ms.weekday,ms.start_time::text,COALESCE(ms.end_time::text,'') FROM member_required_schedules ms JOIN team_areas a ON a.id=ms.area_id WHERE ms.deleted_at IS NULL AND ($1='' OR ms.area_id::text=$1) AND ($2='' OR ms.user_id::text=$2) AND ($3::bool OR ms.user_id=$4::uuid OR EXISTS (SELECT 1 FROM user_manager_assignments uma WHERE uma.user_id=$4::uuid AND uma.area_id=ms.area_id AND uma.deleted_at IS NULL) OR EXISTS (SELECT 1 FROM user_area_assignments ua WHERE ua.user_id=$4::uuid AND ua.area_id=ms.area_id AND ua.is_manager AND ua.deleted_at IS NULL)) ORDER BY a.name, ms.weekday`, areaID, userID, admin, actorID)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()
	for rows2.Next() {
		var s RequiredSchedule
		s.Scope = "member"
		if err := rows2.Scan(&s.ID, &s.UserID, &s.AreaID, &s.AreaSlug, &s.AreaName, &s.Weekday, &s.StartTime, &s.EndTime); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (r *Repository) OpenWorkSession(ctx context.Context, userID, areaID string) (WorkSession, error) {
	if areaID != "" {
		ok, err := r.UserInArea(ctx, userID, areaID)
		if err != nil || !ok {
			return WorkSession{}, ErrForbidden
		}
	}
	var blocked bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND deleted_at IS NULL AND disabled_at IS NULL AND (blocked_until IS NULL OR blocked_until < NOW()))`, userID).Scan(&blocked); err != nil || !blocked {
		return WorkSession{}, ErrForbidden
	}
	var id string
	err := r.db.QueryRowContext(ctx, `INSERT INTO work_sessions (user_id,area_id,started_at,start_verified_by_face,status) VALUES ($1,NULLIF($2,'')::uuid,NOW(),TRUE,'open') RETURNING id`, userID, areaID).Scan(&id)
	if err != nil {
		return WorkSession{}, err
	}
	_ = r.Audit(ctx, "user", userID, "work_session.started", "work_session", id, "", map[string]any{"area_id": areaID})
	return r.GetWorkSession(ctx, userID, id)
}

func (r *Repository) FinishWorkSession(ctx context.Context, userID string, input FinishWorkSessionInput) (WorkSession, error) {
	if strings.TrimSpace(input.ReportText) == "" || strings.TrimSpace(input.AreaID) == "" {
		return WorkSession{}, ErrInvalidInput
	}
	if ok, err := r.UserInArea(ctx, userID, input.AreaID); err != nil || !ok {
		return WorkSession{}, ErrForbidden
	}
	if err := validateReportLinks(input.Links); err != nil {
		return WorkSession{}, err
	}
	if err := r.validateAttachments(input.Attachments); err != nil {
		return WorkSession{}, ErrInvalidInput
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return WorkSession{}, err
	}
	writtenAttachmentFiles := []string{}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
			for _, path := range writtenAttachmentFiles {
				_ = os.Remove(path)
			}
		}
	}()
	var id string
	if err = tx.QueryRowContext(ctx, `SELECT id FROM work_sessions WHERE user_id=$1 AND status='open' FOR UPDATE`, userID).Scan(&id); err != nil {
		return WorkSession{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE work_sessions SET area_id=$2, ended_at=NOW(), end_verified_by_face=TRUE, status='completed', updated_at=NOW() WHERE id=$1 AND ended_at IS NULL`, id, input.AreaID); err != nil {
		return WorkSession{}, err
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO activity_reports (work_session_id,user_id,report_text)
		VALUES ($1,$2,$3)
		ON CONFLICT (work_session_id) DO UPDATE SET report_text=EXCLUDED.report_text, updated_at=NOW()
	`, id, userID, strings.TrimSpace(input.ReportText)); err != nil {
		return WorkSession{}, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM work_session_report_links WHERE work_session_id=$1`, id); err != nil {
		return WorkSession{}, err
	}
	for _, link := range input.Links {
		link = strings.TrimSpace(link)
		if link == "" {
			continue
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO work_session_report_links (work_session_id,url) VALUES ($1,$2)`, id, link); err != nil {
			return WorkSession{}, err
		}
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM work_session_attachments WHERE work_session_id=$1`, id); err != nil {
		return WorkSession{}, err
	}
	for _, attachment := range input.Attachments {
		stored, storeErr := r.storeAttachmentFile(id, attachment)
		if storeErr != nil {
			err = storeErr
			return WorkSession{}, err
		}
		writtenAttachmentFiles = append(writtenAttachmentFiles, stored.AbsolutePath)
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO work_session_attachments (work_session_id,file_name,mime_type,size,storage_path)
			VALUES ($1,$2,$3,$4,$5)
		`, id, stored.FileName, stored.MimeType, stored.Size, stored.RelativePath); err != nil {
			return WorkSession{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return WorkSession{}, err
	}
	_ = r.Audit(ctx, "user", userID, "work_session.finished", "work_session", id, "", nil)
	return r.GetWorkSession(ctx, userID, id)
}

func (r *Repository) CurrentWorkSession(ctx context.Context, userID string) (WorkSession, error) {
	return r.GetWorkSessionByQuery(ctx, `WHERE ws.user_id=$1 AND ws.status='open'`, userID)
}
func (r *Repository) GetWorkSession(ctx context.Context, userID, id string) (WorkSession, error) {
	return r.GetWorkSessionByQuery(ctx, `WHERE ws.user_id=$1 AND ws.id=$2`, userID, id)
}
func (r *Repository) GetWorkSessionByQuery(ctx context.Context, where string, args ...any) (WorkSession, error) {
	q := `SELECT ws.id,ws.user_id,COALESCE(ws.area_id::text,''),COALESCE(a.slug,''),COALESCE(a.name,''),ws.started_at,ws.ended_at,ws.start_verified_by_face,ws.end_verified_by_face,ws.status,ar.report_text,
		CASE WHEN ws.ended_at IS NOT NULL AND ws.ended_at > ws.started_at THEN EXTRACT(EPOCH FROM (ws.ended_at-ws.started_at))/3600 ELSE 0 END
		FROM work_sessions ws
		LEFT JOIN team_areas a ON a.id=ws.area_id
		LEFT JOIN activity_reports ar ON ar.work_session_id=ws.id ` + where + ` ORDER BY ws.started_at DESC LIMIT 1`
	var s WorkSession
	if err := r.db.QueryRowContext(ctx, q, args...).Scan(&s.ID, &s.UserID, &s.AreaID, &s.AreaSlug, &s.AreaName, &s.StartedAt, &s.EndedAt, &s.StartVerifiedByFace, &s.EndVerifiedByFace, &s.Status, &s.ReportText, &s.DurationHours); err != nil {
		return WorkSession{}, err
	}
	return r.enrichWorkSession(ctx, s)
}

func (r *Repository) ListMyAttendance(ctx context.Context, userID string) ([]WorkSession, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT ws.id,ws.user_id,COALESCE(ws.area_id::text,''),COALESCE(a.slug,''),COALESCE(a.name,''),ws.started_at,ws.ended_at,ws.start_verified_by_face,ws.end_verified_by_face,ws.status,ar.report_text,
		CASE WHEN ws.ended_at IS NOT NULL AND ws.ended_at > ws.started_at THEN EXTRACT(EPOCH FROM (ws.ended_at-ws.started_at))/3600 ELSE 0 END
		FROM work_sessions ws
		LEFT JOIN team_areas a ON a.id=ws.area_id
		LEFT JOIN activity_reports ar ON ar.work_session_id=ws.id
		WHERE ws.user_id=$1 ORDER BY ws.started_at DESC LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WorkSession{}
	for rows.Next() {
		var s WorkSession
		if err := rows.Scan(&s.ID, &s.UserID, &s.AreaID, &s.AreaSlug, &s.AreaName, &s.StartedAt, &s.EndedAt, &s.StartVerifiedByFace, &s.EndVerifiedByFace, &s.Status, &s.ReportText, &s.DurationHours); err != nil {
			return nil, err
		}
		s, _ = r.enrichWorkSession(ctx, s)
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) enrichWorkSession(ctx context.Context, s WorkSession) (WorkSession, error) {
	links, err := r.workSessionLinks(ctx, s.ID)
	if err != nil {
		return s, err
	}
	attachments, err := r.workSessionAttachments(ctx, s.ID)
	if err != nil {
		return s, err
	}
	adjustments, err := r.workSessionAdjustments(ctx, s.ID)
	if err != nil {
		return s, err
	}
	s.Links = links
	s.Attachments = attachments
	s.Adjustments = adjustments
	return s, nil
}

func (r *Repository) workSessionLinks(ctx context.Context, id string) ([]ReportLink, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id,work_session_id,url,created_at FROM work_session_report_links WHERE work_session_id=$1 ORDER BY created_at`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReportLink{}
	for rows.Next() {
		var item ReportLink
		if err := rows.Scan(&item.ID, &item.WorkSessionID, &item.URL, &item.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) workSessionAttachments(ctx context.Context, id string) ([]Attachment, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id,work_session_id,file_name,mime_type,size,storage_path,created_at FROM work_session_attachments WHERE work_session_id=$1 ORDER BY created_at`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Attachment{}
	for rows.Next() {
		var item Attachment
		if err := rows.Scan(&item.ID, &item.WorkSessionID, &item.FileName, &item.MimeType, &item.Size, &item.StoragePath, &item.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) workSessionAdjustments(ctx context.Context, id string) ([]Adjustment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id,COALESCE(a.work_session_id::text,''),a.requested_by_user_id::text,
		       COALESCE(ws.area_id::text,a.area_id::text,''),COALESCE(ar.name,''),COALESCE(u.full_name,''),
		       a.requested_start_at,a.requested_end_at,a.reason,a.status,a.reviewed_by_user_id::text,a.reviewed_at,COALESCE(a.review_note,'')
		FROM work_session_adjustments a
		LEFT JOIN work_sessions ws ON ws.id=a.work_session_id
		LEFT JOIN team_areas ar ON ar.id=COALESCE(ws.area_id,a.area_id)
		LEFT JOIN users u ON u.id=a.requested_by_user_id
		WHERE a.work_session_id=$1
		ORDER BY a.created_at DESC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Adjustment{}
	for rows.Next() {
		var item Adjustment
		if err := rows.Scan(&item.ID, &item.WorkSessionID, &item.RequestedByUserID, &item.AreaID, &item.AreaName, &item.RequestedByName, &item.RequestedStartAt, &item.RequestedEndAt, &item.Reason, &item.Status, &item.ReviewedByUserID, &item.ReviewedAt, &item.ReviewNote); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func validateReportLinks(items []string) error {
	for _, raw := range items {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		parsed, err := url.ParseRequestURI(raw)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return ErrInvalidInput
		}
	}
	return nil
}

type storedAttachment struct {
	FileName     string
	MimeType     string
	Size         int64
	RelativePath string
	AbsolutePath string
}

func (r *Repository) validateAttachments(items []AttachmentInput) error {
	if len(items) > r.attachmentStorage.MaxAttachments {
		return ErrInvalidInput
	}
	for _, item := range items {
		mimeType := strings.ToLower(strings.TrimSpace(item.MimeType))
		if strings.TrimSpace(item.FileName) == "" || item.Size <= 0 || item.Size > r.attachmentStorage.MaxAttachmentBytes {
			return ErrInvalidInput
		}
		if mimeType != "application/pdf" && !strings.HasPrefix(mimeType, "image/") {
			return ErrInvalidInput
		}
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(item.DataBase64))
		if err != nil || int64(len(decoded)) != item.Size {
			return ErrInvalidInput
		}
	}
	return nil
}

func (r *Repository) storeAttachmentFile(workSessionID string, item AttachmentInput) (storedAttachment, error) {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(item.DataBase64))
	if err != nil {
		return storedAttachment{}, ErrInvalidInput
	}
	fileName := safeAttachmentFileName(item.FileName)
	mimeType := strings.ToLower(strings.TrimSpace(item.MimeType))
	sum := sha256.Sum256(decoded)
	relativePath := filepath.ToSlash(filepath.Join("work-sessions", workSessionID, fmt.Sprintf("%x_%s", sum[:8], fileName)))
	absolutePath := filepath.Join(r.attachmentStorage.Dir, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0750); err != nil {
		return storedAttachment{}, err
	}
	if err := os.WriteFile(absolutePath, decoded, 0640); err != nil {
		return storedAttachment{}, err
	}
	return storedAttachment{
		FileName:     fileName,
		MimeType:     mimeType,
		Size:         int64(len(decoded)),
		RelativePath: relativePath,
		AbsolutePath: absolutePath,
	}, nil
}

func safeAttachmentFileName(raw string) string {
	name := filepath.Base(strings.TrimSpace(raw))
	if name == "." || name == string(filepath.Separator) || name == "" {
		name = "attachment"
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	cleaned := strings.Trim(b.String(), "._-")
	if cleaned == "" {
		cleaned = "attachment"
	}
	if len(cleaned) <= 120 {
		return cleaned
	}
	ext := filepath.Ext(cleaned)
	if len(ext) > 20 {
		ext = ""
	}
	base := strings.TrimSuffix(cleaned, ext)
	maxBase := 120 - len(ext)
	if maxBase < 1 {
		maxBase = 120
		ext = ""
	}
	if len(base) > maxBase {
		base = base[:maxBase]
	}
	return base + ext
}

func (r *Repository) RequestAdjustment(ctx context.Context, userID string, in AdjustmentInput) (Adjustment, error) {
	if strings.TrimSpace(in.Reason) == "" {
		return Adjustment{}, ErrInvalidInput
	}
	var currentStart time.Time
	var currentEnd sql.NullTime
	if in.WorkSessionID != "" {
		var ownerID, areaID string
		if err := r.db.QueryRowContext(ctx, `
			SELECT user_id::text, COALESCE(area_id::text,''), started_at, ended_at
			FROM work_sessions
			WHERE id=$1
		`, in.WorkSessionID).Scan(&ownerID, &areaID, &currentStart, &currentEnd); err != nil {
			return Adjustment{}, err
		}
		if ownerID != userID {
			return Adjustment{}, ErrForbidden
		}
		in.AreaID = areaID
		if in.RequestedStartAt.IsZero() {
			in.RequestedStartAt = currentStart
		}
		if !in.RequestedEndAt.Valid && currentEnd.Valid {
			in.RequestedEndAt = currentEnd
		}
	}
	if in.AreaID == "" {
		return Adjustment{}, ErrInvalidInput
	}
	if in.RequestedStartAt.IsZero() {
		return Adjustment{}, ErrInvalidInput
	}
	if in.RequestedEndAt.Valid && !in.RequestedStartAt.Before(in.RequestedEndAt.Time) {
		return Adjustment{}, ErrInvalidInput
	}
	if in.WorkSessionID != "" && sameMinute(in.RequestedStartAt, currentStart) && nullTimesSameMinute(in.RequestedEndAt, currentEnd) {
		return Adjustment{}, ErrInvalidInput
	}
	ok, err := r.UserInArea(ctx, userID, in.AreaID)
	if err != nil || !ok {
		return Adjustment{}, ErrForbidden
	}
	var id string
	if err := r.db.QueryRowContext(ctx, `INSERT INTO work_session_adjustments (work_session_id,requested_by_user_id,area_id,requested_start_at,requested_end_at,reason,status) VALUES (NULLIF($1,'')::uuid,$2,NULLIF($3,'')::uuid,$4,$5,$6,'pending') RETURNING id`, in.WorkSessionID, userID, in.AreaID, in.RequestedStartAt, in.RequestedEndAt, in.Reason).Scan(&id); err != nil {
		return Adjustment{}, err
	}
	_ = r.Audit(ctx, "user", userID, "work_adjustment.requested", "work_session_adjustment", id, "", nil)
	return r.GetAdjustment(ctx, id)
}

func sameMinute(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return a.IsZero() && b.IsZero()
	}
	return a.Truncate(time.Minute).Equal(b.Truncate(time.Minute))
}

func nullTimesSameMinute(a, b sql.NullTime) bool {
	if !a.Valid || !b.Valid {
		return a.Valid == b.Valid
	}
	return sameMinute(a.Time, b.Time)
}

func (r *Repository) GetAdjustment(ctx context.Context, id string) (Adjustment, error) {
	var a Adjustment
	err := r.db.QueryRowContext(ctx, `
		SELECT a.id,COALESCE(a.work_session_id::text,''),a.requested_by_user_id::text,
		       COALESCE(ws.area_id::text,a.area_id::text,''),COALESCE(ar.name,''),COALESCE(u.full_name,''),a.requested_start_at,a.requested_end_at,
		       a.reason,a.status,a.reviewed_by_user_id::text,a.reviewed_at,COALESCE(a.review_note,'')
		FROM work_session_adjustments a
		LEFT JOIN work_sessions ws ON ws.id=a.work_session_id
		LEFT JOIN team_areas ar ON ar.id=COALESCE(ws.area_id,a.area_id)
		LEFT JOIN users u ON u.id=a.requested_by_user_id
		WHERE a.id=$1
	`, id).Scan(&a.ID, &a.WorkSessionID, &a.RequestedByUserID, &a.AreaID, &a.AreaName, &a.RequestedByName, &a.RequestedStartAt, &a.RequestedEndAt, &a.Reason, &a.Status, &a.ReviewedByUserID, &a.ReviewedAt, &a.ReviewNote)
	return a, err
}

func (r *Repository) ListAdjustments(ctx context.Context, actorID string, admin bool, status string) ([]Adjustment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id,COALESCE(a.work_session_id::text,''),a.requested_by_user_id::text,
		       COALESCE(ws.area_id::text,a.area_id::text,''),COALESCE(ar.name,''),COALESCE(u.full_name,''),a.requested_start_at,a.requested_end_at,
		       a.reason,a.status,a.reviewed_by_user_id::text,a.reviewed_at,COALESCE(a.review_note,'')
		FROM work_session_adjustments a
		LEFT JOIN work_sessions ws ON ws.id=a.work_session_id
		LEFT JOIN team_areas ar ON ar.id=COALESCE(ws.area_id,a.area_id)
		LEFT JOIN users u ON u.id=a.requested_by_user_id
		WHERE ($1='' OR a.status=$1)
		  AND (
		    $2::bool
		    OR a.requested_by_user_id=$3::uuid
		    OR EXISTS (
		      SELECT 1
		      FROM users pu
		      LEFT JOIN user_area_assignments pua ON pua.user_id=pu.id AND pua.deleted_at IS NULL
		      LEFT JOIN team_areas pa ON pa.id=pua.area_id
		      WHERE pu.id=$3::uuid
		        AND pu.deleted_at IS NULL
		        AND pu.disabled_at IS NULL
		        AND (lower(COALESCE(pa.slug,''))='gestao' OR lower(COALESCE(pu.area,'')) IN ('gestao','gestão') OR lower(COALESCE(pu.area,'')) LIKE 'gestao%' OR lower(COALESCE(pu.area,'')) LIKE 'gestão%' OR lower(COALESCE(pa.name,'')) IN ('gestao','gestão') OR lower(COALESCE(pa.name,'')) LIKE 'gestao%' OR lower(COALESCE(pa.name,'')) LIKE 'gestão%')
		    )
		    OR EXISTS (
		      SELECT 1 FROM user_manager_assignments uma
		      WHERE uma.user_id=$3::uuid AND uma.area_id=COALESCE(ws.area_id,a.area_id) AND uma.deleted_at IS NULL
		    )
		    OR EXISTS (
		      SELECT 1 FROM user_area_assignments ua
		      WHERE ua.user_id=$3::uuid AND ua.area_id=COALESCE(ws.area_id,a.area_id) AND ua.is_manager AND ua.deleted_at IS NULL
		    )
		  )
		ORDER BY a.created_at DESC LIMIT 200
	`, status, admin, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Adjustment{}
	for rows.Next() {
		var a Adjustment
		if err := rows.Scan(&a.ID, &a.WorkSessionID, &a.RequestedByUserID, &a.AreaID, &a.AreaName, &a.RequestedByName, &a.RequestedStartAt, &a.RequestedEndAt, &a.Reason, &a.Status, &a.ReviewedByUserID, &a.ReviewedAt, &a.ReviewNote); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) ListPendingReviewAdjustments(ctx context.Context, actorID string, admin bool) ([]Adjustment, error) {
	if !admin {
		ok, err := r.HasManagedArea(ctx, actorID, false)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrForbidden
		}
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id,COALESCE(a.work_session_id::text,''),a.requested_by_user_id::text,
		       COALESCE(ws.area_id::text,a.area_id::text,''),COALESCE(ar.name,''),COALESCE(u.full_name,''),a.requested_start_at,a.requested_end_at,
		       a.reason,a.status,a.reviewed_by_user_id::text,a.reviewed_at,COALESCE(a.review_note,'')
		FROM work_session_adjustments a
		LEFT JOIN work_sessions ws ON ws.id=a.work_session_id
		LEFT JOIN team_areas ar ON ar.id=COALESCE(ws.area_id,a.area_id)
		LEFT JOIN users u ON u.id=a.requested_by_user_id
		WHERE a.status='pending'
		  AND (
		    $2::bool
		    OR (
		      a.requested_by_user_id<>$1::uuid
		      AND (
		        EXISTS (
		          SELECT 1
		          FROM users pu
		          LEFT JOIN user_area_assignments pua ON pua.user_id=pu.id AND pua.deleted_at IS NULL
		          LEFT JOIN team_areas pa ON pa.id=pua.area_id
		          WHERE pu.id=$1::uuid
		            AND pu.deleted_at IS NULL
		            AND pu.disabled_at IS NULL
		            AND (lower(COALESCE(pa.slug,''))='gestao' OR lower(COALESCE(pu.area,'')) IN ('gestao','gestão') OR lower(COALESCE(pu.area,'')) LIKE 'gestao%' OR lower(COALESCE(pu.area,'')) LIKE 'gestão%' OR lower(COALESCE(pa.name,'')) IN ('gestao','gestão') OR lower(COALESCE(pa.name,'')) LIKE 'gestao%' OR lower(COALESCE(pa.name,'')) LIKE 'gestão%')
		        )
		        OR EXISTS (
		          SELECT 1 FROM user_manager_assignments uma
		          WHERE uma.user_id=$1::uuid AND uma.area_id=COALESCE(ws.area_id,a.area_id) AND uma.deleted_at IS NULL
		        )
		        OR EXISTS (
		          SELECT 1 FROM user_area_assignments ua
		          WHERE ua.user_id=$1::uuid AND ua.area_id=COALESCE(ws.area_id,a.area_id) AND ua.is_manager AND ua.deleted_at IS NULL
		        )
		      )
		    )
		  )
		ORDER BY a.created_at DESC LIMIT 200
	`, actorID, admin)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Adjustment{}
	for rows.Next() {
		var a Adjustment
		if err := rows.Scan(&a.ID, &a.WorkSessionID, &a.RequestedByUserID, &a.AreaID, &a.AreaName, &a.RequestedByName, &a.RequestedStartAt, &a.RequestedEndAt, &a.Reason, &a.Status, &a.ReviewedByUserID, &a.ReviewedAt, &a.ReviewNote); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repository) ReviewAdjustment(ctx context.Context, actorID string, admin bool, id, status, note string) (Adjustment, error) {
	if status != "approved" && status != "rejected" {
		return Adjustment{}, ErrInvalidInput
	}
	note = strings.TrimSpace(note)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Adjustment{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	var a Adjustment
	var effectiveAreaID string
	err = tx.QueryRowContext(ctx, `
		SELECT a.id,COALESCE(a.work_session_id::text,''),a.requested_by_user_id::text,
		       COALESCE(ws.area_id::text,a.area_id::text,''),COALESCE(ar.name,''),COALESCE(u.full_name,''),a.requested_start_at,a.requested_end_at,
		       a.reason,a.status,a.reviewed_by_user_id::text,a.reviewed_at,COALESCE(a.review_note,''),
		       COALESCE(ws.area_id::text,a.area_id::text,'')
		FROM work_session_adjustments a
		LEFT JOIN work_sessions ws ON ws.id=a.work_session_id
		LEFT JOIN team_areas ar ON ar.id=COALESCE(ws.area_id,a.area_id)
		LEFT JOIN users u ON u.id=a.requested_by_user_id
		WHERE a.id=$1
		FOR UPDATE OF a
	`, id).Scan(&a.ID, &a.WorkSessionID, &a.RequestedByUserID, &a.AreaID, &a.AreaName, &a.RequestedByName, &a.RequestedStartAt, &a.RequestedEndAt, &a.Reason, &a.Status, &a.ReviewedByUserID, &a.ReviewedAt, &a.ReviewNote, &effectiveAreaID)
	if err != nil {
		return Adjustment{}, err
	}
	if a.Status != "pending" {
		return Adjustment{}, ErrConflict
	}
	if effectiveAreaID == "" {
		return Adjustment{}, ErrForbidden
	}
	if !admin {
		if a.RequestedByUserID == actorID {
			return Adjustment{}, ErrForbidden
		}
		ok, err := r.CanManageArea(ctx, actorID, effectiveAreaID, admin)
		if err != nil || !ok {
			return Adjustment{}, ErrForbidden
		}
	}
	if status == "approved" {
		if a.WorkSessionID == "" {
			return Adjustment{}, ErrInvalidInput
		}
		if !a.RequestedEndAt.Valid || !a.RequestedStartAt.Before(a.RequestedEndAt.Time) {
			return Adjustment{}, ErrInvalidInput
		}
		result, err := tx.ExecContext(ctx, `UPDATE work_sessions SET started_at=$2, ended_at=$3, status='adjusted', updated_at=NOW() WHERE id=$1`, a.WorkSessionID, a.RequestedStartAt, a.RequestedEndAt)
		if err != nil {
			return Adjustment{}, err
		}
		if rows, _ := result.RowsAffected(); rows == 0 {
			return Adjustment{}, ErrNotFound
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE work_session_adjustments SET status=$2,reviewed_by_user_id=NULLIF($3,'00000000-0000-0000-0000-000000000000')::uuid,reviewed_at=NOW(),review_note=$4,updated_at=NOW() WHERE id=$1 AND status='pending'`, id, status, actorID, note)
	if err != nil {
		return Adjustment{}, err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return Adjustment{}, ErrConflict
	}
	if err = tx.Commit(); err != nil {
		return Adjustment{}, err
	}
	committed = true
	_ = r.Audit(ctx, "user", actorID, "work_adjustment."+status, "work_session_adjustment", id, "", nil)
	return r.GetAdjustment(ctx, id)
}

func (r *Repository) UpsertMemberHourRequirement(ctx context.Context, actorID string, admin bool, areaID, userID string, minimumHours float64) (UserSummary, error) {
	if areaID == "" || userID == "" || minimumHours < 0 {
		return UserSummary{}, ErrInvalidInput
	}
	if !admin {
		ok, err := r.CanManageArea(ctx, actorID, areaID, admin)
		if err != nil || !ok {
			return UserSummary{}, ErrForbidden
		}
	}
	inArea, err := r.UserInArea(ctx, userID, areaID)
	if err != nil || !inArea {
		return UserSummary{}, ErrForbidden
	}
	actor := actorID
	if admin {
		actor = ""
	}
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO area_member_hour_requirements (area_id,user_id,minimum_hours,period,created_by,updated_by)
		VALUES ($1,$2,$3,'weekly',NULLIF($4,'')::uuid,NULLIF($4,'')::uuid)
		ON CONFLICT (area_id,user_id,period) WHERE deleted_at IS NULL
		DO UPDATE SET minimum_hours=EXCLUDED.minimum_hours, updated_by=EXCLUDED.updated_by, updated_at=NOW()
	`, areaID, userID, minimumHours, actor); err != nil {
		return UserSummary{}, err
	}
	_ = r.Audit(ctx, "user", actorID, "hour_requirement.updated", "user", userID, "", map[string]any{"area_id": areaID, "minimum_hours": minimumHours, "period": "weekly"})
	members, err := r.AreaMembers(ctx, actorID, areaID, admin)
	if err != nil {
		return UserSummary{}, err
	}
	for _, member := range members {
		if member.ID == userID {
			return member, nil
		}
	}
	return UserSummary{}, ErrNotFound
}

func (r *Repository) UserActivity(ctx context.Context, userID string, days int) (map[string]any, error) {
	if days <= 0 {
		days = 90
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT ((started_at AT TIME ZONE 'America/Sao_Paulo')::date)::text AS day,
		       COUNT(*),
		       COALESCE(SUM(EXTRACT(EPOCH FROM (ended_at-started_at))/3600),0)
		FROM work_sessions
		WHERE user_id=$1
		  AND status IN ('completed','adjusted')
		  AND ended_at IS NOT NULL
		  AND ended_at > started_at
		  AND started_at >= NOW() - ($2::int || ' days')::interval
		GROUP BY day
	`, userID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byDay := map[string]ActivityDay{}
	for rows.Next() {
		var item ActivityDay
		if err := rows.Scan(&item.Date, &item.EntriesCount, &item.TotalHours); err != nil {
			return nil, err
		}
		item.Intensity = activityIntensity(item.TotalHours)
		byDay[item.Date] = item
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	now := time.Now().In(loc)
	start := now.AddDate(0, 0, -(days - 1))
	items := make([]ActivityDay, 0, days)
	totalHours := 0.0
	activeDays := 0
	currentStreak := 0
	streakOpen := true
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i).Format("2006-01-02")
		item, ok := byDay[day]
		if !ok {
			item = ActivityDay{Date: day}
		}
		items = append(items, item)
		totalHours += item.TotalHours
		if item.TotalHours > 0 {
			activeDays++
		}
	}
	for i := len(items) - 1; i >= 0 && streakOpen; i-- {
		if items[i].TotalHours > 0 {
			currentStreak++
		} else {
			streakOpen = false
		}
	}
	averageActive := 0.0
	if activeDays > 0 {
		averageActive = totalHours / float64(activeDays)
	}
	return map[string]any{
		"items":                items,
		"total_hours":          totalHours,
		"active_days":          activeDays,
		"average_active_hours": averageActive,
		"weekly_average_hours": totalHours / (float64(days) / 7),
		"current_streak_days":  currentStreak,
	}, nil
}

func activityIntensity(hours float64) int {
	switch {
	case hours <= 0:
		return 0
	case hours <= 2:
		return 1
	case hours <= 4:
		return 2
	case hours <= 6:
		return 3
	default:
		return 4
	}
}

func (r *Repository) CanManageUser(ctx context.Context, actorID, targetID string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1
		FROM users u
		LEFT JOIN user_area_assignments ua ON ua.user_id=u.id AND ua.deleted_at IS NULL
		LEFT JOIN team_areas a ON a.id=ua.area_id
		WHERE u.id=$1
		  AND u.deleted_at IS NULL
		  AND u.disabled_at IS NULL
		  AND (lower(COALESCE(a.slug,''))='gestao' OR lower(COALESCE(u.area,'')) IN ('gestao','gestão') OR lower(COALESCE(u.area,'')) LIKE 'gestao%' OR lower(COALESCE(u.area,'')) LIKE 'gestão%' OR lower(COALESCE(a.name,'')) IN ('gestao','gestão') OR lower(COALESCE(a.name,'')) LIKE 'gestao%' OR lower(COALESCE(a.name,'')) LIKE 'gestão%')
	) OR EXISTS (
		SELECT 1 FROM user_manager_assignments manager
		JOIN user_area_assignments member ON member.area_id=manager.area_id AND member.deleted_at IS NULL
		WHERE manager.user_id=$1 AND manager.deleted_at IS NULL AND member.user_id=$2
	) OR EXISTS (
		SELECT 1 FROM user_area_assignments manager
		JOIN user_area_assignments member ON member.area_id=manager.area_id AND member.deleted_at IS NULL
		WHERE manager.user_id=$1 AND manager.is_manager=TRUE AND manager.deleted_at IS NULL AND member.user_id=$2
	)`, actorID, targetID).Scan(&ok)
	return ok, err
}

func (r *Repository) CanAccessUserData(ctx context.Context, actorID, targetID string, admin bool) (bool, error) {
	if admin || actorID == targetID {
		return true, nil
	}
	return r.CanManageUser(ctx, actorID, targetID)
}

func (r *Repository) CanApproveAdjustment(ctx context.Context, actorID, adjustmentID string, admin bool) (bool, error) {
	if admin {
		return true, nil
	}
	var areaID string
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(ws.area_id::text,a.area_id::text,'')
		FROM work_session_adjustments a
		LEFT JOIN work_sessions ws ON ws.id=a.work_session_id
		WHERE a.id=$1
	`, adjustmentID).Scan(&areaID); err != nil {
		return false, err
	}
	if areaID == "" {
		return false, nil
	}
	return r.CanManageArea(ctx, actorID, areaID, admin)
}

func (r *Repository) BlockUser(ctx context.Context, actorID, targetID, reason string, endsAt sql.NullTime) error {
	if reason == "" {
		return ErrInvalidInput
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if _, err = tx.ExecContext(ctx, `INSERT INTO access_blocks (user_id,blocked_by_user_id,reason,ends_at,active) VALUES ($1,NULLIF($2,'00000000-0000-0000-0000-000000000000')::uuid,$3,$4,TRUE)`, targetID, actorID, reason, endsAt); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE users SET blocked_until=$2, updated_at=NOW() WHERE id=$1 AND deleted_at IS NULL`, targetID, endsAt); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return r.Audit(ctx, "user", actorID, "access.blocked", "user", targetID, "", map[string]any{"reason": reason})
}

func (r *Repository) UnblockUser(ctx context.Context, actorID, targetID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE access_blocks SET active=FALSE, revoked_at=NOW() WHERE user_id=$1 AND active=TRUE`, targetID)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `UPDATE users SET blocked_until=NULL, updated_at=NOW() WHERE id=$1`, targetID)
	if err != nil {
		return err
	}
	return r.Audit(ctx, "user", actorID, "access.unblocked", "user", targetID, "", nil)
}

func (r *Repository) DeleteUser(ctx context.Context, actorID, targetID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET deleted_at=NOW(), disabled_at=NOW(), updated_at=NOW() WHERE id=$1`, targetID)
	if err != nil {
		return err
	}
	return r.Audit(ctx, "user", actorID, "user.deleted", "user", targetID, "", nil)
}

func (r *Repository) ReportDashboard(ctx context.Context, actorID string, admin bool, areaID, from, to string) (map[string]any, error) {
	args := []any{actorID, admin, areaID, from, to}
	out := map[string]any{"attendance": []map[string]any{}, "hours": []map[string]any{}, "activity": []map[string]any{}}
	rows, err := r.db.QueryContext(ctx, `SELECT u.full_name, COUNT(ws.id), COALESCE(SUM(CASE WHEN ws.ended_at IS NOT NULL AND ws.ended_at > ws.started_at THEN EXTRACT(EPOCH FROM (ws.ended_at-ws.started_at))/3600 ELSE 0 END),0) FROM users u LEFT JOIN work_sessions ws ON ws.user_id=u.id AND ws.status IN ('completed','adjusted') LEFT JOIN user_area_assignments ua ON ua.user_id=u.id AND ua.deleted_at IS NULL WHERE u.deleted_at IS NULL AND ($3='' OR ua.area_id::text=$3) AND ($4='' OR ws.started_at >= $4::timestamptz) AND ($5='' OR ws.started_at <= $5::timestamptz) AND ($2::bool OR EXISTS (SELECT 1 FROM users pu LEFT JOIN user_area_assignments pua ON pua.user_id=pu.id AND pua.deleted_at IS NULL LEFT JOIN team_areas pa ON pa.id=pua.area_id WHERE pu.id=$1::uuid AND pu.deleted_at IS NULL AND pu.disabled_at IS NULL AND (lower(COALESCE(pa.slug,''))='gestao' OR lower(COALESCE(pu.area,'')) IN ('gestao','gestão') OR lower(COALESCE(pu.area,'')) LIKE 'gestao%' OR lower(COALESCE(pu.area,'')) LIKE 'gestão%' OR lower(COALESCE(pa.name,'')) IN ('gestao','gestão') OR lower(COALESCE(pa.name,'')) LIKE 'gestao%' OR lower(COALESCE(pa.name,'')) LIKE 'gestão%')) OR EXISTS (SELECT 1 FROM user_manager_assignments m WHERE m.user_id=$1::uuid AND m.area_id=ua.area_id AND m.deleted_at IS NULL) OR EXISTS (SELECT 1 FROM user_area_assignments m WHERE m.user_id=$1::uuid AND m.area_id=ua.area_id AND m.is_manager AND m.deleted_at IS NULL) OR u.id=$1::uuid) GROUP BY u.id,u.full_name ORDER BY u.full_name LIMIT 200`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hours := []map[string]any{}
	for rows.Next() {
		var name string
		var sessions int
		var h float64
		if err := rows.Scan(&name, &sessions, &h); err != nil {
			return nil, err
		}
		hours = append(hours, map[string]any{"member": name, "sessions": sessions, "hours": h})
	}
	out["hours"] = hours
	rows2, err := r.db.QueryContext(ctx, `SELECT COALESCE(a.name,'Sem área'), COUNT(ws.id), COALESCE(SUM(CASE WHEN ws.ended_at IS NOT NULL AND ws.ended_at > ws.started_at THEN EXTRACT(EPOCH FROM (ws.ended_at-ws.started_at))/3600 ELSE 0 END),0) FROM work_sessions ws LEFT JOIN team_areas a ON a.id=ws.area_id WHERE ws.status IN ('completed','adjusted') AND ($3='' OR ws.area_id::text=$3) AND ($4='' OR ws.started_at >= $4::timestamptz) AND ($5='' OR ws.started_at <= $5::timestamptz) AND ($2::bool OR EXISTS (SELECT 1 FROM users pu LEFT JOIN user_area_assignments pua ON pua.user_id=pu.id AND pua.deleted_at IS NULL LEFT JOIN team_areas pa ON pa.id=pua.area_id WHERE pu.id=$1::uuid AND pu.deleted_at IS NULL AND pu.disabled_at IS NULL AND (lower(COALESCE(pa.slug,''))='gestao' OR lower(COALESCE(pu.area,'')) IN ('gestao','gestão') OR lower(COALESCE(pu.area,'')) LIKE 'gestao%' OR lower(COALESCE(pu.area,'')) LIKE 'gestão%' OR lower(COALESCE(pa.name,'')) IN ('gestao','gestão') OR lower(COALESCE(pa.name,'')) LIKE 'gestao%' OR lower(COALESCE(pa.name,'')) LIKE 'gestão%')) OR EXISTS (SELECT 1 FROM user_manager_assignments m WHERE m.user_id=$1::uuid AND m.area_id=ws.area_id AND m.deleted_at IS NULL) OR EXISTS (SELECT 1 FROM user_area_assignments m WHERE m.user_id=$1::uuid AND m.area_id=ws.area_id AND m.is_manager AND m.deleted_at IS NULL) OR ws.user_id=$1::uuid) GROUP BY a.name ORDER BY a.name`, args...)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()
	areaHours := []map[string]any{}
	for rows2.Next() {
		var area string
		var sessions int
		var h float64
		if err := rows2.Scan(&area, &sessions, &h); err != nil {
			return nil, err
		}
		areaHours = append(areaHours, map[string]any{"area": area, "sessions": sessions, "hours": h})
	}
	out["area_hours"] = areaHours
	return out, nil
}

func (r *Repository) ExportAttendanceRows(ctx context.Context, actorID string, admin bool, areaID, from, to string) ([]ReportExportRow, error) {
	args := []any{actorID, admin, areaID, from, to}
	rows, err := r.db.QueryContext(ctx, `
		SELECT u.full_name,
		       u.email,
		       COALESCE(a.name, 'Sem área'),
		       ws.started_at,
		       ws.ended_at,
		       ws.status,
		       CASE WHEN ws.ended_at IS NOT NULL AND ws.ended_at > ws.started_at THEN COALESCE(EXTRACT(EPOCH FROM (ws.ended_at - ws.started_at))/3600, 0) ELSE 0 END,
		       ar.report_text
		FROM work_sessions ws
		JOIN users u ON u.id = ws.user_id
		LEFT JOIN team_areas a ON a.id = ws.area_id
		LEFT JOIN activity_reports ar ON ar.work_session_id = ws.id
		WHERE u.deleted_at IS NULL
		  AND ($3='' OR ws.area_id::text=$3)
		  AND ($4='' OR ws.started_at >= $4::timestamptz)
		  AND ($5='' OR ws.started_at <= $5::timestamptz)
		  AND (
		    $2::bool
		    OR ws.user_id=$1::uuid
		    OR EXISTS (
		      SELECT 1
		      FROM users pu
		      LEFT JOIN user_area_assignments pua ON pua.user_id=pu.id AND pua.deleted_at IS NULL
		      LEFT JOIN team_areas pa ON pa.id=pua.area_id
		      WHERE pu.id=$1::uuid
		        AND pu.deleted_at IS NULL
		        AND pu.disabled_at IS NULL
		        AND (lower(COALESCE(pa.slug,''))='gestao' OR lower(COALESCE(pu.area,'')) IN ('gestao','gestão') OR lower(COALESCE(pu.area,'')) LIKE 'gestao%' OR lower(COALESCE(pu.area,'')) LIKE 'gestão%' OR lower(COALESCE(pa.name,'')) IN ('gestao','gestão') OR lower(COALESCE(pa.name,'')) LIKE 'gestao%' OR lower(COALESCE(pa.name,'')) LIKE 'gestão%')
		    )
		    OR EXISTS (SELECT 1 FROM user_manager_assignments m WHERE m.user_id=$1::uuid AND m.area_id=ws.area_id AND m.deleted_at IS NULL)
		    OR EXISTS (SELECT 1 FROM user_area_assignments m WHERE m.user_id=$1::uuid AND m.area_id=ws.area_id AND m.is_manager AND m.deleted_at IS NULL)
		  )
		ORDER BY ws.started_at DESC
		LIMIT 5000
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []ReportExportRow{}
	for rows.Next() {
		var item ReportExportRow
		if err := rows.Scan(&item.MemberName, &item.MemberEmail, &item.AreaName, &item.StartedAt, &item.EndedAt, &item.Status, &item.Hours, &item.ReportText); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) RecordExport(ctx context.Context, actorID, reportType, format string, filters map[string]any) error {
	requestedBy := actorID
	if requestedBy == "00000000-0000-0000-0000-000000000000" {
		requestedBy = ""
	}
	rawFilters, _ := json.Marshal(filters)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO exported_reports (requested_by_user_id, report_type, format, filters)
		VALUES (NULLIF($1, '')::uuid, $2, $3, $4::jsonb)
	`, requestedBy, reportType, format, string(rawFilters))
	return err
}

func (r *Repository) Audit(ctx context.Context, actorType, actorID, action, targetType, targetID, ip string, metadata map[string]any) error {
	var raw any
	if metadata != nil {
		b, _ := json.Marshal(metadata)
		raw = string(b)
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO audit_logs (actor_type,actor_id,action,target_type,target_id,ip_address,metadata) VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb)`, actorType, actorID, action, targetType, targetID, ip, raw)
	return err
}
