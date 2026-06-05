package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"acrux-os/backend/internal/config"
	emailservice "acrux-os/backend/internal/email"
)

func main() {
	to := flag.String("to", "", "destinatário do email de teste")
	flag.Parse()
	if *to == "" {
		fmt.Fprintln(os.Stderr, "uso: go run ./cmd/smtp_test -to email@exemplo.com")
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuração inválida: %v\n", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Email.SMTPTimeout+5*time.Second)
	defer cancel()

	if err := emailservice.NewService(cfg.Email, logger).SendSMTPTest(ctx, *to); err != nil {
		fmt.Fprintf(os.Stderr, "falha no teste SMTP: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("teste SMTP enviado com sucesso")
}
