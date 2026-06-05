package email

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/smtp"
	"strings"
	"time"

	"acrux-os/backend/internal/config"
)

type Service struct {
	cfg    config.EmailConfig
	logger *slog.Logger
}

type smtpAttempt struct {
	number        int
	name          string
	host          string
	port          int
	fromEmail     string
	username      string
	password      string
	tlsServerName string
	useTLS        bool
	useStartTLS   bool
	authEnabled   bool
}

func NewService(cfg config.EmailConfig, logger *slog.Logger) *Service {
	return &Service{cfg: cfg, logger: logger}
}

func NewCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("gerar código: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (s *Service) SendVerificationCode(ctx context.Context, to, code string) error {
	return s.sendVerificationEmail(ctx, to, code)
}

func (s *Service) SendPasswordResetCode(ctx context.Context, to, code string) error {
	return s.sendCode(ctx, to, code, "Recuperação de senha — Acrux OS", "Use este código para redefinir sua senha no Acrux OS: %s")
}

func (s *Service) SendRegistrationApproved(ctx context.Context, to, fullName string) error {
	plain := fmt.Sprintf("Olá, %s. Seu cadastro no Acrux OS foi aprovado. Você já pode acessar o sistema.", firstName(fullName))
	html := cardHTML("Seu cadastro foi aprovado", plain)
	return s.sendTemplate(ctx, to, "Seu cadastro foi aprovado", plain, html)
}

func (s *Service) SendRegistrationRejected(ctx context.Context, to, reason string) error {
	plain := "Sua solicitação de cadastro no Acrux OS foi rejeitada. Motivo: " + reason
	return s.sendTemplate(ctx, to, "Atualização sobre seu cadastro", plain, cardHTML("Atualização sobre seu cadastro", plain))
}

func (s *Service) SendAccountBlocked(ctx context.Context, to, reason string) error {
	plain := "Seu acesso ao Acrux OS foi temporariamente bloqueado. Motivo: " + reason
	return s.sendTemplate(ctx, to, "Seu acesso foi temporariamente bloqueado", plain, cardHTML("Acesso temporariamente bloqueado", plain))
}

func (s *Service) SendAdjustmentReviewed(ctx context.Context, to string, approved bool) error {
	title := "Ajuste de ponto rejeitado"
	if approved {
		title = "Ajuste de ponto aprovado"
	}
	plain := "Seu pedido de ajuste de ponto no Acrux OS foi atualizado: " + title + "."
	return s.sendTemplate(ctx, to, title, plain, cardHTML(title, plain))
}

func (s *Service) SendSMTPTest(ctx context.Context, to string) error {
	plain := "Teste de envio SMTP do Acrux OS concluído com sucesso."
	return s.sendTemplate(ctx, to, "Teste SMTP - Acrux OS", plain, cardHTML("Teste SMTP", plain))
}

func (s *Service) sendCode(ctx context.Context, to, code, subject, bodyFormat string) error {
	plain := fmt.Sprintf(bodyFormat, code)
	html := codeHTML(subject, code)
	return s.sendTemplate(ctx, to, subject, plain, html)
}

func (s *Service) sendVerificationEmail(ctx context.Context, to, code string) error {
	subject := "Código de verificação - Acrux OS"
	plain := fmt.Sprintf("Olá,\n\nSeu código de verificação do Acrux OS é:\n\n%s\n\nEste código expira em alguns minutos.\n\nSe você não solicitou este cadastro, ignore este e-mail.\n\nAcrux OS", code)
	html := codeHTML(subject, code)
	return s.sendTemplate(ctx, to, subject, plain, html)
}

func (s *Service) sendTemplate(ctx context.Context, to, subject, plain, html string) error {
	return s.sendTemplateWithAttempts(ctx, to, subject, plain, html, s.smtpAttempts())
}

func (s *Service) sendTemplateWithAttempts(ctx context.Context, to, subject, plain, html string, attempts []smtpAttempt) error {
	if len(attempts) == 0 {
		return fmt.Errorf("nenhuma tentativa SMTP configurada")
	}
	ctx, cancel := s.withOverallTimeout(ctx, len(attempts))
	defer cancel()

	var failures []error
	for i, attempt := range attempts {
		attempt.number = i + 1
		if err := s.sendWithAttempt(ctx, attempt, to, subject, plain, html); err != nil {
			failures = append(failures, fmt.Errorf("tentativa %d %s: %w", i+1, attempt.name, err))
			s.logSMTPAttempt(ctx, "smtp tentativa falhou", slog.LevelError, attempt, to, err, "failed")
			if ctx.Err() != nil {
				break
			}
			continue
		}
		s.logSMTPAttempt(ctx, "smtp envio concluído", slog.LevelInfo, attempt, to, nil, "queued")
		return nil
	}
	if len(failures) == 0 && ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("todas as tentativas SMTP falharam: %w", errors.Join(failures...))
}

