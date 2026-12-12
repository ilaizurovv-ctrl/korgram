-- Telegram becomes the primary KorGram sign-in identity.
-- Existing phone-based accounts are preserved; phone numbers become optional.
ALTER TABLE accounts ALTER COLUMN phone_e164 DROP NOT NULL;

CREATE TABLE IF NOT EXISTS account_identities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    provider_user_id TEXT NOT NULL,
    verified_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT account_identities_provider_check CHECK (provider IN ('telegram', 'phone')),
    CONSTRAINT account_identities_provider_user_unique UNIQUE (provider, provider_user_id)
);

CREATE INDEX IF NOT EXISTS account_identities_account_id_idx
    ON account_identities (account_id);
