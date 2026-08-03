-- +migrate Up
-- Add metadata column to api_keys for storing the Argon2id hash.
-- The key_hash column stores the SHA-256 lookup hash for O(1) indexed lookup.
-- The metadata JSONB column stores the Argon2id PHC string for secure
-- verification with salt and memory hardness (per docs §11.2.4).
ALTER TABLE api_keys ADD COLUMN metadata jsonb NOT NULL DEFAULT '{}'::jsonb;

-- +migrate Down
ALTER TABLE api_keys DROP COLUMN IF EXISTS metadata;
