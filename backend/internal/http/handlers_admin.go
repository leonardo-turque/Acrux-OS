package http

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"acrux-os/backend/internal/auth"
	"acrux-os/backend/internal/identity"
	"acrux-os/backend/internal/users"
)

const (
	adminSessionCookieName = "acrux_admin"
	adminSessionTTL        = 12 * time.Hour
)

type adminLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type approveAreaRequest struct {
	AreaSlug  string `json:"area_slug"`
	Area      string `json:"area"`
	IsManager bool   `json:"is_manager"`
}
type approveRegistrationRequest struct {
	Area  string               `json:"area"`
	Areas []approveAreaRequest `json:"areas"`
}
type rejectRegistrationRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) adminLogin(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)
	var req adminLoginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "credenciais inválidas")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	rateKey := "admin_login:" + ip + ":" + email
	if ok, retry := s.limiter.Allow(rateKey, time.Now()); !ok {
		w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retry.Seconds()))
		writeError(w, http.StatusTooManyRequests, "muitas tentativas, aguarde")
		return
	}
	s.loginAdminWithCredentials(w, email, req.Password)
}

func (s *Server) adminLogout(w http.ResponseWriter, r *http.Request) {
	claims, ok := adminClaimsFromContext(r.Context())
	if ok {
		s.adminSessionsMu.Lock()
		delete(s.adminSessions, claims.SessionID)
		s.adminSessionsMu.Unlock()
	}
	s.clearAdminCookie(w)
	writeJSON(w, http.StatusOK, map[string]any{"message": "logout admin realizado"})
}

func (s *Server) adminMe(w http.ResponseWriter, r *http.Request) {
	_, ok := adminClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação admin inválida")
		return
	}
	s.adminCredentialsMu.RLock()
	email := s.adminEmail
	s.adminCredentialsMu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "admin": map[string]any{"email": email}})
}

func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := s.users.DashboardStats(r.Context())
	if err != nil {
		s.logger.Error("erro no dashboard admin", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pending_registrations":  stats["pending"],
		"approved_users":         stats["approved_users"],
		"rejected_registrations": stats["rejected"],
		"facial_active":          s.cfg.Face.APIURL != "",
		"backend_status":         "ok",
		"facial_status":          "configured",
	})
}

func (s *Server) adminListRegistrations(w http.ResponseWriter, r *http.Request) {
	items, err := s.users.ListRegistrations(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		s.logger.Error("erro ao listar solicitações", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, serializeRegistration(item, false, true))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) adminGetRegistration(w http.ResponseWriter, r *http.Request) {
	item, err := s.users.GetRegistrationByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "solicitação não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, serializeRegistration(item, true, true))
}

func (s *Server) adminApproveRegistration(w http.ResponseWriter, r *http.Request) {
	var req approveRegistrationRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	assignments := make([]users.AreaAssignmentInput, 0, 2)
	if len(req.Areas) > 0 {
		for _, item := range req.Areas {
			slug := strings.TrimSpace(item.AreaSlug)
			if slug == "" {
				slug = strings.TrimSpace(item.Area)
			}
			assignments = append(assignments, users.AreaAssignmentInput{AreaSlug: slug, IsManager: item.IsManager})
		}
	} else {
		assignments = append(assignments, users.AreaAssignmentInput{AreaSlug: strings.TrimSpace(req.Area)})
	}
	user, err := s.users.ApproveRegistrationWithAreas(r.Context(), r.PathValue("id"), assignments)
	if err != nil {
		s.logger.Error("erro ao aprovar cadastro", "error", err)
		writeError(w, http.StatusBadRequest, "não foi possível aprovar a solicitação")
		return
	}
	_ = s.emailer.SendRegistrationApproved(r.Context(), user.Email, user.FullName)
	_ = s.ops.Audit(r.Context(), "admin", s.currentAdminEmail(), "registration.approved", "registration_request", r.PathValue("id"), getClientIP(r), map[string]any{"user_id": user.ID})
	writeJSON(w, http.StatusOK, map[string]any{"message": "cadastro aprovado", "user": s.serializeAdminUser(r.Context(), user)})
}

func (s *Server) adminRejectRegistration(w http.ResponseWriter, r *http.Request) {
	var req rejectRegistrationRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if len(reason) < 3 {
		writeError(w, http.StatusBadRequest, "informe o motivo da rejeição")
		return
	}
	request, _ := s.users.GetRegistrationByID(r.Context(), r.PathValue("id"))
	if err := s.users.RejectRegistration(r.Context(), r.PathValue("id"), reason); err != nil {
		writeError(w, http.StatusBadRequest, "não foi possível rejeitar a solicitação")
		return
	}
	if request.Email != "" && request.EmailVerifiedAt.Valid {
		_ = s.emailer.SendRegistrationRejected(r.Context(), request.Email, reason)
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "cadastro rejeitado"})
}

