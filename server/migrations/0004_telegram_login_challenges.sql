-- Durable, single-use Telegram login challenges.
-- Store only hashes/MACs, never the raw deep-link token or verification code.
CREATE TABLE IF NOT EXISTS telegram_login_challenges (
    attempt_id TEXT PRIMARY KEY,
    start_token_hash BYTEA NOT NULL UNIQUE,
    telegram_user_id TEXT,
    code_mac BYTEA,
    expires_at TIMESTAMPTZ NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0 AND attempts <= 5),
    confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS telegram_login_challenges_expires_at_idx
    ON telegram_login_challenges (expires_at);
