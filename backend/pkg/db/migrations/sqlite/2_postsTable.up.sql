CREATE TABLE posts (
postID TEXT PRIMARY KEY,
userID TEXT REFERENCES users(userID),
title TEXT,
body TEXT,
likes INT,
dislikes INT,
category TEXT,
liked_by INT,
disliked_by INT,
timeStamp TEXT);