func (s *Server) adminListUsers(w http.ResponseWriter, r *http.Request) {
	items, err := s.users.ListUsersForAdmin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, s.serializeAdminUser(r.Context(), item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func serializeRegistration(item users.RegistrationRequest, detailed bool, exposeSensitive bool) map[string]any {
	out := map[string]any{
		"id":              item.ID,
		"full_name":       item.FullName,
		"cpf_masked":      maskCPFLast4(item.CPFLast4),
		"email":           item.Email,
		"phone":           registrationPhoneDisplay(item),
		"birth_date":      item.BirthDate.Format("2006-01-02"),
		"status":          item.Status,
		"email_confirmed": item.EmailVerifiedAt.Valid,
		"face_enrolled":   item.FaceEnrolled,
		"created_at":      item.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":      item.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if exposeSensitive {
		out["cpf"] = registrationCPFDisplay(item)
		out["phone"] = registrationPhoneDisplay(item)
	}
	if detailed || exposeSensitive {
		out["cpf_last4"] = item.CPFLast4
		out["rejected_reason"] = nullString(item.RejectedReason)
		out["approved_area"] = nullString(item.ApprovedArea)
		out["has_face_template"] = len(item.FaceEmbedding) > 0
		out["responsible_full_name"] = item.ResponsibleFullName
		out["responsible_email"] = item.ResponsibleEmail
		out["responsible_cpf"] = identity.FormatCPF(item.ResponsibleCPF)
		out["responsible_phone"] = formatPhoneDisplay(item.ResponsiblePhone)
	}
	return out
}

func (s *Server) serializeAdminUser(ctx context.Context, u users.User) map[string]any {
	out := serializeUser(u)
	out["cpf"] = userCPFDisplay(u)
	out["phone"] = userPhoneDisplay(u)
	out["birth_date"] = u.BirthDate.Format("2006-01-02")
	out["email_confirmed"] = u.EmailVerifiedAt.Valid
	out["responsible_full_name"] = u.ResponsibleFullName
	out["responsible_email"] = u.ResponsibleEmail
	out["responsible_cpf"] = identity.FormatCPF(u.ResponsibleCPF)
	out["responsible_phone"] = formatPhoneDisplay(u.ResponsiblePhone)

	areas, err := s.ops.UserAreas(ctx, u.ID)
	if err != nil {
		out["areas"] = []map[string]any{}
		out["permissions"] = map[string]any{
			"admin":        firstNonEmpty(u.Role, "member") == "admin",
			"manager":      firstNonEmpty(u.Role, "member") == "manager",
			"area_manager": false,
		}
		return out
	}
	manager := false
	serializedAreas := make([]map[string]any, 0, len(areas))
	for _, area := range areas {
		if area.IsManager {
			manager = true
		}
		serializedAreas = append(serializedAreas, map[string]any{
			"slug":       area.Slug,
			"name":       area.Name,
			"is_manager": area.IsManager,
		})
	}
	out["areas"] = serializedAreas
	out["permissions"] = map[string]any{
		"admin":        firstNonEmpty(u.Role, "member") == "admin",
		"manager":      firstNonEmpty(u.Role, "member") == "manager",
		"area_manager": manager,
	}
	return out
}

func serializeUser(u users.User) map[string]any {
	return map[string]any{
		"id":            u.ID,
		"email":         u.Email,
		"full_name":     u.FullName,
		"cpf_masked":    maskCPFLast4(u.CPFLast4),
		"phone":         userPhoneDisplay(u),
		"area":          nullString(u.Area),
		"status":        u.Status,
		"role":          firstNonEmpty(u.Role, "member"),
		"face_enrolled": u.FaceEnrolled,
		"created_at":    u.CreatedAt.UTC().Format(time.RFC3339),
		"blocked_until": nullTime(u.BlockedUntil),
		"disabled_at":   nullTime(u.DisabledAt),
	}
}

func (s *Server) serializeAuthenticatedUser(ctx context.Context, u users.User) map[string]any {
	out := serializeUser(u)
	areas, err := s.ops.UserAreas(ctx, u.ID)
	if err != nil {
		out["areas"] = []map[string]any{}
		out["permissions"] = map[string]any{
			"admin":        false,
			"manager":      firstNonEmpty(u.Role, "member") == "manager",
			"area_manager": false,
		}
		out["role"] = firstNonEmpty(u.Role, "member")
		return out
	}

	manager := false
	serializedAreas := make([]map[string]any, 0, len(areas))
	for _, area := range areas {
		if area.IsManager {
			manager = true
		}
		serializedAreas = append(serializedAreas, map[string]any{
			"id":         area.ID,
			"slug":       area.Slug,
			"name":       area.Name,
			"is_manager": area.IsManager,
		})
	}

	role := "member"
	if manager {
		role = "manager"
	}

	out["areas"] = serializedAreas
	out["permissions"] = map[string]any{
		"admin":        false,
		"manager":      firstNonEmpty(u.Role, "member") == "manager",
		"area_manager": manager,
	}
	out["role"] = firstNonEmpty(u.Role, role)
	return out
}

func nullTime(value sql.NullTime) any {
	if value.Valid {
		return value.Time.UTC().Format(time.RFC3339)
	}
	return nil
}

func nullString(value sql.NullString) any {
	if value.Valid {
		return value.String
	}
	return nil
}

func registrationCPFDisplay(item users.RegistrationRequest) string {
	if item.CPFDisplay.Valid && strings.TrimSpace(item.CPFDisplay.String) != "" {
		return identity.FormatCPF(item.CPFDisplay.String)
	}
	if item.CPFNormalized.Valid && strings.TrimSpace(item.CPFNormalized.String) != "" {
		return identity.FormatCPF(item.CPFNormalized.String)
	}
	return maskCPFLast4(item.CPFLast4)
}

func registrationPhoneDisplay(item users.RegistrationRequest) string {
	if item.PhoneDisplay.Valid && strings.TrimSpace(item.PhoneDisplay.String) != "" {
		return item.PhoneDisplay.String
	}
	if item.PhoneNormalized.Valid && strings.TrimSpace(item.PhoneNormalized.String) != "" {
		return formatPhoneDisplay(item.PhoneNormalized.String)
	}
	return formatPhoneDisplay(item.Phone)
}

func userCPFDisplay(u users.User) string {
	if u.CPFDisplay.Valid && strings.TrimSpace(u.CPFDisplay.String) != "" {
		return identity.FormatCPF(u.CPFDisplay.String)
	}
	if u.CPFNormalized.Valid && strings.TrimSpace(u.CPFNormalized.String) != "" {
		return identity.FormatCPF(u.CPFNormalized.String)
	}
	return maskCPFLast4(u.CPFLast4)
}

func userPhoneDisplay(u users.User) string {
	if u.PhoneDisplay.Valid && strings.TrimSpace(u.PhoneDisplay.String) != "" {
		return u.PhoneDisplay.String
	}
	if u.PhoneNormalized.Valid && strings.TrimSpace(u.PhoneNormalized.String) != "" {
		return formatPhoneDisplay(u.PhoneNormalized.String)
	}
	return formatPhoneDisplay(u.Phone)
}

func (s *Server) issueAdminSession(w http.ResponseWriter, email string) error {
	sessionID, err := auth.NewOpaqueToken(32)
	if err != nil {
		return err
	}
	now := time.Now()
	expiresAt := now.Add(adminSessionTTL)
	token, err := auth.NewSignedToken(s.cfg.Admin.SessionSecret, auth.Claims{SessionID: sessionID, UserID: email, Issuer: "acrux-os-admin", Exp: expiresAt.Unix(), Iat: now.Unix()})
	if err != nil {
		return err
	}
	s.adminSessionsMu.Lock()
	s.adminSessions[sessionID] = expiresAt
	s.adminSessionsMu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: adminSessionCookieName, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: s.cfg.Auth.SessionSecureCookie, Expires: expiresAt})
	return nil
}

func (s *Server) clearAdminCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: adminSessionCookieName, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: s.cfg.Auth.SessionSecureCookie, MaxAge: -1, Expires: time.Unix(0, 0)})
}
