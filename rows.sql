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

CREATE TABLE users (
userID TEXT PRIMARY KEY,
email TEXT,
userName TEXT,
password_hash TEXT);

CREATE TABLE sessions (
sessionID TEXT,
userID TEXT REFERENCES users(userID));