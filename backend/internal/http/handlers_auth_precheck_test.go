package http

import (
	"net/http"
	"testing"
)

func TestRegisterStartRejectsInvalidCPF(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/auth/register/start", registerPrecheckRequest{
		FullName:"Pessoa Teste", BirthDate:"2007-01-01", CPF:"11111111111", Phone:"(11) 99999-9999",
		Email:"pessoa@example.com", Password:"Senha#Forte1", PasswordConfirmation:"Senha#Forte1",
		ResponsibleFullName:"Responsavel Teste", ResponsibleEmail:"responsavel@example.com", ResponsibleCPF:"529.982.247-25", ResponsiblePhone:"(11) 98888-7777",
	}, nil)
	if resp.Code != http.StatusBadRequest { t.Fatalf("expected 400, got %d", resp.Code) }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatalf("unexpected DB interactions: %v", err) }
}

func TestRegisterStartRejectsInvalidResponsibleCPF(t *testing.T) {
	srv, mock, cleanup := newAdminTestServer(t)
	defer cleanup()
	resp := performJSONRequest(t, srv.Handler(), http.MethodPost, "/api/v1/auth/register/start", registerPrecheckRequest{
		FullName: "Pessoa Teste", BirthDate: "2007-01-01", CPF: "529.982.247-25", Phone: "(11) 99999-9999",
		Email: "pessoa@example.com", Password: "Senha#Forte1", PasswordConfirmation: "Senha#Forte1",
		ResponsibleFullName: "Responsavel Teste", ResponsibleEmail: "responsavel@example.com", ResponsibleCPF: "000.000.000-00", ResponsiblePhone: "(11) 98888-7777",
	}, nil)
	if resp.Code != http.StatusBadRequest { t.Fatalf("expected 400, got %d", resp.Code) }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatalf("unexpected DB interactions: %v", err) }
}
