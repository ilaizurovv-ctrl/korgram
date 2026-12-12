-- Durable KorGram profiles and bearer sessions.
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS first_name TEXT NOT NULL DEFAULT '';
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS last_name TEXT NOT NULL DEFAULT '';
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS avatar_url TEXT NOT NULL DEFAULT '';
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS korgram_id TEXT;

UPDATE accounts
SET korgram_id = 'KG' || upper(substr(replace(gen_random_uuid()::text, '-', ''), 1, 10))
WHERE korgram_id IS NULL;

ALTER TABLE accounts ALTER COLUMN korgram_id SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS accounts_korgram_id_idx ON accounts (korgram_id);

CREATE TABLE IF NOT EXISTS auth_sessions (
    token_hash CHAR(64) PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS auth_sessions_account_id_idx ON auth_sessions (account_id);
CREATE INDEX IF NOT EXISTS auth_sessions_expires_at_idx ON auth_sessions (expires_at);
