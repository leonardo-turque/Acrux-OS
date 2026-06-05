package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"acrux-os/backend/internal/config"
	"acrux-os/backend/internal/database"
	httpserver "acrux-os/backend/internal/http"
	"acrux-os/backend/internal/logging"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("erro ao carregar configuração", "error", err)
		os.Exit(1)
	}

	logger := logging.New(cfg.AppEnv)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg.DB)
	if err != nil {
		logger.Error("erro ao conectar no banco", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.EnsureSchema(ctx, db); err != nil {
		logger.Error("erro ao preparar schema automático", "error", err)
		os.Exit(1)
	}
	logger.Info("schema automático pronto")

	srv := httpserver.NewServer(cfg, logger, db)
	if err := srv.InitializeAdminProfile(ctx); err != nil {
		logger.Error("erro ao preparar perfil administrativo", "error", err)
		os.Exit(1)
	}
	if err := srv.Start(ctx); err != nil {
		logger.Error("erro no servidor", "error", err)
		os.Exit(1)
	}
}
