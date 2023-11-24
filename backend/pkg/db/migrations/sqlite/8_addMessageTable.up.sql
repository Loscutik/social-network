CREATE TABLE messages (
messageID TEXT PRIMARY KEY,
messageBody TEXT,
sender TEXT REFERENCES users(userID),
receiver TEXT REFERENCES users(userID),
groupID TEXT REFERENCES groupNames(groupID),
timeStamp TEXT);
