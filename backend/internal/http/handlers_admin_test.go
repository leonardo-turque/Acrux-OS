package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"acrux-os/backend/internal/auth"
	"acrux-os/backend/internal/config"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestInitializeAdminProfileBootstrapsPersistentProfile(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()

	now := time.Now()
	mock.ExpectExec("INSERT INTO admin_profiles").
		WithArgs("admin@robocep.com.br", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT email, password_hash, face_enrolled").
		WillReturnRows(sqlmock.NewRows([]string{
			"email", "password_hash", "face_enrolled", "face_model", "face_detector_backend",
			"face_distance_metric", "face_embedding", "created_at", "updated_at",
		}).AddRow("admin@robocep.com.br", srv.adminPasswordHash, false, nil, nil, nil, nil, now, now))

	if err := srv.InitializeAdminProfile(context.Background()); err != nil {
		t.Fatalf("initialize admin profile: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func TestAdminLoginAcceptsCorrectCredentials(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()

	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/admin/login", adminLoginRequest{Email: "admin@robocep.com.br", Password: "admin123"}, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if len(resp.Result().Cookies()) == 0 {
		t.Fatalf("expected admin cookie")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func TestInternalAdminRouteRequiresAdminSession(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()

	resp := performJSONRequest(t, srv.Handler(), http.MethodGet, "/api/internal/me/facial-status", nil, nil)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.Code)
	}
	var body struct {
		Success bool `json:"success"`
		Error   struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Success || body.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("unexpected body: %#v", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func TestInternalAdminFacialStatusReturnsPromptFlag(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()

	cookie := loginAdminAndGetCookie(t, srv)
	now := time.Now()
	mock.ExpectQuery("SELECT email, password_hash, face_enrolled").
		WillReturnRows(sqlmock.NewRows([]string{
			"email", "password_hash", "face_enrolled", "face_model", "face_detector_backend",
			"face_distance_metric", "face_embedding", "created_at", "updated_at",
		}).AddRow("admin@robocep.com.br", srv.adminPasswordHash, false, nil, nil, nil, nil, now, now))

	resp := performJSONRequest(t, srv.Handler(), http.MethodGet, "/api/internal/me/facial-status", nil, []*http.Cookie{cookie})
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	var body struct {
		Success bool `json:"success"`
		Data    struct {
			HasFacial               bool `json:"hasFacial"`
			ShouldPromptFacialSetup bool `json:"shouldPromptFacialSetup"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.Success || body.Data.HasFacial || !body.Data.ShouldPromptFacialSetup {
		t.Fatalf("unexpected body: %#v", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func TestInternalAdminCanUpdateOwnPassword(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()

	cookie := loginAdminAndGetCookie(t, srv)
	mock.ExpectExec("UPDATE admin_profiles SET password_hash").
		WithArgs(sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO audit_logs").
		WithArgs("admin", "admin@robocep.com.br", "admin.password_changed", "admin_profile", "admin@robocep.com.br", sqlmock.AnyArg(), nil).
		WillReturnResult(sqlmock.NewResult(1, 1))

	resp := performJSONRequest(t, srv.Handler(), http.MethodPatch, "/api/internal/me/password", internalPasswordUpdateRequest{
		Password:             "AcruxTest123!",
		PasswordConfirmation: "AcruxTest123!",
	}, []*http.Cookie{cookie})
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var body struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.Success {
		t.Fatalf("unexpected body: %#v", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func TestAdminLoginRejectsWrongCredentials(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/admin/login", adminLoginRequest{Email: "admin@robocep.com.br", Password: "wrong"}, nil)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func newAdminTestServer(t *testing.T) (*Server, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	cfg := config.Config{AppEnv: "test", HTTP: config.HTTPConfig{Port: "8080", AllowedOrigins: []string{"http://localhost:5173"}}, Auth: config.AuthConfig{JWTSigningKey: "test", CPFHashPepper: "pepper", BiometricEncryptionKey: "0123456789abcdef", JWTAccessTTL: time.Minute, JWTRefreshTTL: time.Hour, SessionCookieName: "acrux_session", LockoutAttempts: 5, LockoutWindow: time.Minute}, Admin: config.AdminConfig{Email: "admin@robocep.com.br", Password: "admin123", SessionSecret: "admin-secret"}, Rate: config.RateLimitConfig{Requests: 100, Window: time.Minute}, Face: config.FaceConfig{APIURL: "http://127.0.0.1:8090", APISecret: "test-secret", Model: "ArcFace", DetectorBackend: "retinaface", DistanceMetric: "cosine", VerifyThreshold: 0.68, IdentificationThreshold: 0.55, IdentificationMargin: 0.08, RegisterTokenTTL: 15 * time.Minute}, Email: config.EmailConfig{DevMode: true, CodeTTL: 15 * time.Minute}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := NewServer(cfg, logger, db)
	srv.argon2Conf = auth.Argon2Config{Memory: 8, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 16}
	return srv, mock, func() { _ = db.Close() }
}

func performJSONRequest(t *testing.T, handler http.Handler, method, path string, payload any, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		body = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	return resp
}

func loginAdminAndGetCookie(t *testing.T, srv *Server) *http.Cookie {
	t.Helper()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/admin/login", adminLoginRequest{Email: "admin@robocep.com.br", Password: "admin123"}, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("admin login failed: %d", resp.Code)
	}
	cookies := resp.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected cookie")
	}
	return cookies[0]
}
