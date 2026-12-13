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
		`CREATE SEQUENCE IF NOT EXISTS korgram_number_seq START WITH 1000000000 INCREMENT BY 1 MINVALUE 1000000000 MAXVALUE 9999999999 NO CYCLE`,
		`ALTER TABLE accounts ADD COLUMN IF NOT EXISTS korgram_number VARCHAR(10)`,
		`ALTER TABLE accounts ALTER COLUMN korgram_number SET DEFAULT nextval('korgram_number_seq')::text`,
		`UPDATE accounts SET korgram_number = '0000000000' WHERE korgram_id = 'KORGRAM' AND korgram_number IS NULL`,
		`UPDATE accounts SET korgram_number = nextval('korgram_number_seq')::text WHERE korgram_number IS NULL`,
		`ALTER TABLE accounts ALTER COLUMN korgram_number SET NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS accounts_korgram_number_uidx ON accounts (korgram_number)`,
		`CREATE TABLE IF NOT EXISTS auth_sessions (
			token_hash CHAR(64) PRIMARY KEY,
			account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS auth_sessions_account_id_idx ON auth_sessions (account_id)`,
		`CREATE INDEX IF NOT EXISTS auth_sessions_expires_at_idx ON auth_sessions (expires_at)`,
		`CREATE TABLE IF NOT EXISTS telegram_login_challenges (
			attempt_id TEXT PRIMARY KEY,
			start_token_hash BYTEA NOT NULL UNIQUE,
			telegram_user_id TEXT,
			code_mac BYTEA,
			expires_at TIMESTAMPTZ NOT NULL,
			attempts INTEGER NOT NULL DEFAULT 0,
			confirmed BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS telegram_login_challenges_expires_at_idx ON telegram_login_challenges (expires_at)`,
		`CREATE TABLE IF NOT EXISTS conversations (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			conversation_type TEXT NOT NULL DEFAULT 'direct',
			direct_key TEXT NOT NULL UNIQUE,
			title TEXT NOT NULL DEFAULT '',
			created_by UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE conversations ADD COLUMN IF NOT EXISTS title TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE conversations DROP CONSTRAINT IF EXISTS conversations_conversation_type_check`,
		`ALTER TABLE conversations ADD CONSTRAINT conversations_conversation_type_check CHECK (conversation_type IN ('direct', 'group'))`,
		`INSERT INTO accounts (phone_e164, display_name, korgram_id, korgram_number) VALUES (NULL, 'KorGram', 'KORGRAM', '0000000000') ON CONFLICT (korgram_id) DO NOTHING`,
		`CREATE TABLE IF NOT EXISTS conversation_participants (
			conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
			account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			last_read_message_id BIGINT,
			PRIMARY KEY (conversation_id, account_id)
		)`,
		`CREATE INDEX IF NOT EXISTS conversation_participants_account_idx ON conversation_participants (account_id, conversation_id)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id BIGSERIAL PRIMARY KEY,
			conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
			sender_account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
			client_message_id UUID NOT NULL,
			body TEXT NOT NULL CHECK (char_length(body) BETWEEN 1 AND 4096),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			edited_at TIMESTAMPTZ,
			deleted_at TIMESTAMPTZ,
			UNIQUE (sender_account_id, client_message_id)
		)`,
		`CREATE INDEX IF NOT EXISTS messages_conversation_id_id_idx ON messages (conversation_id, id DESC)`,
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

