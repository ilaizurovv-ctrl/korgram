package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Store owns PostgreSQL access used by KorGram's persistent account layer.
type Store struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, databaseURL string) (*Store, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL connection: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS accounts (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			phone_e164 TEXT NOT NULL UNIQUE,
			display_name TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			CONSTRAINT accounts_phone_e164_format CHECK (phone_e164 ~ '^\\+[1-9][0-9]{7,14}
}

func (s *Store) Close() {
	s.pool.Close()
}

// CreateOrGetAccount inserts a new phone account or returns the existing account.
// The unique phone constraint makes concurrent registrations safe.
func (s *Store) CreateOrGetAccount(ctx context.Context, phone string) (string, bool, error) {
	var id string
	var created bool
	err := s.pool.QueryRow(ctx, `
		INSERT INTO accounts (phone_e164)
		VALUES ($1)
		ON CONFLICT (phone_e164)
		DO UPDATE SET phone_e164 = EXCLUDED.phone_e164
		RETURNING id::text, (xmax = 0)
	`, phone).Scan(&id, &created)
	if err != nil {
		return "", false, fmt.Errorf("create or get account: %w", err)
	}
	return id, created, nil
}
)
		)
	`); err != nil {
		pool.Close()
		return nil, fmt.Errorf("initialize account schema: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

// CreateOrGetAccount inserts a new phone account or returns the existing account.
// The unique phone constraint makes concurrent registrations safe.
func (s *Store) CreateOrGetAccount(ctx context.Context, phone string) (string, bool, error) {
	var id string
	var created bool
	err := s.pool.QueryRow(ctx, `
		INSERT INTO accounts (phone_e164)
		VALUES ($1)
		ON CONFLICT (phone_e164)
		DO UPDATE SET phone_e164 = EXCLUDED.phone_e164
		RETURNING id::text, (xmax = 0)
	`, phone).Scan(&id, &created)
	if err != nil {
		return "", false, fmt.Errorf("create or get account: %w", err)
	}
	return id, created, nil
}
