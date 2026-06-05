package http

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"acrux-os/backend/internal/auth"
	emailservice "acrux-os/backend/internal/email"
	"acrux-os/backend/internal/facial"
	"acrux-os/backend/internal/facialclient"
	"acrux-os/backend/internal/identity"
	"acrux-os/backend/internal/sessions"
	"acrux-os/backend/internal/users"

	"github.com/google/uuid"
)

type registerPrecheckRequest struct {
	FullName                 string `json:"full_name"`
	BirthDate                string `json:"birth_date"`
	CPF                      string `json:"cpf"`
	Phone                    string `json:"phone"`
	Email                    string `json:"email"`
	Password                 string `json:"password"`
	PasswordConfirmation     string `json:"password_confirmation"`
	ResponsibleFullName      string `json:"responsible_full_name"`
	ResponsibleFullNameCamel string `json:"responsibleFullName"`
	ResponsibleEmail         string `json:"responsible_email"`
	ResponsibleEmailCamel    string `json:"responsibleEmail"`
	ResponsibleCPF           string `json:"responsible_cpf"`
	ResponsibleCPFCamel      string `json:"responsibleCPF"`
	ResponsiblePhone         string `json:"responsible_phone"`
	ResponsiblePhoneCamel    string `json:"responsiblePhone"`
}

type registerFaceRequest struct {
	RegistrationToken string `json:"registration_token"`
	ImageBase64       string `json:"image_base64"`
}

