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
	return s.sendCode(ctx, to, code, "Confirme seu email no Acrux OS", "Use este código para confirmar seu email no Acrux OS: %s")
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
	if s.cfg.DevMode {
		s.logger.Info("[email-dev] cadastro rejeitado", "email", to)
		return nil
	}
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

func (s *Service) sendCode(ctx context.Context, to, code, subject, bodyFormat string) error {
	if s.cfg.DevMode {
		kind := "verificação"
		if strings.Contains(strings.ToLower(subject), "recuper") {
			kind = "recuperação"
		}
		s.logger.Info(fmt.Sprintf("[email-dev] código de %s para %s: %s", kind, to, code))
		return nil
	}
	plain := fmt.Sprintf(bodyFormat, code)
	html := cardHTML(subject, fmt.Sprintf("Seu código é %s. Ele expira em alguns minutos.", code))
	return s.sendTemplate(ctx, to, subject, plain, html)
}

func (s *Service) sendTemplate(ctx context.Context, to, subject, plain, html string) error {
	if s.cfg.DevMode {
		s.logger.Info("[email-dev] email operacional", "email", to, "subject", subject)
		return nil
	}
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
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	client, err := smtp.NewClient(conn, s.cfg.SMTPHost)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer client.Close()
	if s.cfg.SMTPUseTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: s.cfg.SMTPHost, MinVersion: tls.VersionTLS12}); err != nil {
				return err
			}
		}
	}
	if s.cfg.SMTPUsername != "" || s.cfg.SMTPPassword != "" {
		auth := smtp.PlainAuth("", s.cfg.SMTPUsername, s.cfg.SMTPPassword, s.cfg.SMTPHost)
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	if err := client.Mail(s.cfg.SMTPFromEmail); err != nil {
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
	return client.Quit()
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
