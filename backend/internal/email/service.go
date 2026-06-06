package email

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"acrux-os/backend/internal/config"
)

type Service struct {
	cfg    config.EmailConfig
	logger *slog.Logger
}

const platformLoginURL = "https://painel-acrux.robocep.com.br/login"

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
	subject := "Recuperação de senha - Acrux OS"
	plain := plainEmail("Recuperação de senha", []string{
		"Olá,",
		fmt.Sprintf("Use este código para redefinir sua senha no Acrux OS: %s", code),
		"Este código expira em 15 minutos.",
		"Se você não solicitou a recuperação de senha, ignore este e-mail.",
	})
	html := codeHTML("Recuperação de senha", "Use o código abaixo para redefinir sua senha:", code, "Se você não solicitou a recuperação de senha, ignore este e-mail.")
	return s.sendTemplate(ctx, to, subject, plain, html)
}

func (s *Service) SendRegistrationApproved(ctx context.Context, to, _ string) error {
	plain := plainEmail("Seu cadastro foi aprovado", []string{
		"Olá,",
		"Seu cadastro no Acrux OS foi aprovado.",
		"Você já pode acessar a plataforma com suas credenciais.",
		"Acessar Acrux OS: " + platformLoginURL,
	})
	html := cardHTML("Seu cadastro foi aprovado", []string{
		"Olá,",
		"Seu cadastro no Acrux OS foi aprovado.",
		"Você já pode acessar a plataforma com suas credenciais.",
	}, cta{Label: "Acessar Acrux OS", URL: platformLoginURL})
	return s.sendTemplate(ctx, to, "Seu cadastro foi aprovado - Acrux OS", plain, html)
}

func (s *Service) SendRegistrationRejected(ctx context.Context, to, reason string) error {
	plain := plainEmail("Atualização sobre seu cadastro", []string{
		"Olá,",
		"Sua solicitação de cadastro no Acrux OS foi rejeitada.",
		"Motivo: " + strings.TrimSpace(reason),
	})
	return s.sendTemplate(ctx, to, "Atualização sobre seu cadastro - Acrux OS", plain, cardHTML("Atualização sobre seu cadastro", []string{
		"Olá,",
		"Sua solicitação de cadastro no Acrux OS foi rejeitada.",
		"Motivo: " + strings.TrimSpace(reason),
	}, cta{}))
}

func (s *Service) SendAccountBlocked(ctx context.Context, to, reason string) error {
	plain := plainEmail("Acesso temporariamente bloqueado", []string{
		"Olá,",
		"Seu acesso ao Acrux OS foi temporariamente bloqueado.",
		"Motivo: " + strings.TrimSpace(reason),
	})
	return s.sendTemplate(ctx, to, "Seu acesso foi temporariamente bloqueado - Acrux OS", plain, cardHTML("Acesso temporariamente bloqueado", []string{
		"Olá,",
		"Seu acesso ao Acrux OS foi temporariamente bloqueado.",
		"Motivo: " + strings.TrimSpace(reason),
	}, cta{}))
}

func (s *Service) SendAdjustmentReviewed(ctx context.Context, to string, approved bool) error {
	title := "Ajuste de ponto rejeitado"
	if approved {
		title = "Ajuste de ponto aprovado"
	}
	plain := plainEmail(title, []string{
		"Olá,",
		"Seu pedido de ajuste de ponto no Acrux OS foi atualizado.",
		"Status: " + title + ".",
	})
	return s.sendTemplate(ctx, to, title+" - Acrux OS", plain, cardHTML(title, []string{
		"Olá,",
		"Seu pedido de ajuste de ponto no Acrux OS foi atualizado.",
		"Status: " + title + ".",
	}, cta{}))
}

func (s *Service) SendSMTPTest(ctx context.Context, to string) error {
	plain := plainEmail("Teste SMTP", []string{
		"Olá,",
		"Teste de envio SMTP do Acrux OS concluído com sucesso.",
	})
	return s.sendTemplate(ctx, to, "Teste SMTP - Acrux OS", plain, cardHTML("Teste SMTP", []string{
		"Olá,",
		"Teste de envio SMTP do Acrux OS concluído com sucesso.",
	}, cta{}))
}