type registerEmailVerifyRequest struct {
	RegistrationToken string `json:"registration_token"`
	RegistrationID    string `json:"registration_id"`
	Code              string `json:"code"`
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type faceLoginRequest struct {
	ImageBase64 string `json:"image_base64"`
}
type passwordForgotRequest struct {
	Email string `json:"email"`
}
type passwordVerifyCodeRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}
type passwordResetRequest struct {
	Email                string `json:"email"`
	ResetToken           string `json:"reset_token"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (s *Server) registerPrecheck(w http.ResponseWriter, r *http.Request) { s.registerStart(w, r) }

func (s *Server) registerStart(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)
	if ok, retry := s.limiter.Allow("register_start:"+ip, time.Now()); !ok {
		w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retry.Seconds()))
		writeError(w, http.StatusTooManyRequests, "muitas tentativas, aguarde")
		return
	}

	var req registerPrecheckRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados de cadastro inválidos")
		return
	}
	email, err := identity.NormalizeMemberEmail(req.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "email do membro deve usar @"+identity.MemberEmailDomain)
		return
	}
	fullName := strings.TrimSpace(req.FullName)
	responsibleFullName := strings.TrimSpace(firstText(req.ResponsibleFullName, req.ResponsibleFullNameCamel))
	responsibleEmail, err := identity.NormalizeEmailAddress(firstText(req.ResponsibleEmail, req.ResponsibleEmailCamel))
	if err != nil {
		writeError(w, http.StatusBadRequest, "email do responsável inválido")
		return
	}
	responsibleCPF := firstText(req.ResponsibleCPF, req.ResponsibleCPFCamel)
	responsiblePhoneInput := firstText(req.ResponsiblePhone, req.ResponsiblePhoneCamel)
	if req.Password == "" || req.CPF == "" || req.BirthDate == "" || fullName == "" || strings.TrimSpace(req.Phone) == "" {
		writeError(w, http.StatusBadRequest, "preencha todos os campos obrigatórios")
		return
	}
	if responsibleFullName == "" || responsibleEmail == "" || responsibleCPF == "" || strings.TrimSpace(responsiblePhoneInput) == "" {
		writeError(w, http.StatusBadRequest, "preencha os dados do responsável")
		return
	}
	if len([]rune(responsibleFullName)) < 5 || len(strings.Fields(responsibleFullName)) < 2 {
		writeError(w, http.StatusBadRequest, "nome do responsável inválido")
		return
	}
	phone, err := identity.NormalizeBRPhone(req.Phone)
	if err != nil {
		writeError(w, http.StatusBadRequest, "telefone inválido")
		return
	}
	responsiblePhone, err := identity.NormalizeBRPhone(responsiblePhoneInput)
	if err != nil {
		writeError(w, http.StatusBadRequest, "telefone do responsável inválido")
		return
	}
	if req.Password != req.PasswordConfirmation {
		writeError(w, http.StatusBadRequest, "senhas não conferem")
		return
	}
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		writeWeakPasswordError(w)
		return
	}
	if err := identity.ValidateCPF(req.CPF); err != nil {
		writeError(w, http.StatusBadRequest, "cpf inválido")
		return
	}
	if err := identity.ValidateCPF(responsibleCPF); err != nil {
		writeError(w, http.StatusBadRequest, "cpf do responsável inválido")
		return
	}
	birthDate, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "data de nascimento inválida")
		return
	}
	normalizedCPF := identity.NormalizeCPF(req.CPF)
	normalizedResponsibleCPF := identity.NormalizeCPF(responsibleCPF)
	cpfHash, err := identity.HashCPF(normalizedCPF, s.cfg.Auth.CPFHashPepper)
	if err != nil {
		writeError(w, http.StatusBadRequest, "cpf inválido")
		return
	}
	exists, err := s.users.ExistsByEmailOrCPFHash(r.Context(), email, cpfHash)
	if err != nil {
		s.logger.Error("erro ao verificar usuário existente", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "não foi possível concluir cadastro com os dados informados")
		return
	}
	pending, err := s.users.ExistsPendingRegistration(r.Context(), email, cpfHash)
	if err != nil {
		s.logger.Error("erro ao verificar solicitação existente", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if pending {
		writeError(w, http.StatusConflict, "já existe uma solicitação pendente para estes dados")
		return
	}
	passwordHash, err := auth.HashPassword(req.Password, s.argon2Conf)
	if err != nil {
		s.logger.Error("erro ao gerar hash de senha", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	registrationToken, err := auth.NewOpaqueToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	request, err := s.users.CreateRegistrationRequest(r.Context(), users.RegistrationInput{
		ID:                    uuid.NewString(),
		RegistrationTokenHash: auth.HashOpaqueToken(registrationToken),
		FullName:              fullName,
		CPFHash:               cpfHash,
		CPFLast4:              identity.CPFLast4(req.CPF),
		CPFNormalized:         normalizedCPF,
		CPFDisplay:            formatCPFDisplay(normalizedCPF),
		BirthDate:             birthDate,
		Phone:                 phone,
		PhoneNormalized:       phone,
		PhoneDisplay:          formatPhoneDisplay(phone),
		ResponsibleFullName:   responsibleFullName,
		ResponsibleEmail:      responsibleEmail,
		ResponsibleCPF:        normalizedResponsibleCPF,
		ResponsiblePhone:      responsiblePhone,
		Email:                 email,
		PasswordHash:          passwordHash,
	})
	if err != nil {
		s.logger.Error("erro ao criar solicitação de cadastro", "error", err)
		writeError(w, http.StatusInternalServerError, "não foi possível criar a solicitação")
		return
	}
	if err := s.sendRegistrationCode(r.Context(), request); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if cleanupErr := s.users.DeleteRegistrationRequest(cleanupCtx, request.ID); cleanupErr != nil {
			s.logger.Error("erro ao limpar solicitação após falha de email", "error", cleanupErr, "registration_id", request.ID)
		}
		s.logger.Error("erro ao enviar código de email", "error", err, "registration_id", request.ID)
		writeError(w, http.StatusServiceUnavailable, "Não foi possível enviar o código neste momento. Verifique se o e-mail informado está correto e tente novamente.")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"registration_id":    request.ID,
		"registration_token": registrationToken,
		"status":             request.Status,
		"expires_at":         time.Now().Add(s.cfg.Email.CodeTTL).UTC(),
		"message":            "Código de verificação enviado para o e-mail informado.",
	})
}

func (s *Server) sendRegistrationCode(ctx context.Context, request users.RegistrationRequest) error {
	code, err := emailservice.NewCode()
	if err != nil {
		return err
	}
	if err := s.users.SaveEmailVerificationCode(ctx, request.ID, request.Email, auth.HashOpaqueToken(code), time.Now().Add(s.cfg.Email.CodeTTL)); err != nil {
		return err
	}
	return s.emailer.SendVerificationCode(ctx, request.Email, code)
}

func (s *Server) resendEmailCode(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)
	if ok, retry := s.limiter.Allow("register_email_resend:"+ip, time.Now()); !ok {
		w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retry.Seconds()))
		writeError(w, http.StatusTooManyRequests, "muitas tentativas, aguarde")
		return
	}
	var req registerEmailVerifyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	request, err := s.registrationFromVerifyRequest(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusNotFound, "solicitação não encontrada")
		return
	}
	if request.Status != users.RegistrationPendingEmailVerification {
		writeError(w, http.StatusBadRequest, "solicitação não aceita novo código")
		return
	}
	if err := s.sendRegistrationCode(r.Context(), request); err != nil {
		s.logger.Error("erro ao reenviar código de email", "error", err, "registration_id", request.ID)
		writeError(w, http.StatusServiceUnavailable, "Não foi possível enviar o código neste momento. Verifique se o e-mail informado está correto e tente novamente.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "Enviamos um novo código para o seu e-mail."})
}

func (s *Server) registerFace(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)
	if ok, retry := s.limiter.Allow("register_face:"+ip, time.Now()); !ok {
		w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retry.Seconds()))
		writeError(w, http.StatusTooManyRequests, "muitas tentativas, aguarde")
		return
	}
	var req registerFaceRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados faciais inválidos")
		return
	}
	if strings.TrimSpace(req.RegistrationToken) == "" || strings.TrimSpace(req.ImageBase64) == "" {
		writeError(w, http.StatusBadRequest, "token e imagem facial são obrigatórios")
		return
	}
	enroll, err := s.facialClient.Enroll(r.Context(), req.ImageBase64)
	if err != nil {
		writeFacialClientError(w, err)
		return
	}
	if !enroll.FaceDetected || len(enroll.Embedding) == 0 {
		writeError(w, http.StatusBadRequest, "nenhum rosto detectado")
		return
	}
	request, err := s.users.AttachFaceToRegistration(r.Context(), auth.HashOpaqueToken(req.RegistrationToken), users.FaceTemplate{
		Model:           firstNonEmpty(enroll.Model, s.cfg.Face.Model),
		DetectorBackend: firstNonEmpty(enroll.DetectorBackend, s.cfg.Face.DetectorBackend),
		DistanceMetric:  s.cfg.Face.DistanceMetric,
		Embedding:       enroll.Embedding,
	})
	if err != nil {
		s.logger.Error("erro ao salvar face da solicitação", "error", err)
		writeError(w, http.StatusBadRequest, "solicitação inválida ou expirada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "face cadastrada", "registration_id": request.ID, "status": request.Status})
}

func (s *Server) registerEmailVerify(w http.ResponseWriter, r *http.Request) {
	var req registerEmailVerifyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	request, err := s.registrationFromVerifyRequest(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusNotFound, "solicitação não encontrada")
		return
	}
	code := strings.TrimSpace(req.Code)
	if len(code) != 6 {
		writeError(w, http.StatusBadRequest, "Código inválido ou expirado. Confira o código recebido ou solicite um novo envio.")
		return
	}
	updated, err := s.users.VerifyEmailCode(r.Context(), request.ID, auth.HashOpaqueToken(code), time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, "Código inválido ou expirado. Confira o código recebido ou solicite um novo envio.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "email confirmado", "registration_id": updated.ID, "status": updated.Status})
}

func (s *Server) registrationFromVerifyRequest(ctx context.Context, req registerEmailVerifyRequest) (users.RegistrationRequest, error) {
	if strings.TrimSpace(req.RegistrationToken) != "" {
		return s.users.GetRegistrationByTokenHash(ctx, auth.HashOpaqueToken(req.RegistrationToken))
	}
	if strings.TrimSpace(req.RegistrationID) != "" {
		return s.users.GetRegistrationByID(ctx, req.RegistrationID)
	}
	return users.RegistrationRequest{}, users.ErrRegistrationNotFound
}

func (s *Server) registerStatus(w http.ResponseWriter, r *http.Request) {
	request, err := s.users.GetRegistrationByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "solicitação não encontrada")
		return
	}
	writeJSON(w, http.StatusOK, serializeRegistration(request, false, false))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "credenciais inválidas")
		return
	}
	identifier := strings.TrimSpace(req.Identifier)
	if identifier == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "credenciais inválidas")
		return
	}
	rateKey := "login:" + ip + ":" + strings.ToLower(identifier)
	if ok, retry := s.limiter.Allow(rateKey, time.Now()); !ok {
		w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retry.Seconds()))
		writeError(w, http.StatusTooManyRequests, "muitas tentativas, aguarde")
		return
	}
	if strings.EqualFold(identifier, s.currentAdminEmail()) {
		s.loginAdminWithCredentials(w, identifier, req.Password)
		return
	}
	useCPF := false
	normalizedCPF := identity.NormalizeCPF(identifier)
	cpfHash := ""
	email := strings.ToLower(identifier)
	if len(normalizedCPF) == 11 {
		if err := identity.ValidateCPF(normalizedCPF); err == nil {
			useCPF = true
			cpfHash, _ = identity.HashCPF(normalizedCPF, s.cfg.Auth.CPFHashPepper)
		}
	}
	lookup, err := s.users.FindForPasswordLogin(r.Context(), email, cpfHash, useCPF)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "credenciais inválidas")
			return
		}
		s.logger.Error("erro no login", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	ok, err := auth.ComparePassword(lookup.PasswordHash, req.Password, s.argon2Conf)
	if err != nil || !ok {
		writeError(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}
	if lookup.User.Status != users.UserStatusApproved && lookup.User.Status != users.UserStatusActive {
		writeError(w, http.StatusForbidden, "acesso indisponível")
		return
	}
	if ok, err := s.users.UserCanAccess(r.Context(), lookup.User.ID); err != nil || !ok {
		writeError(w, http.StatusForbidden, "acesso temporariamente bloqueado")
		return
	}
	if err := s.issueSession(w, r, lookup.User.ID); err != nil {
		s.logger.Error("erro ao iniciar sessão", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "login realizado", "user_type": "user", "redirect_to": "/dashboard"})
}

func (s *Server) loginAdminWithCredentials(w http.ResponseWriter, identifier, password string) {
	email := strings.ToLower(strings.TrimSpace(identifier))
	s.adminCredentialsMu.RLock()
	adminEmail := s.adminEmail
	adminPasswordHash := s.adminPasswordHash
	s.adminCredentialsMu.RUnlock()
	if email == "" || password == "" || adminPasswordHash == "" {
		writeError(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}
	if email != adminEmail {
		writeError(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}
	match, err := auth.ComparePassword(adminPasswordHash, password, s.argon2Conf)
	if err != nil {
		s.logger.Error("erro no login admin", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if !match {
		writeError(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}
	if err := s.issueAdminSession(w, email); err != nil {
		s.logger.Error("erro ao iniciar sessão admin", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user_type": "admin", "redirect_to": "/admin"})
}

func (s *Server) loginFace(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)
	if ok, retry := s.limiter.Allow("face_login:"+ip, time.Now()); !ok {
		w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retry.Seconds()))
		writeError(w, http.StatusTooManyRequests, "muitas tentativas, aguarde")
		return
	}
	var req faceLoginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados faciais inválidos")
		return
	}
	if strings.TrimSpace(req.ImageBase64) == "" {
		writeError(w, http.StatusBadRequest, "imagem facial obrigatória")
		return
	}
	represent, err := s.facialClient.Represent(r.Context(), req.ImageBase64)
	if err != nil {
		writeFacialClientError(w, err)
		return
	}
	if !represent.FaceDetected || represent.FaceCount > 1 || len(represent.Embedding) == 0 {
		writeError(w, http.StatusBadRequest, "é necessário exatamente um rosto na imagem")
		return
	}
	templates, err := s.users.ListActiveFaceTemplates(r.Context())
	if err != nil {
		s.logger.Error("erro ao listar templates faciais", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	type candidate struct {
		userID   string
		distance float64
	}
	matches := []candidate{}
	for _, tpl := range templates {
		distance, err := facial.CosineDistance(represent.Embedding, tpl.Embedding)
		if err != nil {
			continue
		}
		matches = append(matches, candidate{userID: tpl.UserID, distance: distance})
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].distance < matches[j].distance })
	if len(matches) == 0 || matches[0].distance > s.cfg.Face.IdentificationThreshold {
		writeError(w, http.StatusUnauthorized, "não foi possível autenticar com reconhecimento facial")
		return
	}
	if len(matches) > 1 && matches[1].distance-matches[0].distance < s.cfg.Face.IdentificationMargin {
		writeError(w, http.StatusUnauthorized, "reconhecimento facial ambíguo")
		return
	}
	user, err := s.users.FindUserByID(r.Context(), matches[0].userID)
	if err != nil || (user.Status != users.UserStatusApproved && user.Status != users.UserStatusActive) || !user.FaceEnrolled {
		writeError(w, http.StatusUnauthorized, "não foi possível autenticar com reconhecimento facial")
		return
	}
	if ok, err := s.users.UserCanAccess(r.Context(), user.ID); err != nil || !ok {
		writeError(w, http.StatusForbidden, "acesso temporariamente bloqueado")
		return
	}
	_ = s.ops.Audit(r.Context(), "user", user.ID, "auth.face_login", "user", user.ID, getClientIP(r), map[string]any{"distance": matches[0].distance})
	if err := s.issueSession(w, r, user.ID); err != nil {
		s.logger.Error("erro ao iniciar sessão facial", "error", err)
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "login facial realizado", "distance": matches[0].distance, "threshold": s.cfg.Face.IdentificationThreshold})
}

func (s *Server) passwordForgot(w http.ResponseWriter, r *http.Request) {
	var req passwordForgotRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	email, err := identity.NormalizeMemberEmail(req.Email)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"message": "se o email existir, um código será enviado"})
		return
	}
	code, err := emailservice.NewCode()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if err := s.users.CreatePasswordResetCode(r.Context(), email, auth.HashOpaqueToken(code), time.Now().Add(s.cfg.Email.CodeTTL)); err != nil {
		s.logger.Error("erro ao criar código de recuperação", "error", err)
		writeError(w, http.StatusInternalServerError, "não foi possível preparar o código de recuperação")
		return
	}
	if err := s.emailer.SendPasswordResetCode(r.Context(), email, code); err != nil {
		s.logger.Error("erro ao enviar código de recuperação", "error", err)
		writeError(w, http.StatusServiceUnavailable, "Não foi possível enviar o código neste momento. Verifique se o e-mail informado está correto e tente novamente.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "se o email existir, um código será enviado"})
}

func (s *Server) passwordVerifyCode(w http.ResponseWriter, r *http.Request) {
	var req passwordVerifyCodeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	email, err := identity.NormalizeMemberEmail(req.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "email do membro deve usar @"+identity.MemberEmailDomain)
		return
	}
	resetToken, err := auth.NewOpaqueToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if err := s.users.VerifyPasswordResetCode(r.Context(), email, auth.HashOpaqueToken(strings.TrimSpace(req.Code)), auth.HashOpaqueToken(resetToken), time.Now()); err != nil {
		writeError(w, http.StatusBadRequest, "Código inválido ou expirado. Confira o código recebido ou solicite um novo envio.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reset_token": resetToken})
}

func (s *Server) passwordReset(w http.ResponseWriter, r *http.Request) {
	var req passwordResetRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	if req.Password != req.PasswordConfirmation {
		writeError(w, http.StatusBadRequest, "senhas não conferem")
		return
	}
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		writeWeakPasswordError(w)
		return
	}
	passwordHash, err := auth.HashPassword(req.Password, s.argon2Conf)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno")
		return
	}
	email, err := identity.NormalizeMemberEmail(req.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "email do membro deve usar @"+identity.MemberEmailDomain)
		return
	}
	if err := s.users.ResetPassword(r.Context(), email, auth.HashOpaqueToken(req.ResetToken), passwordHash); err != nil {
		writeError(w, http.StatusBadRequest, "token inválido ou expirado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "senha redefinida"})
}

func writeFacialClientError(w http.ResponseWriter, err error) {
	var clientErr *facialclient.Error
	if errors.As(err, &clientErr) {
		status := http.StatusBadRequest
		if clientErr.Kind == "timeout" {
			writeError(w, http.StatusGatewayTimeout, "a verificação demorou demais")
			return
		}
		if clientErr.Kind == "warming_up" {
			writeError(w, http.StatusServiceUnavailable, "serviço facial ainda está carregando")
			return
		}
		if clientErr.StatusCode == http.StatusUnauthorized || clientErr.StatusCode == http.StatusForbidden || clientErr.StatusCode == http.StatusServiceUnavailable {
			status = http.StatusServiceUnavailable
		}
		writeError(w, status, clientErr.Message)
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "facial não cadastrado")
		return
	}
	writeError(w, http.StatusInternalServerError, "erro interno")
}

func firstNonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sessão inválida")
		return
	}
	_ = s.sessions.Revoke(r.Context(), claims.SessionID)
	s.clearAuthCookies(w)
	writeJSON(w, http.StatusOK, map[string]any{"message": "logout realizado"})
}

func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sessão inválida")
		return
	}
	u, err := s.users.FindUserByID(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "sessão inválida")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "user": s.serializeAuthenticatedUser(r.Context(), u)})
}

func (s *Server) issueSession(w http.ResponseWriter, r *http.Request, userID string) error {
	sessionID := uuid.NewString()
	refreshToken, err := auth.NewOpaqueToken(48)
	if err != nil {
		return err
	}
	refreshHash := auth.HashOpaqueToken(refreshToken)
	expiresAt := time.Now().Add(s.cfg.Auth.JWTRefreshTTL)
	if err := s.sessions.Create(r.Context(), sessions.Session{ID: sessionID, UserID: userID, RefreshTokenHash: refreshHash, ExpiresAt: expiresAt}); err != nil {
		return err
	}
	now := time.Now().UTC()
	accessToken, err := auth.NewSignedToken(s.cfg.Auth.JWTSigningKey, auth.Claims{SessionID: sessionID, UserID: userID, Issuer: s.cfg.Auth.JWTIssuer, Iat: now.Unix(), Exp: now.Add(s.cfg.Auth.JWTAccessTTL).Unix()})
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: "acrux_access", Value: accessToken, Path: "/", HttpOnly: true, Secure: s.cfg.Auth.SessionSecureCookie, SameSite: http.SameSiteLaxMode, MaxAge: int(s.cfg.Auth.JWTAccessTTL.Seconds())})
	http.SetCookie(w, &http.Cookie{Name: s.cfg.Auth.SessionCookieName, Value: sessionID + ":" + refreshToken, Path: "/", HttpOnly: true, Secure: s.cfg.Auth.SessionSecureCookie, SameSite: http.SameSiteStrictMode, MaxAge: int(s.cfg.Auth.JWTRefreshTTL.Seconds())})
	return nil
}

func (s *Server) clearAuthCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "acrux_access", Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
	http.SetCookie(w, &http.Cookie{Name: s.cfg.Auth.SessionCookieName, Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
}

func maskCPFLast4(last4 string) string {
	if len(last4) >= 2 {
		return "***.***.***-" + last4[len(last4)-2:]
	}
	return "***.***.***-**"
}

func formatCPFDisplay(value string) string {
	digits := identity.NormalizeCPF(value)
	if len(digits) != 11 {
		return value
	}
	return digits[:3] + "." + digits[3:6] + "." + digits[6:9] + "-" + digits[9:]
}

func formatPhoneDisplay(value string) string {
	digits := strings.TrimSpace(value)
	if len(digits) == 13 && strings.HasPrefix(digits, "+55") {
		digits = digits[3:]
	}
	if len(digits) == 11 {
		return "(" + digits[:2] + ") " + digits[2:7] + "-" + digits[7:]
	}
	if len(digits) == 10 {
		return "(" + digits[:2] + ") " + digits[2:6] + "-" + digits[6:]
	}
	return value
}
