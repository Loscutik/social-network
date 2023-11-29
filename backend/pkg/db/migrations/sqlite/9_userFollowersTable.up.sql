CREATE TABLE followers (
    followerID TEXT NOT NULL REFERENCES users(userID),
    followingID TEXT NOT NULL REFERENCES users(userID)
);

ALTER TABLE users
DROP COLUMN followers;
