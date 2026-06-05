package http

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"acrux-os/backend/internal/auth"
	"acrux-os/backend/internal/facial"
	"acrux-os/backend/internal/facialclient"
	"acrux-os/backend/internal/identity"
	"acrux-os/backend/internal/users"
)

type internalEmailUpdateRequest struct {
	Email string `json:"email"`
}

type internalEmailTestRequest struct {
	To string `json:"to"`
}

type internalPasswordUpdateRequest struct {
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

type internalFacialSaveRequest struct {
	ImageBase64 string `json:"image_base64"`
}

func (s *Server) internalHealth(w http.ResponseWriter, r *http.Request) {
	databaseStatus := s.databaseHealthStatus(r.Context())
	facialStatus, facialReady := s.facialHealthStatus(r.Context())
	status := http.StatusOK
	if databaseStatus != "ok" || !facialReady {
		status = http.StatusServiceUnavailable
	}
	writeInternalJSON(w, status, map[string]any{
		"backend":  "ok",
		"database": databaseStatus,
		"facial": map[string]any{
			"status": facialStatus,
			"ready":  facialReady,
		},
		"time": time.Now().UTC(),
	}, "Healthcheck consolidado.")
}

func (s *Server) internalBackendHealth(w http.ResponseWriter, _ *http.Request) {
	writeInternalJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	}, "Backend disponível.")
}

func (s *Server) internalDatabaseHealth(w http.ResponseWriter, r *http.Request) {
	status := s.databaseHealthStatus(r.Context())
	httpStatus := http.StatusOK
	message := "Banco de dados disponível."
	if status != "ok" {
		httpStatus = http.StatusServiceUnavailable
		message = "Banco de dados indisponível."
	}
	writeInternalJSON(w, httpStatus, map[string]any{
		"status": status,
		"time":   time.Now().UTC(),
	}, message)
}

func (s *Server) internalFacialHealth(w http.ResponseWriter, r *http.Request) {
	status, ready := s.facialHealthStatus(r.Context())
	httpStatus := http.StatusOK
	message := "Serviço facial disponível."
	if !ready {
		httpStatus = http.StatusServiceUnavailable
		message = "Serviço facial indisponível ou em inicialização."
	}
	writeInternalJSON(w, httpStatus, map[string]any{
		"status": status,
		"ready":  ready,
		"time":   time.Now().UTC(),
	}, message)
}

func (s *Server) internalEmailTest(w http.ResponseWriter, r *http.Request) {
	var req internalEmailTestRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	to, err := identity.NormalizeEmailAddress(req.To)
	if err != nil {
		writeError(w, http.StatusBadRequest, "destinatário inválido")
		return
	}
	if err := s.emailer.SendSMTPTest(r.Context(), to); err != nil {
		s.logger.Error("erro ao enviar teste SMTP", "error", err, "to", maskEmailForLog(to))
		writeError(w, http.StatusServiceUnavailable, emailSendUnavailableMessage)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "E-mail de teste enviado."})
}

func maskEmailForLog(value string) string {
	value = strings.TrimSpace(value)
	local, domain, ok := strings.Cut(value, "@")
	if !ok || local == "" || domain == "" {
		return "***"
	}
	if len(local) <= 2 {
		return local[:1] + "***@" + domain
	}
	return local[:2] + "***@" + domain
}