func (s *Store) CreateTelegramChallenge(ctx context.Context, attemptID string, startTokenHash []byte, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM telegram_login_challenges WHERE expires_at <= NOW()`)
	if err != nil { return fmt.Errorf("clean expired Telegram challenges: %w", err) }
	_, err = s.pool.Exec(ctx, `INSERT INTO telegram_login_challenges (attempt_id, start_token_hash, expires_at) VALUES ($1, $2, $3)`, attemptID, startTokenHash, expiresAt)
	if err != nil { return fmt.Errorf("create Telegram challenge: %w", err) }
	return nil
}

func (s *Store) ConfirmTelegramChallenge(ctx context.Context, startTokenHash []byte, telegramUserID string, codeMAC []byte) error {
	tag, err := s.pool.Exec(ctx, `UPDATE telegram_login_challenges
		SET telegram_user_id = $2, code_mac = $3, confirmed = TRUE
		WHERE start_token_hash = $1 AND confirmed = FALSE AND expires_at > NOW()`, startTokenHash, telegramUserID, codeMAC)
	if err != nil { return fmt.Errorf("confirm Telegram challenge: %w", err) }
	if tag.RowsAffected() != 1 { return fmt.Errorf("Telegram start token not found or expired") }
	return nil
}

func (s *Store) GetTelegramChallenge(ctx context.Context, attemptID string) (auth.TelegramChallenge, error) {
	var challenge auth.TelegramChallenge
	err := s.pool.QueryRow(ctx, `SELECT attempt_id, COALESCE(telegram_user_id, ''), COALESCE(code_mac, ''::bytea), expires_at, attempts, confirmed
		FROM telegram_login_challenges WHERE attempt_id = $1`, attemptID).Scan(
		&challenge.AttemptID, &challenge.TelegramID, &challenge.CodeMAC, &challenge.ExpiresAt, &challenge.Attempts, &challenge.Confirmed)
	if err != nil { return auth.TelegramChallenge{}, fmt.Errorf("get Telegram challenge: %w", err) }
	return challenge, nil
}

func (s *Store) IncrementTelegramAttempts(ctx context.Context, attemptID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE telegram_login_challenges SET attempts = attempts + 1
		WHERE attempt_id = $1 AND confirmed = TRUE AND attempts < 5 AND expires_at > NOW()`, attemptID)
	if err != nil { return fmt.Errorf("increment Telegram challenge attempts: %w", err) }
	return nil
}

func (s *Store) ConsumeTelegramChallenge(ctx context.Context, attemptID string, codeMAC []byte) (string, error) {
	var telegramID string
	err := s.pool.QueryRow(ctx, `DELETE FROM telegram_login_challenges
		WHERE attempt_id = $1 AND code_mac = $2 AND confirmed = TRUE AND attempts < 5 AND expires_at > NOW()
		RETURNING telegram_user_id`, attemptID, codeMAC).Scan(&telegramID)
	if err != nil { return "", fmt.Errorf("consume Telegram challenge: %w", err) }
	return telegramID, nil
}

func (s *Store) CreateOrGetTelegramAccount(ctx context.Context, telegramUserID string) (string, bool, error) {
	if telegramUserID == "" { return "", false, fmt.Errorf("Telegram user ID is required") }
	tx, err := s.pool.Begin(ctx)
	if err != nil { return "", false, fmt.Errorf("begin Telegram account transaction: %w", err) }
	defer tx.Rollback(ctx)
	// Serialize first-time account creation for the same Telegram identity.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, telegramUserID); err != nil {
		return "", false, fmt.Errorf("lock Telegram identity: %w", err)
	}

	var accountID string
	err = tx.QueryRow(ctx, `SELECT account_id::text FROM account_identities WHERE provider = 'telegram' AND provider_user_id = $1`, telegramUserID).Scan(&accountID)
	if err == nil {
		if err := tx.Commit(ctx); err != nil { return "", false, fmt.Errorf("commit Telegram identity lookup: %w", err) }
		if err := s.EnsureWelcomeChat(ctx, accountID); err != nil { return "", false, fmt.Errorf("join KorGram community chat: %w", err) }
		return accountID, false, nil
	}
	if err != pgx.ErrNoRows { return "", false, fmt.Errorf("find Telegram identity: %w", err) }

	err = tx.QueryRow(ctx, `INSERT INTO accounts (phone_e164, korgram_id) VALUES (NULL, 'KG' || upper(substr(replace(gen_random_uuid()::text, '-', ''), 1, 10))) RETURNING id::text`).Scan(&accountID)
	if err != nil { return "", false, fmt.Errorf("create Telegram account: %w", err) }
	_, err = tx.Exec(ctx, `INSERT INTO account_identities (account_id, provider, provider_user_id) VALUES ($1, 'telegram', $2)`, accountID, telegramUserID)
	if err != nil { return "", false, fmt.Errorf("link Telegram identity: %w", err) }
	if err := tx.Commit(ctx); err != nil { return "", false, fmt.Errorf("commit Telegram account: %w", err) }
	if err := s.EnsureWelcomeChat(ctx, accountID); err != nil { return "", false, fmt.Errorf("join KorGram community chat: %w", err) }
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
		SELECT id::text, COALESCE(phone_e164, ''), display_name, first_name, last_name, korgram_id, korgram_number, avatar_url, created_at
		FROM accounts WHERE id = $1
	`, accountID).Scan(&p.AccountID, &p.Phone, &p.DisplayName, &p.FirstName, &p.LastName, &p.KorGramID, &p.KorGramNumber, &p.AvatarURL, &p.CreatedAt)
	if err != nil { return auth.Profile{}, fmt.Errorf("get profile: %w", err) }
	return p, nil
}

