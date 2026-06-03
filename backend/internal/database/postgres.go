package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"sirius-os/backend/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(ctx context.Context, cfg config.DBConfig) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("abrir conexão: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		if strings.TrimSpace(cfg.URL) != "" {
			return nil, fmt.Errorf("ping no banco: %w", err)
		}
		if createErr := ensureDatabase(ctx, cfg); createErr != nil {
			return nil, fmt.Errorf("ping no banco: %w; criar banco: %v", err, createErr)
		}
		db, err = sql.Open("pgx", cfg.DSN())
		if err != nil {
			return nil, fmt.Errorf("abrir conexão após criar banco: %w", err)
		}
		db.SetMaxOpenConns(cfg.MaxOpenConns)
		db.SetMaxIdleConns(cfg.MaxIdleConns)
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
		pingCtx, cancel = context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := db.PingContext(pingCtx); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("ping no banco após criação: %w", err)
		}
	}

	return db, nil
}

func ensureDatabase(ctx context.Context, cfg config.DBConfig) error {
	maintenance, err := sql.Open("pgx", cfg.DSNForDatabase("postgres"))
	if err != nil {
		return err
	}
	defer maintenance.Close()
	var exists bool
	if err := maintenance.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, cfg.Name).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := maintenance.ExecContext(ctx, `CREATE DATABASE `+quoteIdentifier(cfg.Name)); err != nil {
		return err
	}
	return nil
}

func quoteIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}
