-- +migrate Up
-- Knowledge base tables: curated, versioned entities.
-- Per docs §11.2.18: "Curated KB tables (structured memory) with name,
-- aliases[], description, metadata, first_seen, last_seen, tlp.
-- Versioned with valid_from/valid_to."

-- Actors table: threat actor groups.
CREATE TABLE actors (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text        NOT NULL UNIQUE,
    aliases     text[]      NOT NULL DEFAULT '{}',
    description text        NOT NULL DEFAULT '',
    metadata    jsonb       NOT NULL DEFAULT '{}'::jsonb,
    first_seen  timestamptz,
    last_seen   timestamptz,
    tlp         text        NOT NULL DEFAULT 'CLEAR'
                CHECK (tlp IN ('CLEAR', 'GREEN', 'AMBER', 'RED')),
    valid_from  timestamptz NOT NULL DEFAULT now(),
    valid_to    timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX actors_name_idx ON actors (name);

-- Campaigns table: threat campaigns.
CREATE TABLE campaigns (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text        NOT NULL UNIQUE,
    aliases     text[]      NOT NULL DEFAULT '{}',
    description text        NOT NULL DEFAULT '',
    metadata    jsonb       NOT NULL DEFAULT '{}'::jsonb,
    first_seen  timestamptz,
    last_seen   timestamptz,
    tlp         text        NOT NULL DEFAULT 'CLEAR'
                CHECK (tlp IN ('CLEAR', 'GREEN', 'AMBER', 'RED')),
    valid_from  timestamptz NOT NULL DEFAULT now(),
    valid_to    timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX campaigns_name_idx ON campaigns (name);

-- Malware families table.
CREATE TABLE malware_families (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text        NOT NULL UNIQUE,
    aliases     text[]      NOT NULL DEFAULT '{}',
    description text        NOT NULL DEFAULT '',
    metadata    jsonb       NOT NULL DEFAULT '{}'::jsonb,
    first_seen  timestamptz,
    last_seen   timestamptz,
    tlp         text        NOT NULL DEFAULT 'CLEAR'
                CHECK (tlp IN ('CLEAR', 'GREEN', 'AMBER', 'RED')),
    valid_from  timestamptz NOT NULL DEFAULT now(),
    valid_to    timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX malware_families_name_idx ON malware_families (name);

-- Victims table: targeted organizations/sectors.
CREATE TABLE victims (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text        NOT NULL UNIQUE,
    aliases     text[]      NOT NULL DEFAULT '{}',
    description text        NOT NULL DEFAULT '',
    metadata    jsonb       NOT NULL DEFAULT '{}'::jsonb,
    first_seen  timestamptz,
    last_seen   timestamptz,
    tlp         text        NOT NULL DEFAULT 'CLEAR'
                CHECK (tlp IN ('CLEAR', 'GREEN', 'AMBER', 'RED')),
    valid_from  timestamptz NOT NULL DEFAULT now(),
    valid_to    timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX victims_name_idx ON victims (name);

-- +migrate Down
DROP TABLE IF EXISTS victims;
DROP TABLE IF EXISTS malware_families;
DROP TABLE IF EXISTS campaigns;
DROP TABLE IF EXISTS actors;
