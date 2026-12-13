-- Shared KorGram community room automatically joined by every registered account.
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS title TEXT NOT NULL DEFAULT '';
ALTER TABLE conversations DROP CONSTRAINT IF EXISTS conversations_conversation_type_check;
ALTER TABLE conversations ADD CONSTRAINT conversations_conversation_type_check
    CHECK (conversation_type IN ('direct', 'group'));

INSERT INTO accounts (phone_e164, display_name, korgram_id)
VALUES (NULL, 'KorGram', 'KORGRAM')
ON CONFLICT (korgram_id) DO NOTHING;
