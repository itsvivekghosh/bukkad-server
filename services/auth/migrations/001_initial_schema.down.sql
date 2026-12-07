-- Down migration for initial schema

DROP TABLE IF EXISTS reset_tokens;
DROP TABLE IF EXISTS totp_secrets;
DROP TABLE IF EXISTS favorites;
DROP TABLE IF EXISTS user_addresses;
DROP TABLE IF EXISTS user_sessions;
DROP TABLE IF EXISTS access_tokens;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;