CREATE TABLE posts (
postID TEXT PRIMARY KEY,
userID TEXT REFERENCES users(userID),
title TEXT,
body TEXT,
category TEXT,
timeStamp TEXT);
