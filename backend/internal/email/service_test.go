package email

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"acrux-os/backend/internal/config"
)

func TestBuildMIMEMessageEncodesUTF8HeadersAndQuotedPrintableParts(t *testing.T) {
	message, err := buildMIMEMessage(
		"Acrux OS",
		"no-reply@robocep.com.br",
		"pessoa@example.com",
		"Código de verificação - Acrux OS",
		"Olá,\n\nSeu código é: 947762",
		`<!doctype html><html><head><meta charset="UTF-8"></head><body>Olá</body></html>`,
	)
	if err != nil {
		t.Fatalf("build message: %v", err)
	}
	raw := string(message)
	parsed, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse message: %v", err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(parsed.Header.Get("Subject"))
	if err != nil {
		t.Fatalf("decode subject: %v", err)
	}
	if subject != "Código de verificação - Acrux OS" {
		t.Fatalf("subject mismatch: got %q", subject)
	}
	if strings.Contains(raw, "Subject: Código") {
		t.Fatal("expected UTF-8 subject to be MIME-word encoded, got raw accented subject header")
	}
	for _, want := range []string{
		"MIME-Version: 1.0",
		"Content-Type: multipart/alternative;",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Type: text/html; charset=UTF-8",
		"Content-Transfer-Encoding: quoted-printable",
		"Ol=C3=A1",
		`<meta charset=3D"UTF-8">`,
	} {
		if !strings.Contains(raw, want) {
			t.Fatalf("expected message to contain %q\n%s", want, raw)
		}
	}
}

func TestSMTPAttemptsUseProductionFallbackOrder(t *testing.T) {
	svc := NewService(config.EmailConfig{
		SMTPHost:          config.DefaultSMTPHost,
		SMTPPort:          587,
		SMTPFromEmail:     config.DefaultSMTPFromEmail,
		SMTPFromName:      config.DefaultSMTPFromName,
		SMTPUsername:      config.DefaultSMTPUsername,
		SMTPPassword:      config.DefaultSMTPPassword,
		SMTPTLSServerName: "mail.robocep.com.br",
		SMTPUseStartTLS:   true,
	}, nil)

	attempts := svc.smtpAttempts()
	if len(attempts) != 4 {
		t.Fatalf("expected 4 production fallback attempts, got %d", len(attempts))
	}

	expected := []struct {
		name        string
		port        int
		tls         bool
		startTLS    bool
		authEnabled bool
		tlsName     string
	}{
		{"587 STARTTLS AUTH", 587, false, true, true, config.DefaultSMTPTLSServerName},
		{"465 TLS AUTH", 465, true, false, true, config.DefaultSMTPTLSServerName},
		{"25 sem AUTH", 25, false, false, false, ""},
		{"25 STARTTLS AUTH", 25, false, true, true, config.DefaultSMTPTLSServerName},
	}
	for i, want := range expected {
		got := attempts[i]
		if got.name != want.name || got.port != want.port || got.useTLS != want.tls || got.useStartTLS != want.startTLS || got.authEnabled != want.authEnabled || got.tlsServerName != want.tlsName {
			t.Fatalf("attempt %d mismatch: got %+v want %+v", i+1, got, want)
		}
	}
}

func TestSendTemplateRetriesUntilAttemptSucceedsWithoutAuth(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	var authCommands atomic.Int32
	accepted := make(chan struct{}, 1)
	go serveMinimalSMTP(t, listener, accepted, &authCommands)

	_, portText, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatalf("split host/port: %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("atoi: %v", err)
	}
	badPort := unusedTCPPort(t)

	svc := NewService(config.EmailConfig{
		SMTPTimeout:   time.Second,
		SMTPFromEmail: "no-reply@robocep.com.br",
		SMTPFromName:  "Acrux OS",
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	err = svc.sendTemplateWithAttempts(context.Background(), "pessoa@example.com", "Teste", "plain", "<p>html</p>", []smtpAttempt{
		{name: "falha inicial", host: "127.0.0.1", port: badPort, fromEmail: "no-reply@robocep.com.br"},
		{name: "25 sem AUTH", host: "127.0.0.1", port: port, fromEmail: "no-reply@robocep.com.br", authEnabled: false},
	})
	if err != nil {
		t.Fatalf("expected retry to succeed: %v", err)
	}
	select {
	case <-accepted:
	case <-time.After(time.Second):
		t.Fatal("expected SMTP listener to receive a connection")
	}
	if got := authCommands.Load(); got != 0 {
		t.Fatalf("expected no AUTH command for auth-disabled attempt, got %d", got)
	}
}

func TestSendVerificationCodeHonorsConfiguredTimeout(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	accepted := make(chan struct{}, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		accepted <- struct{}{}
		defer conn.Close()
		time.Sleep(500 * time.Millisecond)
	}()

	_, portText, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatalf("split host/port: %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("atoi: %v", err)
	}

	svc := NewService(config.EmailConfig{
		SMTPTimeout: 100 * time.Millisecond,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	startedAt := time.Now()
	err = svc.sendTemplateWithAttempts(context.Background(), "pessoa@example.com", "Teste", "plain", "<p>html</p>", []smtpAttempt{
		{name: "timeout", host: "127.0.0.1", port: port, fromEmail: "no-reply@robocep.com.br"},
	})
	if err == nil {
		t.Fatal("expected SMTP timeout error")
	}
	if elapsed := time.Since(startedAt); elapsed > 350*time.Millisecond {
		t.Fatalf("expected timeout to abort quickly, got %v", elapsed)
	}
	select {
	case <-accepted:
	case <-time.After(250 * time.Millisecond):
		t.Fatal("expected test SMTP listener to receive a connection")
	}
}

func serveMinimalSMTP(t *testing.T, listener net.Listener, accepted chan<- struct{}, authCommands *atomic.Int32) {
	t.Helper()
	conn, err := listener.Accept()
	if err != nil {
		return
	}
	defer conn.Close()
	accepted <- struct{}{}

	rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	writeSMTPLine(t, rw, "220 localhost ESMTP")
	for {
		line, err := rw.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.ToUpper(strings.TrimSpace(line))
		switch {
		case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
			writeSMTPLine(t, rw, "250 localhost")
		case strings.HasPrefix(cmd, "AUTH"):
			authCommands.Add(1)
			writeSMTPLine(t, rw, "535 auth disabled")
		case strings.HasPrefix(cmd, "MAIL FROM:"):
			writeSMTPLine(t, rw, "250 2.1.0 Ok")
		case strings.HasPrefix(cmd, "RCPT TO:"):
			writeSMTPLine(t, rw, "250 2.1.5 Ok")
		case strings.HasPrefix(cmd, "DATA"):
			writeSMTPLine(t, rw, "354 End data with <CR><LF>.<CR><LF>")
			for {
				dataLine, err := rw.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimSpace(dataLine) == "." {
					break
				}
			}
			writeSMTPLine(t, rw, "250 2.0.0 Ok: queued")
		case strings.HasPrefix(cmd, "QUIT"):
			writeSMTPLine(t, rw, "221 2.0.0 Bye")
			return
		default:
			writeSMTPLine(t, rw, "250 Ok")
		}
	}
}

func writeSMTPLine(t *testing.T, rw *bufio.ReadWriter, line string) {
	t.Helper()
	if _, err := rw.WriteString(line + "\r\n"); err != nil {
		t.Fatalf("write smtp response: %v", err)
	}
	if err := rw.Flush(); err != nil {
		t.Fatalf("flush smtp response: %v", err)
	}
}

func unusedTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen unused port: %v", err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}