func (s *Service) sendVerificationEmail(ctx context.Context, to, code string) error {
	subject := "Código de verificação - Acrux OS"
	plain := plainEmail("Código de verificação", []string{
		"Olá,",
		fmt.Sprintf("Seu código de verificação do Acrux OS é: %s", code),
		"Este código expira em 15 minutos.",
		"Se você não solicitou este cadastro, ignore este e-mail.",
	})
	html := codeHTML("Código de verificação", "Use o código abaixo para continuar seu cadastro:", code, "Se você não solicitou este cadastro, ignore este e-mail.")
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

	message, err := buildMIMEMessage(firstNonEmpty(s.cfg.SMTPFromName, config.DefaultSMTPFromName), attempt.fromEmail, to, subject, plain, html)
	if err != nil {
		return err
	}
	addr := net.JoinHostPort(attempt.host, fmt.Sprintf("%d", attempt.port))
	dialer := &net.Dialer{}
	var conn net.Conn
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
	if _, err := w.Write(message); err != nil {
		_ = w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}

func buildMIMEMessage(fromName, fromEmail, to, subject, plain, html string) ([]byte, error) {
	boundary, err := randomBoundary()
	if err != nil {
		return nil, err
	}

	from := sanitizeHeaderValue(fromEmail)
	if strings.TrimSpace(fromName) != "" {
		from = (&mail.Address{Name: sanitizeHeaderValue(fromName), Address: sanitizeHeaderValue(fromEmail)}).String()
	}

	var buf bytes.Buffer
	headers := []string{
		"From: " + from,
		"To: " + sanitizeHeaderValue(to),
		"Subject: " + mime.QEncoding.Encode("UTF-8", sanitizeHeaderValue(subject)),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: " + mime.FormatMediaType("multipart/alternative", map[string]string{"boundary": boundary}),
	}
	for _, header := range headers {
		buf.WriteString(header)
		buf.WriteString("\r\n")
	}
	buf.WriteString("\r\n")

	if err := writeMIMEPart(&buf, boundary, "text/plain; charset=UTF-8", plain); err != nil {
		return nil, err
	}
	if err := writeMIMEPart(&buf, boundary, "text/html; charset=UTF-8", html); err != nil {
		return nil, err
	}
	buf.WriteString("--")
	buf.WriteString(boundary)
	buf.WriteString("--\r\n")
	return buf.Bytes(), nil
}

func writeMIMEPart(buf *bytes.Buffer, boundary, contentType, body string) error {
	buf.WriteString("--")
	buf.WriteString(boundary)
	buf.WriteString("\r\n")
	buf.WriteString("Content-Type: ")
	buf.WriteString(contentType)
	buf.WriteString("\r\n")
	buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	writer := quotedprintable.NewWriter(buf)
	if _, err := writer.Write([]byte(body)); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	buf.WriteString("\r\n")
	return nil
}

func randomBoundary() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("gerar boundary MIME: %w", err)
	}
	return "acrux-os-" + hex.EncodeToString(raw), nil
}

func sanitizeHeaderValue(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	return value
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

type cta struct {
	Label string
	URL   string
}

func plainEmail(title string, paragraphs []string) string {
	var builder strings.Builder
	builder.WriteString("Acrux OS\n\n")
	builder.WriteString(title)
	builder.WriteString("\n\n")
	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		builder.WriteString(paragraph)
		builder.WriteString("\n\n")
	}
	builder.WriteString("Acrux OS\n")
	builder.WriteString("Sistema de gestão operacional\n")
	builder.WriteString("Mensagem automática. Não responda este e-mail.")
	return builder.String()
}

func cardHTML(title string, paragraphs []string, action cta) string {
	var content strings.Builder
	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		content.WriteString(`<p style="margin:0 0 16px;color:#344054;font-size:16px;line-height:1.55">`)
		content.WriteString(escapeHTML(paragraph))
		content.WriteString(`</p>`)
	}
	if action.Label != "" && action.URL != "" {
		content.WriteString(`<table role="presentation" cellspacing="0" cellpadding="0" style="margin:8px 0 20px"><tr><td style="background:#1d4ed8;border-radius:6px"><a href="`)
		content.WriteString(escapeHTML(action.URL))
		content.WriteString(`" style="display:inline-block;padding:12px 18px;color:#ffffff;font-size:15px;font-weight:700;text-decoration:none">`)
		content.WriteString(escapeHTML(action.Label))
		content.WriteString(`</a></td></tr></table>`)
	}
	return emailShell(title, content.String())
}

func codeHTML(title, intro, code, ignoreText string) string {
	spacedCode := strings.Join(strings.Split(code, ""), " ")
	body := `<p style="margin:0 0 16px;color:#344054;font-size:16px;line-height:1.55">Olá,</p>` +
		`<p style="margin:0 0 16px;color:#344054;font-size:16px;line-height:1.55">` + escapeHTML(intro) + `</p>` +
		`<div style="margin:0 0 18px;padding:18px 16px;background:#eef4ff;border:1px solid #c7d7fe;border-radius:8px;text-align:center;color:#101828;font-family:Arial,sans-serif;font-size:32px;line-height:1.2;font-weight:700;letter-spacing:.18em">` + escapeHTML(spacedCode) + `</div>` +
		`<p style="margin:0 0 16px;color:#344054;font-size:16px;line-height:1.55">Este código expira em 15 minutos.</p>` +
		`<p style="margin:0;color:#667085;font-size:14px;line-height:1.55">` + escapeHTML(ignoreText) + `</p>`
	return emailShell(title, body)
}

func emailShell(title, body string) string {
	return `<!doctype html>` +
		`<html lang="pt-BR">` +
		`<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>` + escapeHTML(title) + `</title></head>` +
		`<body style="margin:0;padding:0;background:#f3f5f7;color:#17202a;font-family:Arial,Helvetica,sans-serif">` +
		`<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="width:100%;background:#f3f5f7;padding:28px 12px">` +
		`<tr><td align="center">` +
		`<table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="width:100%;max-width:600px;background:#ffffff;border:1px solid #dde3ea;border-radius:8px">` +
		`<tr><td style="padding:30px 28px 26px">` +
		`<p style="margin:0 0 18px;color:#1d4ed8;font-size:13px;line-height:1.2;font-weight:700;text-transform:uppercase">Acrux OS</p>` +
		`<h1 style="margin:0 0 18px;color:#101828;font-size:24px;line-height:1.25;font-weight:700">` + escapeHTML(title) + `</h1>` +
		body +
		`</td></tr>` +
		`<tr><td style="padding:20px 28px;background:#fafbfc;border-top:1px solid #e6ebf1;color:#667085;font-size:13px;line-height:1.45">` +
		`<strong style="display:block;color:#344054;margin:0 0 4px">Acrux OS</strong>` +
		`Sistema de gestão operacional<br>Mensagem automática. Não responda este e-mail.` +
		`</td></tr>` +
		`</table>` +
		`</td></tr>` +
		`</table>` +
		`</body></html>`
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
