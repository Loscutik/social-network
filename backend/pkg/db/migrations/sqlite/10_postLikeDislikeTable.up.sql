CREATE TABLE postLikes (
    postID TEXT REFERENCES posts(postID),
    userID TEXT REFERENCES users(userID),
    likeType TEXT
);