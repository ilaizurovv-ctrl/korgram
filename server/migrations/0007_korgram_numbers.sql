-- Permanent numeric KorGram account numbers, separate from internal UUID account IDs.
-- The reserved system account number is 0000000000; user numbers are 10 digits.
CREATE SEQUENCE IF NOT EXISTS korgram_number_seq
    START WITH 1000000000 INCREMENT BY 1
    MINVALUE 1000000000 MAXVALUE 9999999999 NO CYCLE;

ALTER TABLE accounts ADD COLUMN IF NOT EXISTS korgram_number VARCHAR(10);
ALTER TABLE accounts ALTER COLUMN korgram_number
    SET DEFAULT nextval('korgram_number_seq')::text;

UPDATE accounts
SET korgram_number = '0000000000'
WHERE korgram_id = 'KORGRAM' AND korgram_number IS NULL;

UPDATE accounts
SET korgram_number = nextval('korgram_number_seq')::text
WHERE korgram_number IS NULL;

ALTER TABLE accounts ALTER COLUMN korgram_number SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS accounts_korgram_number_uidx
    ON accounts (korgram_number);
