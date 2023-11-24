CREATE TABLE commentLikes (
    commentID TEXT REFERENCES comments(commentID),
    userID TEXT REFERENCES users(userID),
    likeType TEXT
);