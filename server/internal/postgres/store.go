package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/ilaizurovv-ctrl/korgram/server/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store owns PostgreSQL access for KorGram identity and authentication.
type Store struct { pool *pgxpool.Pool }

func Open(ctx context.Context, databaseURL string) (*Store, error) {
	if databaseURL == "" { return nil, fmt.Errorf("DATABASE_URL is required") }
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil { return nil, fmt.Errorf("parse PostgreSQL connection: %w", err) }
	if err := pool.Ping(ctx); err != nil { pool.Close(); return nil, fmt.Errorf("connect to PostgreSQL: %w", err) }
	statements := []string{
		`CREATE TABLE IF NOT EXISTS accounts (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			phone_e164 TEXT NOT NULL UNIQUE,
			display_name TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			CONSTRAINT accounts_phone_e164_format CHECK (phone_e164 ~ '^\+[1-9][0-9]{7,14}$')
		)`,
		 `ALTER TABLE accounts ALTER COLUMN phone_e164 DROP NOT NULL`,
		`CREATE TABLE IF NOT EXISTS account_identities (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			provider TEXT NOT NULL CHECK (provider IN ('telegram', 'phone')),
			provider_user_id TEXT NOT NULL,
			verified_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (provider, provider_user_id)
		)`,
		`CREATE INDEX IF NOT EXISTS account_identities_account_id_idx ON account_identities (account_id)`,
		`ALTER TABLE accounts ADD COLUMN IF NOT EXISTS first_name TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE accounts ADD COLUMN IF NOT EXISTS last_name TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE accounts ADD COLUMN IF NOT EXISTS avatar_url TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE accounts ADD COLUMN IF NOT EXISTS korgram_id TEXT`,
		`UPDATE accounts SET korgram_id = 'KG' || upper(substr(replace(gen_random_uuid()::text, '-', ''), 1, 10)) WHERE korgram_id IS NULL`,
		`ALTER TABLE accounts ALTER COLUMN korgram_id SET NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS accounts_korgram_id_idx ON accounts (korgram_id)`,
		`CREATE INDEX IF NOT EXISTS accounts_created_at_idx ON accounts (created_at)`,
		`CREATE TABLE IF NOT EXISTS auth_sessions (
			token_hash CHAR(64) PRIMARY KEY,
			account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS auth_sessions_account_id_idx ON auth_sessions (account_id)`,
		`CREATE INDEX IF NOT EXISTS auth_sessions_expires_at_idx ON auth_sessions (expires_at)`,
	}
	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			pool.Close()
			return nil, fmt.Errorf("initialize identity schema: %w", err)
		}
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) CreateOrGetAccount(ctx context.Context, phone string) (string, bool, error) {
	var id string
	var created bool
	err := s.pool.QueryRow(ctx, `
		INSERT INTO accounts (phone_e164) VALUES ($1)
		ON CONFLICT (phone_e164) DO UPDATE SET phone_e164 = EXCLUDED.phone_e164
		RETURNING id::text, (xmax = 0)
	`, phone).Scan(&id, &created)
	if err != nil { return "", false, fmt.Errorf("create or get account: %w", err) }
	return id, created, nil
}

func (s *Store) CreateOrGetTelegramAccount(ctx context.Context, telegramUserID string) (string, bool, error) {
	if telegramUserID == "" { return "", false, fmt.Errorf("Telegram user ID is required") }
	tx, err := s.pool.Begin(ctx)
	if err != nil { return "", false, fmt.Errorf("begin Telegram account transaction: %w", err) }
	defer tx.Rollback(ctx)

	var accountID string
	err = tx.QueryRow(ctx, `SELECT account_id::text FROM account_identities WHERE provider = 'telegram' AND provider_user_id = $1`, telegramUserID).Scan(&accountID)
	if err == nil {
		if err := tx.Commit(ctx); err != nil { return "", false, fmt.Errorf("commit Telegram identity lookup: %w", err) }
		return accountID, false, nil
	}
	if err != pgx.ErrNoRows { return "", false, fmt.Errorf("find Telegram identity: %w", err) }

	err = tx.QueryRow(ctx, `INSERT INTO accounts (phone_e164) VALUES (NULL) RETURNING id::text`).Scan(&accountID)
	if err != nil { return "", false, fmt.Errorf("create Telegram account: %w", err) }
	_, err = tx.Exec(ctx, `INSERT INTO account_identities (account_id, provider, provider_user_id) VALUES ($1, 'telegram', $2)`, accountID, telegramUserID)
	if err != nil { return "", false, fmt.Errorf("link Telegram identity: %w", err) }
	if err := tx.Commit(ctx); err != nil { return "", false, fmt.Errorf("commit Telegram account: %w", err) }
	return accountID, true, nil
}

func (s *Store) CreateSession(ctx context.Context, tokenHash, accountID string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO auth_sessions (token_hash, account_id, expires_at) VALUES ($1, $2, $3)
	`, tokenHash, accountID, expiresAt)
	if err != nil { return fmt.Errorf("create session: %w", err) }
	return nil
}

func (s *Store) GetSessionAccount(ctx context.Context, tokenHash string) (string, error) {
	var accountID string
	err := s.pool.QueryRow(ctx, `
		SELECT account_id::text FROM auth_sessions
		WHERE token_hash = $1 AND expires_at > NOW()
	`, tokenHash).Scan(&accountID)
	if err != nil { return "", fmt.Errorf("get active session: %w", err) }
	return accountID, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	result, err := s.pool.Exec(ctx, `DELETE FROM auth_sessions WHERE token_hash = $1`, tokenHash)
	if err != nil { return fmt.Errorf("revoke session: %w", err) }
	if result.RowsAffected() == 0 { return fmt.Errorf("session not found") }
	return nil
}

func (s *Store) GetProfile(ctx context.Context, accountID string) (auth.Profile, error) {
	var p auth.Profile
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, COALESCE(phone_e164, ''), display_name, first_name, last_name, korgram_id, avatar_url, created_at
		FROM accounts WHERE id = $1
	`, accountID).Scan(&p.AccountID, &p.Phone, &p.DisplayName, &p.FirstName, &p.LastName, &p.KorGramID, &p.AvatarURL, &p.CreatedAt)
	if err != nil { return auth.Profile{}, fmt.Errorf("get profile: %w", err) }
	return p, nil
}

