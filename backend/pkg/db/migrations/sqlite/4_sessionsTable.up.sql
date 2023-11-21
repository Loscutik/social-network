CREATE TABLE sessions (
sessionID TEXT,
userID TEXT REFERENCES users(userID));