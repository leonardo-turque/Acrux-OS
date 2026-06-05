package email

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/smtp"
	"strings"

	"acrux-os/backend/internal/config"
)

type Service struct {
	cfg    config.EmailConfig
	logger *slog.Logger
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
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if strings.TrimSpace(s.cfg.SMTPHost) == "" {
		return fmt.Errorf("SMTP_HOST não configurado")
	}
	s.logSMTP("smtp envio iniciado", slog.LevelInfo, nil, to)
	from := s.cfg.SMTPFromEmail
	if strings.TrimSpace(s.cfg.SMTPFromName) != "" {
		from = fmt.Sprintf("%s <%s>", s.cfg.SMTPFromName, s.cfg.SMTPFromEmail)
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
	addr := net.JoinHostPort(s.cfg.SMTPHost, fmt.Sprintf("%d", s.cfg.SMTPPort))
	dialer := &net.Dialer{}
	var conn net.Conn
	var err error
	if s.cfg.SMTPUseTLS {
		conn, err = (&tls.Dialer{
			NetDialer: dialer,
			Config:    s.tlsConfig(),
		}).DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		s.logSMTP("smtp conexão falhou", slog.LevelError, err, to)
		return err
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	client, err := smtp.NewClient(conn, s.cfg.SMTPHost)
	if err != nil {
		_ = conn.Close()
		s.logSMTP("smtp cliente falhou", slog.LevelError, err, to)
		return err
	}
	defer client.Close()
	if s.cfg.SMTPUseStartTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(s.tlsConfig()); err != nil {
				s.logSMTP("smtp starttls falhou", slog.LevelError, err, to)
				return err
			}
		} else {
			err := fmt.Errorf("servidor SMTP não anunciou STARTTLS")
			s.logSMTP("smtp starttls indisponível", slog.LevelError, err, to)
			return err
		}
	}
	if s.cfg.SMTPUsername != "" || s.cfg.SMTPPassword != "" {
		auth := smtp.PlainAuth("", s.cfg.SMTPUsername, s.cfg.SMTPPassword, s.cfg.SMTPHost)
		if err := client.Auth(auth); err != nil {
			s.logSMTP("smtp autenticação falhou", slog.LevelError, err, to)
			return err
		}
	}
	if err := client.Mail(s.cfg.SMTPFromEmail); err != nil {
		s.logSMTP("smtp remetente rejeitado", slog.LevelError, err, to)
		return err
	}
	if err := client.Rcpt(to); err != nil {
		s.logSMTP("smtp destinatário rejeitado", slog.LevelError, err, to)
		return err
	}
	w, err := client.Data()
	if err != nil {
		s.logSMTP("smtp data falhou", slog.LevelError, err, to)
		return err
	}
	if _, err := w.Write([]byte(message)); err != nil {
		_ = w.Close()
		s.logSMTP("smtp escrita falhou", slog.LevelError, err, to)
		return err
	}
	if err := w.Close(); err != nil {
		s.logSMTP("smtp fechamento falhou", slog.LevelError, err, to)
		return err
	}
	if err := client.Quit(); err != nil {
		s.logSMTP("smtp quit falhou", slog.LevelError, err, to)
		return err
	}
	s.logSMTP("smtp envio concluído", slog.LevelInfo, nil, to)
	return nil
}

func (s *Service) tlsConfig() *tls.Config {
	serverName := strings.TrimSpace(s.cfg.SMTPTLSServerName)
	if serverName == "" {
		serverName = s.cfg.SMTPHost
	}
	return &tls.Config{ServerName: serverName, MinVersion: tls.VersionTLS12}
}

func (s *Service) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if s.cfg.SMTPTimeout <= 0 {
		return ctx, func() {}
	}
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, s.cfg.SMTPTimeout)
}

func cardHTML(title, body string) string {
	return `<!doctype html><html><body style="margin:0;background:#f4f6f8;color:#17202a;font-family:Arial,sans-serif"><table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="padding:32px 12px"><tr><td align="center"><table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:560px;background:#ffffff;border:1px solid #dde3ea;border-radius:12px;padding:28px"><tr><td><p style="margin:0 0 8px;color:#1d4ed8;font-size:12px;font-weight:700;letter-spacing:.08em;text-transform:uppercase">Acrux OS</p><h1 style="margin:0 0 16px;font-size:24px;line-height:1.2">` + escapeHTML(title) + `</h1><p style="margin:0;color:#344054;font-size:16px;line-height:1.5">` + escapeHTML(body) + `</p></td></tr></table></td></tr></table></body></html>`
}

func codeHTML(title, code string) string {
	return `<!doctype html><html><body style="margin:0;background:#f4f6f8;color:#17202a;font-family:Arial,sans-serif"><table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="padding:32px 12px"><tr><td align="center"><table role="presentation" width="100%" cellspacing="0" cellpadding="0" style="max-width:560px;background:#ffffff;border:1px solid #dde3ea;border-radius:12px;padding:28px"><tr><td><p style="margin:0 0 8px;color:#1d4ed8;font-size:12px;font-weight:700;letter-spacing:.08em;text-transform:uppercase">Acrux OS</p><h1 style="margin:0 0 16px;font-size:24px;line-height:1.2">` + escapeHTML(title) + `</h1><p style="margin:0 0 16px;color:#344054;font-size:16px;line-height:1.5">Olá,</p><p style="margin:0 0 12px;color:#344054;font-size:16px;line-height:1.5">Seu código de verificação do Acrux OS é:</p><p style="margin:0 0 16px;color:#101828;font-size:28px;line-height:1.2;font-weight:700;letter-spacing:.16em">` + escapeHTML(code) + `</p><p style="margin:0 0 16px;color:#344054;font-size:16px;line-height:1.5">Este código expira em alguns minutos.</p><p style="margin:0;color:#667085;font-size:14px;line-height:1.5">Se você não solicitou este cadastro, ignore este e-mail.</p></td></tr></table></td></tr></table></body></html>`
}

func (s *Service) logSMTP(message string, level slog.Level, err error, to string) {
	if s.logger == nil {
		return
	}
	attrs := []any{
		"host", s.cfg.SMTPHost,
		"port", s.cfg.SMTPPort,
		"tls", s.cfg.SMTPUseTLS,
		"starttls", s.cfg.SMTPUseStartTLS,
		"tls_server_name", firstNonEmpty(s.cfg.SMTPTLSServerName, s.cfg.SMTPHost),
		"from", s.cfg.SMTPFromEmail,
		"to", maskEmail(to),
	}
	if err != nil {
		attrs = append(attrs, "error", err)
	}
	s.logger.Log(context.Background(), level, message, attrs...)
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
