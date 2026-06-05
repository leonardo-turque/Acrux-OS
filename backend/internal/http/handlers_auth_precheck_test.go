package http

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"acrux-os/backend/internal/config"
	emailservice "acrux-os/backend/internal/email"
	"acrux-os/backend/internal/identity"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRegisterStartRejectsInvalidCPF(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/auth/register/start", registerPrecheckRequest{
		FullName: "Pessoa Teste", BirthDate: "2007-01-01", CPF: "11111111111", Phone: "(11) 99999-9999",
		Email: "pessoa@example.com", Password: "Senha#Forte1", PasswordConfirmation: "Senha#Forte1",
		ResponsibleFullName: "Responsavel Teste", ResponsibleEmail: "responsavel@example.com", ResponsibleCPF: "529.982.247-25", ResponsiblePhone: "(11) 98888-7777",
	}, nil)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func TestRegisterStartRejectsInvalidResponsibleCPF(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/auth/register/start", registerPrecheckRequest{
		FullName: "Pessoa Teste", BirthDate: "2007-01-01", CPF: "529.982.247-25", Phone: "(11) 99999-9999",
		Email: "pessoa@example.com", Password: "Senha#Forte1", PasswordConfirmation: "Senha#Forte1",
		ResponsibleFullName: "Responsavel Teste", ResponsibleEmail: "responsavel@example.com", ResponsibleCPF: "000.000.000-00", ResponsiblePhone: "(11) 98888-7777",
	}, nil)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}

func TestRegisterStartRemovesPendingRequestWhenEmailSendFails(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	smtpPort := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()

	srv.emailer = emailservice.NewService(config.EmailConfig{
		SMTPHost:      "127.0.0.1",
		SMTPPort:      smtpPort,
		SMTPTimeout:   50 * time.Millisecond,
		SMTPFromEmail: "no-reply@robocep.com.br",
		SMTPUseTLS:    false,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	cpfHash, err := identity.HashCPF("52998224725", "pepper")
	if err != nil {
		t.Fatalf("hash cpf: %v", err)
	}

	registrationID := "11111111-1111-1111-1111-111111111111"
	now := time.Now().UTC()
	birthDate := time.Date(2007, 1, 1, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery("SELECT EXISTS \\(\\s*SELECT 1 FROM users").
		WithArgs("pessoa@robocep.com.br", cpfHash).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT EXISTS \\(\\s*SELECT 1 FROM registration_requests").
		WithArgs("pessoa@robocep.com.br", cpfHash).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("INSERT INTO registration_requests").
		WithArgs(
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "registration_token_hash", "full_name", "cpf_hash", "cpf_last4", "cpf_normalized", "cpf_display",
			"birth_date", "phone", "phone_normalized", "phone_display", "responsible_full_name", "responsible_email",
			"responsible_cpf", "responsible_phone", "email", "password_hash", "status", "email_verified_at",
			"face_enrolled", "face_model", "face_detector_backend", "face_distance_metric", "face_embedding",
			"rejected_reason", "approved_user_id", "approved_area", "reviewed_at", "created_at", "updated_at",
		}).AddRow(
			registrationID,
			"hashed-token",
			"Pessoa Teste",
			cpfHash,
			"4725",
			"52998224725",
			"529.982.247-25",
			birthDate,
			"+5511999999999",
			"+5511999999999",
			"(11) 99999-9999",
			"Responsavel Teste",
			"responsavel@example.com",
			"39053344705",
			"+5511988887777",
			"pessoa@robocep.com.br",
			"password-hash",
			"pending_email_verification",
			nil,
			false,
			nil,
			nil,
			nil,
			[]byte("[]"),
			nil,
			nil,
			nil,
			nil,
			now,
			now,
		))
	mock.ExpectExec("UPDATE email_verification_codes SET consumed_at = NOW\\(\\) WHERE registration_request_id = \\$1 AND consumed_at IS NULL").
		WithArgs(registrationID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO email_verification_codes").
		WithArgs(registrationID, "pessoa@robocep.com.br", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("DELETE FROM registration_requests").
		WithArgs(registrationID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/auth/register/start", registerPrecheckRequest{
		FullName:             "Pessoa Teste",
		BirthDate:            "2007-01-01",
		CPF:                  "529.982.247-25",
		Phone:                "(11) 99999-9999",
		Email:                "pessoa@robocep.com.br",
		Password:             "Senha#Forte1",
		PasswordConfirmation: "Senha#Forte1",
		ResponsibleFullName:  "Responsavel Teste",
		ResponsibleEmail:     "responsavel@example.com",
		ResponsibleCPF:       "390.533.447-05",
		ResponsiblePhone:     "(11) 98888-7777",
	}, nil)

	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), emailSendUnavailableMessage) {
		t.Fatalf("expected unavailable guidance, got %s", resp.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected DB interactions: %v", err)
	}
}
