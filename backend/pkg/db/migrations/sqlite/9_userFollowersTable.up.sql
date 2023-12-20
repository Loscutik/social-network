CREATE TABLE followers (
    followerID TEXT NOT NULL REFERENCES users(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE,
    followingID TEXT NOT NULL REFERENCES users(id)
        ON DELETE CASCADE
        ON UPDATE CASCADE
);

ALTER TABLE users
DROP COLUMN followers;
