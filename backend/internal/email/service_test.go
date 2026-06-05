package email

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strconv"
	"testing"
	"time"

	"acrux-os/backend/internal/config"
)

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
		SMTPHost:      "127.0.0.1",
		SMTPPort:      port,
		SMTPTimeout:   100 * time.Millisecond,
		SMTPFromEmail: "no-reply@robocep.com.br",
		SMTPUseTLS:    false,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	startedAt := time.Now()
	err = svc.SendVerificationCode(context.Background(), "pessoa@example.com", "123456")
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
