CREATE TABLE followers (
    followerID TEXT REFERENCES users(userID),
    followingID TEXT REFERENCES users(userID)
)