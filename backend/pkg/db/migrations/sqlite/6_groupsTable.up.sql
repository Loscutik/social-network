CREATE TABLE userGroups (
    groupID TEXT NOT NULL REFERENCES userGroups(groupID),
    userID TEXT NOT NULL REFERENCES users(userID)
);

CREATE TABLE groupNames (
    groupID TEXT NOT NULL PRIMARY KEY,
    groupName TEXT NOT NULL 
);