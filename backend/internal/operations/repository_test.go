package operations

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRequestAdjustmentForOwnSessionAllowsChangingOnlyEnd(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	userID := "11111111-1111-1111-1111-111111111111"
	areaID := "22222222-2222-2222-2222-222222222222"
	sessionID := "33333333-3333-3333-3333-333333333333"
	adjustmentID := "44444444-4444-4444-4444-444444444444"
	start := time.Date(2026, 5, 24, 18, 0, 0, 0, time.UTC)
	currentEnd := sql.NullTime{Time: time.Date(2026, 5, 24, 20, 0, 0, 0, time.UTC), Valid: true}
	requestedEnd := sql.NullTime{Time: time.Date(2026, 5, 24, 22, 0, 0, 0, time.UTC), Valid: true}

	mock.ExpectQuery(`SELECT user_id::text, COALESCE\(area_id::text,''\), started_at, ended_at\s+FROM work_sessions\s+WHERE id=\$1`).
		WithArgs(sessionID).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "area_id", "started_at", "ended_at"}).AddRow(userID, areaID, start, currentEnd))
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM user_area_assignments WHERE user_id=\$1 AND area_id=\$2 AND deleted_at IS NULL\)`).
		WithArgs(userID, areaID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`INSERT INTO work_session_adjustments`).
		WithArgs(sessionID, userID, areaID, start, requestedEnd, "Corrigir horário de saída.").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(adjustmentID))
	mock.ExpectExec(`INSERT INTO audit_logs`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`(?s)SELECT a.id,COALESCE\(a.work_session_id::text,''\),a.requested_by_user_id::text,.*FROM work_session_adjustments a.*WHERE a.id=\$1`).
		WithArgs(adjustmentID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "work_session_id", "requested_by_user_id", "area_id", "area_name", "requested_by_name", "requested_start_at", "requested_end_at", "reason", "status", "reviewed_by_user_id", "reviewed_at", "review_note"}).
			AddRow(adjustmentID, sessionID, userID, areaID, "Projetos", "Leonardo", start, requestedEnd, "Corrigir horário de saída.", "pending", sql.NullString{}, sql.NullTime{}, ""))

	item, err := repo.RequestAdjustment(ctx, userID, AdjustmentInput{
		WorkSessionID:  sessionID,
		RequestedEndAt: requestedEnd,
		Reason:         "Corrigir horário de saída.",
	})
	if err != nil {
		t.Fatalf("RequestAdjustment returned error: %v", err)
	}
	if item.ID != adjustmentID || item.Status != "pending" {
		t.Fatalf("unexpected adjustment: %+v", item)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestReviewAdjustmentApproveUpdatesSessionAndRequest(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	managerID := "11111111-1111-1111-1111-111111111111"
	userID := "22222222-2222-2222-2222-222222222222"
	areaID := "33333333-3333-3333-3333-333333333333"
	sessionID := "44444444-4444-4444-4444-444444444444"
	adjustmentID := "55555555-5555-5555-5555-555555555555"
	requestedStart := time.Date(2026, 5, 24, 18, 0, 0, 0, time.UTC)
	requestedEnd := sql.NullTime{Time: time.Date(2026, 5, 24, 22, 0, 0, 0, time.UTC), Valid: true}

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT a.id,COALESCE\(a.work_session_id::text,''\),a.requested_by_user_id::text,.*FOR UPDATE OF a`).
		WithArgs(adjustmentID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "work_session_id", "requested_by_user_id", "area_id", "area_name", "requested_by_name", "requested_start_at", "requested_end_at", "reason", "status", "reviewed_by_user_id", "reviewed_at", "review_note", "effective_area_id"}).
			AddRow(adjustmentID, sessionID, userID, areaID, "Projetos", "Leonardo", requestedStart, requestedEnd, "Corrigir horário.", "pending", sql.NullString{}, sql.NullTime{}, "", areaID))
	mock.ExpectQuery(`SELECT EXISTS \(\s+SELECT 1\s+FROM users u\s+LEFT JOIN user_area_assignments`).
		WithArgs(managerID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery(`(?s)SELECT EXISTS \(\s+SELECT 1 FROM user_manager_assignments`).
		WithArgs(managerID, areaID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec(`UPDATE work_sessions SET started_at=\$2, ended_at=\$3, status='adjusted', updated_at=NOW\(\) WHERE id=\$1`).
		WithArgs(sessionID, requestedStart, requestedEnd).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE work_session_adjustments SET status=\$2,reviewed_by_user_id=NULLIF\(\$3,'00000000-0000-0000-0000-000000000000'\)::uuid,reviewed_at=NOW\(\),review_note=\$4,updated_at=NOW\(\) WHERE id=\$1 AND status='pending'`).
		WithArgs(adjustmentID, "approved", managerID, "Ajuste conferido.").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectExec(`INSERT INTO audit_logs`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`(?s)SELECT a.id,COALESCE\(a.work_session_id::text,''\),a.requested_by_user_id::text,.*FROM work_session_adjustments a.*WHERE a.id=\$1`).
		WithArgs(adjustmentID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "work_session_id", "requested_by_user_id", "area_id", "area_name", "requested_by_name", "requested_start_at", "requested_end_at", "reason", "status", "reviewed_by_user_id", "reviewed_at", "review_note"}).
			AddRow(adjustmentID, sessionID, userID, areaID, "Projetos", "Leonardo", requestedStart, requestedEnd, "Corrigir horário.", "approved", sql.NullString{String: managerID, Valid: true}, sql.NullTime{Time: time.Now(), Valid: true}, "Ajuste conferido."))

	item, err := repo.ReviewAdjustment(ctx, managerID, false, adjustmentID, "approved", "Ajuste conferido.")
	if err != nil {
		t.Fatalf("ReviewAdjustment returned error: %v", err)
	}
	if item.Status != "approved" || item.ReviewNote != "Ajuste conferido." {
		t.Fatalf("unexpected adjustment: %+v", item)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestReviewAdjustmentRejectsAlreadyReviewedRequest(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	managerID := "11111111-1111-1111-1111-111111111111"
	userID := "22222222-2222-2222-2222-222222222222"
	areaID := "33333333-3333-3333-3333-333333333333"
	sessionID := "44444444-4444-4444-4444-444444444444"
	adjustmentID := "55555555-5555-5555-5555-555555555555"
	requestedStart := time.Date(2026, 5, 24, 18, 0, 0, 0, time.UTC)
	requestedEnd := sql.NullTime{Time: time.Date(2026, 5, 24, 22, 0, 0, 0, time.UTC), Valid: true}

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT a.id,COALESCE\(a.work_session_id::text,''\),a.requested_by_user_id::text,.*FOR UPDATE OF a`).
		WithArgs(adjustmentID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "work_session_id", "requested_by_user_id", "area_id", "area_name", "requested_by_name", "requested_start_at", "requested_end_at", "reason", "status", "reviewed_by_user_id", "reviewed_at", "review_note", "effective_area_id"}).
			AddRow(adjustmentID, sessionID, userID, areaID, "Projetos", "Leonardo", requestedStart, requestedEnd, "Corrigir horário.", "approved", sql.NullString{}, sql.NullTime{}, "", areaID))
	mock.ExpectRollback()

	if _, err := repo.ReviewAdjustment(ctx, managerID, false, adjustmentID, "approved", ""); err != ErrConflict {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCanManageAreaAllowsManagementAreaMember(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	userID := "11111111-1111-1111-1111-111111111111"
	areaID := "22222222-2222-2222-2222-222222222222"

	mock.ExpectQuery(`SELECT EXISTS \(\s+SELECT 1\s+FROM users u\s+LEFT JOIN user_area_assignments`).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	ok, err := repo.CanManageArea(ctx, userID, areaID, false)
	if err != nil {
		t.Fatalf("CanManageArea returned error: %v", err)
	}
	if !ok {
		t.Fatalf("expected management area member to manage any area")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCanManageAreaKeepsAreaManagerLimited(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	userID := "11111111-1111-1111-1111-111111111111"
	otherAreaID := "22222222-2222-2222-2222-222222222222"

	mock.ExpectQuery(`SELECT EXISTS \(\s+SELECT 1\s+FROM users u\s+LEFT JOIN user_area_assignments`).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery(`(?s)SELECT EXISTS \(\s+SELECT 1 FROM user_manager_assignments`).
		WithArgs(userID, otherAreaID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	ok, err := repo.CanManageArea(ctx, userID, otherAreaID, false)
	if err != nil {
		t.Fatalf("CanManageArea returned error: %v", err)
	}
	if ok {
		t.Fatalf("expected ordinary area manager to stay limited to managed areas")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
