package http

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestAuthLoginAcceptsAdminCredentials(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/auth/login", loginRequest{Identifier: "admin@robocep.com.br", Password: "admin123"}, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	var body struct {
		OK   bool              `json:"ok"`
		Data map[string]string `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.OK {
		t.Fatalf("expected ok=true, got %#v", body)
	}
	if body.Data["user_type"] != "admin" || body.Data["redirect_to"] != "/admin" {
		t.Fatalf("unexpected body: %#v", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func TestAuthLoginRejectsWrongAdminPassword(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/auth/login", loginRequest{Identifier: "admin@robocep.com.br", Password: "wrong"}, nil)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}
