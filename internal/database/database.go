// Package database abre la conexión a PostgreSQL y mantiene las tablas.
package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	connectAttempts = 10
	connectPause    = 2 * time.Second
	// migrationLock evita que dos servidores migren a la vez.
	migrationLock = 731_1999
)

//go:embed migrations/*.sql
var migrations embed.FS

// Connect espera a que la base responda y aplica las migraciones.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("configurar la base: %w", err)
	}
	if err := waitUntilReady(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// waitUntilReady reintenta: en Docker, la base suele arrancar después.
func waitUntilReady(ctx context.Context, db *pgxpool.Pool) error {
	var err error
	for range connectAttempts {
		if err = db.Ping(ctx); err == nil {
			return nil
		}
		slog.Warn("la base todavía no responde", "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(connectPause):
		}
	}
	return fmt.Errorf("la base no responde: %w", err)
}

// migrate aplica, en orden, los archivos .sql que falten.
func migrate(ctx context.Context, db *pgxpool.Pool) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}

	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			ctx, `SELECT pg_advisory_xact_lock($1)`, migrationLock,
		)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS migrations (
				name       text PRIMARY KEY,
				applied_at timestamptz NOT NULL DEFAULT now()
			)`)
		if err != nil {
			return err
		}
		for _, file := range files {
			if err := applyOnce(ctx, tx, file); err != nil {
				return fmt.Errorf("migración %s: %w", file, err)
			}
		}
		return nil
	})
}

func applyOnce(ctx context.Context, tx pgx.Tx, file string) error {
	result, err := tx.Exec(ctx, `
		INSERT INTO migrations (name) VALUES ($1)
		ON CONFLICT DO NOTHING`, file)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return nil // ya estaba aplicada
	}

	sql, err := migrations.ReadFile(file)
	if err != nil {
		return err
	}
	slog.Info("aplicando migración", "archivo", file)
	_, err = tx.Exec(ctx, string(sql))
	return err
}
