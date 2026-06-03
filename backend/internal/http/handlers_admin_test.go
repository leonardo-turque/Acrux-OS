package http

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sirius-os/backend/internal/auth"
	"sirius-os/backend/internal/config"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAdminLoginAcceptsCorrectCredentials(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()

	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/admin/login", adminLoginRequest{Email: "admin@sirius.local", Password: "admin123"}, nil)
	if resp.Code != http.StatusOK { t.Fatalf("expected 200, got %d", resp.Code) }
	if len(resp.Result().Cookies()) == 0 { t.Fatalf("expected admin cookie") }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatalf("unexpected DB interactions: %v", err) }
}

func TestAdminLoginRejectsWrongCredentials(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/admin/login", adminLoginRequest{Email: "admin@sirius.local", Password: "wrong"}, nil)
	if resp.Code != http.StatusUnauthorized { t.Fatalf("expected 401, got %d", resp.Code) }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatalf("unexpected DB interactions: %v", err) }
}

func newAdminTestServer(t *testing.T) (*Server, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatalf("sqlmock: %v", err) }
	cfg := config.Config{AppEnv:"test", HTTP:config.HTTPConfig{Port:"8080", AllowedOrigins:[]string{"http://localhost:5173"}}, Auth:config.AuthConfig{JWTSigningKey:"test", CPFHashPepper:"pepper", BiometricEncryptionKey:"0123456789abcdef", JWTAccessTTL:time.Minute, JWTRefreshTTL:time.Hour, SessionCookieName:"sirius_session", LockoutAttempts:5, LockoutWindow:time.Minute}, Admin:config.AdminConfig{Email:"admin@sirius.local", Password:"admin123", SessionSecret:"admin-secret"}, Rate:config.RateLimitConfig{Requests:100, Window:time.Minute}, Face:config.FaceConfig{APIURL:"http://127.0.0.1:8090", APISecret:"test-secret", Model:"ArcFace", DetectorBackend:"retinaface", DistanceMetric:"cosine", VerifyThreshold:0.68, IdentificationThreshold:0.55, IdentificationMargin:0.08, RegisterTokenTTL:15*time.Minute}, Email:config.EmailConfig{DevMode:true, CodeTTL:15*time.Minute}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := NewServer(cfg, logger, db)
	srv.argon2Conf = auth.Argon2Config{Memory:8, Iterations:1, Parallelism:1, SaltLength:16, KeyLength:16}
	return srv, mock, func(){ _ = db.Close() }
}

func performJSONRequest(t *testing.T, handler http.Handler, method, path string, payload any, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	if payload != nil { raw, err := json.Marshal(payload); if err != nil { t.Fatalf("marshal: %v", err) }; body = bytes.NewReader(raw) }
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies { req.AddCookie(cookie) }
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	return resp
}

func loginAdminAndGetCookie(t *testing.T, srv *Server) *http.Cookie {
	t.Helper()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/admin/login", adminLoginRequest{Email:"admin@sirius.local", Password:"admin123"}, nil)
	if resp.Code != http.StatusOK { t.Fatalf("admin login failed: %d", resp.Code) }
	cookies := resp.Result().Cookies()
	if len(cookies) == 0 { t.Fatalf("expected cookie") }
	return cookies[0]
}