func (s *Service) sendWithAttempt(ctx context.Context, attempt smtpAttempt, to, subject, plain, html string) error {
	if strings.TrimSpace(attempt.host) == "" {
		return fmt.Errorf("host SMTP não configurado")
	}
	if attempt.port <= 0 {
		return fmt.Errorf("porta SMTP inválida")
	}
	if strings.TrimSpace(attempt.fromEmail) == "" {
		return fmt.Errorf("remetente SMTP não configurado")
	}
	if attempt.authEnabled && (strings.TrimSpace(attempt.username) == "" || strings.TrimSpace(attempt.password) == "") {
		return fmt.Errorf("autenticação SMTP habilitada sem usuário ou senha")
	}

	attemptCtx, cancel := s.withAttemptTimeout(ctx)
	defer cancel()
	select {
	case <-attemptCtx.Done():
		return attemptCtx.Err()
	default:
	}

	s.logSMTPAttempt(attemptCtx, "smtp tentativa iniciada", slog.LevelInfo, attempt, to, nil, "started")

	from := attempt.fromEmail
	if fromName := firstNonEmpty(s.cfg.SMTPFromName, config.DefaultSMTPFromName); fromName != "" {
		from = fmt.Sprintf("%s <%s>", fromName, attempt.fromEmail)
	}
	boundary := "acrux-os-email-boundary"
	message := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary=" + boundary,
		"",
		"--" + boundary,
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
		"",
		plain,
		"--" + boundary,
		"Content-Type: text/html; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
		"",
		html,
		"--" + boundary + "--",
	}, "\r\n")
	addr := net.JoinHostPort(attempt.host, fmt.Sprintf("%d", attempt.port))
	dialer := &net.Dialer{}
	var conn net.Conn
	var err error
	if attempt.useTLS {
		conn, err = (&tls.Dialer{
			NetDialer: dialer,
			Config:    attempt.tlsConfig(),
		}).DialContext(attemptCtx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(attemptCtx, "tcp", addr)
	}
	if err != nil {
		return err
	}
	if deadline, ok := attemptCtx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	client, err := smtp.NewClient(conn, attempt.host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer client.Close()

	if attempt.useStartTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(attempt.tlsConfig()); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("servidor SMTP não anunciou STARTTLS")
		}
	}

	if attempt.authEnabled {
		if err := authenticate(client, attempt); err != nil {
			return err
		}
	}
	if err := client.Mail(attempt.fromEmail); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte(message)); err != nil {
		_ = w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}

func (s *Service) smtpAttempts() []smtpAttempt {
	base := smtpAttempt{
		host:      firstNonEmpty(s.cfg.SMTPHost, config.DefaultSMTPHost),
		fromEmail: firstNonEmpty(s.cfg.SMTPFromEmail, config.DefaultSMTPFromEmail),
		username:  firstNonEmpty(s.cfg.SMTPUsername, config.DefaultSMTPUsername),
		password:  firstNonEmpty(s.cfg.SMTPPassword, config.DefaultSMTPPassword),
	}
	base.tlsServerName = smtpTLSServerName(base.host, s.cfg.SMTPTLSServerName)
	return []smtpAttempt{
		smtpAttempt{name: "587 STARTTLS AUTH", host: base.host, port: 587, fromEmail: base.fromEmail, username: base.username, password: base.password, tlsServerName: base.tlsServerName, useStartTLS: true, authEnabled: true},
		smtpAttempt{name: "465 TLS AUTH", host: base.host, port: 465, fromEmail: base.fromEmail, username: base.username, password: base.password, tlsServerName: base.tlsServerName, useTLS: true, authEnabled: true},
		smtpAttempt{name: "25 sem AUTH", host: base.host, port: 25, fromEmail: base.fromEmail, useTLS: false, useStartTLS: false, authEnabled: false},
		smtpAttempt{name: "25 STARTTLS AUTH", host: base.host, port: 25, fromEmail: base.fromEmail, username: base.username, password: base.password, tlsServerName: base.tlsServerName, useStartTLS: true, authEnabled: true},
	}
}

func smtpTLSServerName(host, configured string) string {
	if strings.EqualFold(strings.TrimSpace(host), config.DefaultSMTPHost) {
		return config.DefaultSMTPTLSServerName
	}
	return firstNonEmpty(configured, host)
}

func (a smtpAttempt) tlsConfig() *tls.Config {
	serverName := strings.TrimSpace(a.tlsServerName)
	if serverName == "" {
		serverName = a.host
	}
	return &tls.Config{ServerName: serverName, MinVersion: tls.VersionTLS12}
}

