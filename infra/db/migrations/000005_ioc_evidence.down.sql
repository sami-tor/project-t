-- +migrate Down
DROP TABLE IF EXISTS reputation_history_daily;
DROP TABLE IF EXISTS reputation_history;
DROP TABLE IF EXISTS evidence;
DROP TABLE IF EXISTS ioc;
