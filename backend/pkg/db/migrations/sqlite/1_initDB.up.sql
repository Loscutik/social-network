CREATE TABLE users (
userID TEXT PRIMARY KEY,
email TEXT UNIQUE,
userName TEXT UNIQUE,
password_hash TEXT);