-- +migrate Down
DROP TABLE IF EXISTS policies;
DROP TABLE IF EXISTS configs;
DROP TABLE IF EXISTS learning_proposals;
DROP TABLE IF EXISTS feedback;
