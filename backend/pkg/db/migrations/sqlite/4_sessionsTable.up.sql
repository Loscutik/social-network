CREATE TABLE sessions (
sessionID TEXT PRIMARY KEY,
userID TEXT REFERENCES users(userID));