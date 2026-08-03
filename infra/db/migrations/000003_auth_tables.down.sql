-- +migrate Down
DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS role_bindings;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS users;