func authenticate(client *smtp.Client, attempt smtpAttempt) error {
	ok, authLine := client.Extension("AUTH")
	if !ok {
		return fmt.Errorf("servidor SMTP não anunciou AUTH")
	}
	authLine = strings.ToUpper(authLine)
	if strings.Contains(authLine, "LOGIN") {
		return client.Auth(&loginAuth{username: attempt.username, password: attempt.password})
	}
	if strings.Contains(authLine, "PLAIN") {
		return client.Auth(smtp.PlainAuth("", attempt.username, attempt.password, attempt.host))
	}
	return fmt.Errorf("servidor SMTP não anunciou AUTH LOGIN ou PLAIN")
}

type loginAuth struct {
	username string
	password string
	step     int
}

func (a *loginAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(_ []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch a.step {
	case 0:
		a.step++
		return []byte(a.username), nil
	case 1:
		a.step++
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("desafio AUTH LOGIN inesperado")
	}
}

func (s *Service) withAttemptTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := s.cfg.SMTPTimeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return context.WithTimeout(ctx, timeout)
}

func (s *Service) withOverallTimeout(ctx context.Context, attempts int) (context.Context, context.CancelFunc) {
	timeout := s.cfg.SMTPTimeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	total := timeout * time.Duration(attempts)
	if total > time.Minute {
		total = time.Minute
	}
	return context.WithTimeout(ctx, total)
}

func cardHTML(title, body string) string {
	return `<!doctype html><html><body style="margin:0;background:#f4f6f8;color:#17202a;font-family:Arial,sans-serif"><table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="padding:32px 12px"><tr><td align="center"><table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:560px;background:#ffffff;border:1px solid #dde3ea;border-radius:12px;padding:28px"><tr><td><p style="margin:0 0 8px;color:#1d4ed8;font-size:12px;font-weight:700;letter-spacing:.08em;text-transform:uppercase">Acrux OS</p><h1 style="margin:0 0 16px;font-size:24px;line-height:1.2">` + escapeHTML(title) + `</h1><p style="margin:0;color:#344054;font-size:16px;line-height:1.5">` + escapeHTML(body) + `</p></td></tr></table></td></tr></table></body></html>`
}

func codeHTML(title, code string) string {
	return `<!doctype html><html><body style="margin:0;background:#f4f6f8;color:#17202a;font-family:Arial,sans-serif"><table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="padding:32px 12px"><tr><td align="center"><table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:560px;background:#ffffff;border:1px solid #dde3ea;border-radius:12px;padding:28px"><tr><td><p style="margin:0 0 8px;color:#1d4ed8;font-size:12px;font-weight:700;letter-spacing:.08em;text-transform:uppercase">Acrux OS</p><h1 style="margin:0 0 16px;font-size:24px;line-height:1.2">` + escapeHTML(title) + `</h1><p style="margin:0 0 16px;color:#344054;font-size:16px;line-height:1.5">Olá,</p><p style="margin:0 0 12px;color:#344054;font-size:16px;line-height:1.5">Seu código de verificação do Acrux OS é:</p><p style="margin:0 0 16px;color:#101828;font-size:28px;line-height:1.2;font-weight:700;letter-spacing:.16em">` + escapeHTML(code) + `</p><p style="margin:0 0 16px;color:#344054;font-size:16px;line-height:1.5">Este código expira em alguns minutos.</p><p style="margin:0;color:#667085;font-size:14px;line-height:1.5">Se você não solicitou este cadastro, ignore este e-mail.</p></td></tr></table></td></tr></table></body></html>`
}

func (s *Service) logSMTPAttempt(ctx context.Context, message string, level slog.Level, attempt smtpAttempt, to string, err error, result string) {
	if s.logger == nil {
		return
	}
	attrs := []any{
		"attempt", attempt.number,
		"host", attempt.host,
		"port", attempt.port,
		"use_tls", attempt.useTLS,
		"use_starttls", attempt.useStartTLS,
		"auth_enabled", attempt.authEnabled,
		"tls_server_name", attempt.logTLSServerName(),
		"from", attempt.fromEmail,
		"to", maskEmail(to),
		"provider", attempt.name,
		"result", result,
	}
	if err != nil {
		attrs = append(attrs, "error", err)
	} else if result == "queued" {
		attrs = append(attrs, "queued", true)
	}
	s.logger.Log(ctx, level, message, attrs...)
}

func (a smtpAttempt) logTLSServerName() string {
	if !a.useTLS && !a.useStartTLS {
		return strings.TrimSpace(a.tlsServerName)
	}
	return firstNonEmpty(a.tlsServerName, a.host)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func maskEmail(value string) string {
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

func escapeHTML(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	return replacer.Replace(value)
}

func firstName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "membro"
	}
	parts := strings.Fields(value)
	return parts[0]
}
