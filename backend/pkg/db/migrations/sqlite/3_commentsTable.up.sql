CREATE TABLE comments (
commentID TEXT PRIMARY KEY,
postID TEXT REFERENCES posts(postID),
userID TEXT REFERENCES users(userID),
body TEXT,
timeStamp TEXT);