func (s *Server) databaseHealthStatus(ctx context.Context) string {
	if s.db == nil {
		return "error"
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.db.PingContext(pingCtx); err != nil {
		return "error"
	}
	return "ok"
}

func (s *Server) facialHealthStatus(ctx context.Context) (string, bool) {
	checkCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	health, err := s.facialClient.Health(checkCtx)
	if err != nil {
		return "error", false
	}
	ready, err := s.facialClient.Ready(checkCtx)
	if err != nil {
		return health, false
	}
	return health, ready.Status == "ready" && ready.ModelLoaded && ready.DetectorLoaded
}

func (s *Server) internalAdminMe(w http.ResponseWriter, r *http.Request) {
	profile, err := s.adminProfile.Get(r.Context())
	if err != nil {
		s.writeInternalRepositoryError(w, "consultar perfil administrativo", err)
		return
	}
	writeInternalJSON(w, http.StatusOK, serializeInternalAdminProfile(profile.Email, profile.FaceEnrolled), "Perfil administrativo carregado.")
}

func (s *Server) internalAdminFacialStatus(w http.ResponseWriter, r *http.Request) {
	profile, err := s.adminProfile.Get(r.Context())
	if err != nil {
		s.writeInternalRepositoryError(w, "consultar status facial administrativo", err)
		return
	}
	writeInternalJSON(w, http.StatusOK, map[string]any{
		"userId":                  profile.Email,
		"isAdmin":                 true,
		"hasFacial":               profile.FaceEnrolled,
		"shouldPromptFacialSetup": !profile.FaceEnrolled,
	}, "Status facial administrativo carregado.")
}

func (s *Server) internalAdminUpdateEmail(w http.ResponseWriter, r *http.Request) {
	var req internalEmailUpdateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Dados inválidos.")
		return
	}
	email, err := identity.NormalizeMemberEmail(req.Email)
	if err != nil {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Email administrativo deve usar @"+identity.MemberEmailDomain+".")
		return
	}
	if err := s.adminProfile.UpdateEmail(r.Context(), email); err != nil {
		s.writeInternalRepositoryError(w, "alterar email administrativo", err)
		return
	}
	s.adminCredentialsMu.Lock()
	s.adminEmail = email
	s.adminCredentialsMu.Unlock()
	_ = s.ops.Audit(r.Context(), "admin", email, "admin.email_changed", "admin_profile", email, getClientIP(r), nil)
	writeInternalJSON(w, http.StatusOK, map[string]any{"email": email}, "Email administrativo alterado com sucesso.")
}

func (s *Server) internalAdminUpdatePassword(w http.ResponseWriter, r *http.Request) {
	var req internalPasswordUpdateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Dados inválidos.")
		return
	}
	if req.Password != req.PasswordConfirmation {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Senhas não conferem.")
		return
	}
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		writeInternalWeakPasswordError(w)
		return
	}
	hash, err := auth.HashPassword(req.Password, s.argon2Conf)
	if err != nil {
		s.writeInternalRepositoryError(w, "gerar hash administrativo", err)
		return
	}
	if err := s.adminProfile.UpdatePassword(r.Context(), hash); err != nil {
		s.writeInternalRepositoryError(w, "alterar senha administrativa", err)
		return
	}
	s.adminCredentialsMu.Lock()
	s.adminPasswordHash = hash
	s.adminCredentialsMu.Unlock()
	_ = s.ops.Audit(r.Context(), "admin", s.currentAdminEmail(), "admin.password_changed", "admin_profile", s.currentAdminEmail(), getClientIP(r), nil)
	writeInternalJSON(w, http.StatusOK, map[string]any{}, "Senha administrativa alterada com sucesso.")
}

func (s *Server) internalAdminSaveFacial(w http.ResponseWriter, r *http.Request) {
	var req internalFacialSaveRequest
	if err := decodeJSON(w, r, &req); err != nil || strings.TrimSpace(req.ImageBase64) == "" {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Imagem facial obrigatória.")
		return
	}
	enroll, err := s.facialClient.Enroll(r.Context(), req.ImageBase64)
	if err != nil {
		writeInternalFacialError(w, err)
		return
	}
	if !enroll.FaceDetected || enroll.FaceCount != 1 || len(enroll.Embedding) == 0 {
		writeInternalError(w, http.StatusBadRequest, "FACIAL_VALIDATION_ERROR", "É necessário exatamente um rosto na imagem.")
		return
	}
	encrypted, err := facial.EncryptEmbedding(enroll.Embedding, s.cfg.Auth.BiometricEncryptionKey)
	if err != nil {
		s.writeInternalRepositoryError(w, "cifrar template facial administrativo", err)
		return
	}
	if err := s.adminProfile.SaveFace(r.Context(), encrypted, firstNonEmpty(enroll.Model, s.cfg.Face.Model), firstNonEmpty(enroll.DetectorBackend, s.cfg.Face.DetectorBackend), s.cfg.Face.DistanceMetric); err != nil {
		s.writeInternalRepositoryError(w, "salvar template facial administrativo", err)
		return
	}
	_ = s.ops.Audit(r.Context(), "admin", s.currentAdminEmail(), "admin.facial_saved", "admin_profile", s.currentAdminEmail(), getClientIP(r), nil)
	writeInternalJSON(w, http.StatusOK, map[string]any{"hasFacial": true}, "Facial administrativa cadastrada com sucesso.")
}

