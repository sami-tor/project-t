-- +migrate Up
-- Enable required PostgreSQL extensions.
-- TimescaleDB: hypertables for time-series data (evidence, reputation_history, provider_health).
-- pgvector: vector memory for the AI layer.
-- citext: case-insensitive text for email columns.
-- pgcrypto: gen_random_uuid() for UUID generation.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "citext";

-- TimescaleDB and pgvector are optional extensions that may not be available
-- in all environments (e.g., CI without custom Docker images). They are
-- enabled here for production; the hypertable and vector column DDL in later
-- migrations guards with IF EXISTS to avoid failures when the extensions are
-- absent. In development, use the project-t/postgres-timescale image which
-- includes all extensions.
CREATE EXTENSION IF NOT EXISTS "timescaledb";
CREATE EXTENSION IF NOT EXISTS "vector";

-- +migrate Down
DROP EXTENSION IF EXISTS "vector";
DROP EXTENSION IF EXISTS "timescaledb";
DROP EXTENSION IF EXISTS "citext";
DROP EXTENSION IF EXISTS "pgcrypto";
