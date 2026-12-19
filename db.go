package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var db *pgx.Conn

func initDB(cfg Config) error {
	if cfg.DatabaseURL == "" {
		return nil
	}
	conn, err := pgx.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("db connect: %w", err)
	}
	db = conn
	if _, err := db.Exec(context.Background(), "CREATE SCHEMA IF NOT EXISTS codex"); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	if _, err := db.Exec(context.Background(), `CREATE TABLE IF NOT EXISTS codex.items (
		id serial PRIMARY KEY,
		title text NOT NULL,
		content text NOT NULL DEFAULT '',
		github_url text NOT NULL DEFAULT '',
		purpose text NOT NULL DEFAULT '',
		created_at timestamptz NOT NULL DEFAULT now(),
		updated_at timestamptz NOT NULL DEFAULT now(),
		tags text[] NOT NULL DEFAULT '{}'
	)`); err != nil {
		return fmt.Errorf("create table: %w", err)
	}
	_, _ = db.Exec(context.Background(), "ALTER TABLE codex.items ADD COLUMN IF NOT EXISTS tags text[] NOT NULL DEFAULT '{}'")
	return nil
}