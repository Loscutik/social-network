CREATE TABLE users (
userID TEXT PRIMARY KEY,
email TEXT UNIQUE,
userName TEXT UNIQUE,
password_hash TEXT);

CREATE TABLE posts (
postID TEXT PRIMARY KEY,
userID TEXT REFERENCES users(userID),
title TEXT,
body TEXT,
category TEXT,
timeStamp TEXT);

CREATE TABLE comments (
commentID TEXT PRIMARY KEY,
postID TEXT REFERENCES posts(postID),
userID TEXT REFERENCES users(userID),
body TEXT,
timeStamp TEXT);

CREATE TABLE sessions (
sessionID TEXT PRIMARY KEY,
userID TEXT REFERENCES users(userID));

CREATE TABLE userGroups (
    groupID TEXT REFERENCES userGroups(groupID),
    userID TEXT REFERENCES users(userID)
);

CREATE TABLE groupNames (
    groupID TEXT PRIMARY KEY,
    groupName TEXT
);

CREATE TABLE followers (
    followerID TEXT REFERENCES users(userID),
    followingID TEXT REFERENCES users(userID)
)