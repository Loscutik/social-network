CREATE TABLE userGroups (
    groupID TEXT REFERENCES userGroups(groupID),
    userID TEXT REFERENCES users(userID)
);

CREATE TABLE groupNames (
    groupID TEXT PRIMARY KEY,
    groupName TEXT
);