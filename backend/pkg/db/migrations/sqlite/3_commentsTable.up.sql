CREATE TABLE comments (
commentID TEXT PRIMARY KEY,
postID TEXT REFERENCES posts(postID),
userID TEXT REFERENCES users(userID),
body TEXT,
likes INT,
dislikes INT,
liked_by INT,
disliked_by INT,
timeStamp TEXT);
