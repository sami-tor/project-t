-- +migrate Down
DROP TABLE IF EXISTS victims;
DROP TABLE IF EXISTS malware_families;
DROP TABLE IF EXISTS campaigns;
DROP TABLE IF EXISTS actors;