func (s *Server) internalAdminDeleteFacial(w http.ResponseWriter, r *http.Request) {
	if err := s.adminProfile.DeleteFace(r.Context()); err != nil {
		s.writeInternalRepositoryError(w, "remover template facial administrativo", err)
		return
	}
	_ = s.ops.Audit(r.Context(), "admin", s.currentAdminEmail(), "admin.facial_deleted", "admin_profile", s.currentAdminEmail(), getClientIP(r), nil)
	writeInternalJSON(w, http.StatusOK, map[string]any{"hasFacial": false}, "Facial administrativa removida com sucesso.")
}

func (s *Server) internalAdminListUsers(w http.ResponseWriter, r *http.Request) {
	items, err := s.users.ListUsersForAdmin(r.Context())
	if err != nil {
		s.writeInternalRepositoryError(w, "listar usuários para administração", err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, s.serializeAdminUser(r.Context(), item))
	}
	writeInternalJSON(w, http.StatusOK, map[string]any{"items": out}, "Usuários carregados com sucesso.")
}

func (s *Server) internalAdminUpdateUserEmail(w http.ResponseWriter, r *http.Request) {
	var req internalEmailUpdateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Dados inválidos.")
		return
	}
	email, err := identity.NormalizeMemberEmail(req.Email)
	if err != nil {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Email do membro deve usar @"+identity.MemberEmailDomain+".")
		return
	}
	userID := r.PathValue("id")
	if err := s.users.AdminUpdateEmail(r.Context(), userID, email); err != nil {
		if errors.Is(err, users.ErrUserNotFound) {
			writeInternalError(w, http.StatusNotFound, "NOT_FOUND", "Usuário não encontrado.")
			return
		}
		if errors.Is(err, users.ErrDuplicateUser) {
			writeInternalError(w, http.StatusConflict, "EMAIL_IN_USE", "Email já cadastrado.")
			return
		}
		s.writeInternalRepositoryError(w, "alterar email de usuário", err)
		return
	}
	_ = s.ops.Audit(r.Context(), "admin", s.currentAdminEmail(), "user.email_changed_by_admin", "user", userID, getClientIP(r), nil)
	writeInternalJSON(w, http.StatusOK, map[string]any{"id": userID, "email": email}, "Email do usuário alterado com sucesso.")
}

func (s *Server) internalAdminUpdateUserPassword(w http.ResponseWriter, r *http.Request) {
	var req internalPasswordUpdateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Dados inválidos.")
		return
	}
	if req.Password != req.PasswordConfirmation {
		writeInternalError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Senhas não conferem.")
		return
	}
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		writeInternalWeakPasswordError(w)
		return
	}
	hash, err := auth.HashPassword(req.Password, s.argon2Conf)
	if err != nil {
		s.writeInternalRepositoryError(w, "gerar hash de senha de usuário", err)
		return
	}
	userID := r.PathValue("id")
	if err := s.users.ChangePassword(r.Context(), userID, hash); err != nil {
		if errors.Is(err, users.ErrUserNotFound) {
			writeInternalError(w, http.StatusNotFound, "NOT_FOUND", "Usuário não encontrado.")
			return
		}
		s.writeInternalRepositoryError(w, "alterar senha de usuário", err)
		return
	}
	_ = s.ops.Audit(r.Context(), "admin", s.currentAdminEmail(), "user.password_changed_by_admin", "user", userID, getClientIP(r), nil)
	writeInternalJSON(w, http.StatusOK, map[string]any{"id": userID}, "Senha do usuário alterada com sucesso.")
}

func serializeInternalAdminProfile(email string, hasFacial bool) map[string]any {
	return map[string]any{
		"email":     email,
		"isAdmin":   true,
		"hasFacial": hasFacial,
	}
}

func (s *Server) currentAdminEmail() string {
	s.adminCredentialsMu.RLock()
	defer s.adminCredentialsMu.RUnlock()
	return s.adminEmail
}

func (s *Server) writeInternalRepositoryError(w http.ResponseWriter, operation string, err error) {
	s.logger.Error("falha em operação interna", "operation", operation, "error", err)
	if errors.Is(err, sql.ErrNoRows) {
		writeInternalError(w, http.StatusNotFound, "NOT_FOUND", "Registro não encontrado.")
		return
	}
	writeInternalError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Erro interno.")
}

func writeInternalFacialError(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	code := "FACIAL_SERVICE_ERROR"
	message := "Não foi possível validar a face."
	if facialErr, ok := err.(*facialclient.Error); ok {
		status = facialErr.StatusCode
		message = facialErr.Message
		if facialErr.Kind == "warming_up" || facialErr.Kind == "unavailable" {
			code = "FACIAL_SERVICE_UNAVAILABLE"
		}
	}
	writeInternalError(w, status, code, message)
}
