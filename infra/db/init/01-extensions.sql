-- Init script for PostgreSQL container.
-- Creates the required extensions for Project-T.
-- These are created in the template1 database so they are available in all
-- new databases. The migrations also create extensions with IF NOT EXISTS.

-- pgcrypto: gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- citext: case-insensitive text
CREATE EXTENSION IF NOT EXISTS "citext";

-- TimescaleDB: hypertables for time-series data
CREATE EXTENSION IF NOT EXISTS "timescaledb";

-- pgvector: vector memory for the AI layer
-- Note: pgvector may not be included in the timescale image.
-- The migration handles its absence gracefully.
DO $$
BEGIN
    CREATE EXTENSION IF NOT EXISTS "vector";
EXCEPTION WHEN OTHERS THEN
    RAISE NOTICE 'pgvector extension not available; vector_memory table will use NULL embeddings';
END $$;
