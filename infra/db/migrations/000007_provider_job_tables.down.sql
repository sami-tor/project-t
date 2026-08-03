-- +migrate Down
DROP TABLE IF EXISTS job_items;
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS provider_health;
DROP TABLE IF EXISTS provider_versions;
DROP TABLE IF EXISTS providers;
