package http

import (
	"net/http"
	"testing"
)

func TestFaceLoginRequiresImage(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/auth/login/face", faceLoginRequest{}, nil)
	if resp.Code != http.StatusBadRequest { t.Fatalf("expected 400, got %d", resp.Code) }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatalf("unexpected DB interactions: %v", err) }
}
