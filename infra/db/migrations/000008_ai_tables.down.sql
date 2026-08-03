-- +migrate Down
DROP TABLE IF EXISTS vector_memory;
DROP TABLE IF EXISTS attack_mappings;
DROP TABLE IF EXISTS ai_reports;
DROP TABLE IF EXISTS ai_conclusions;
