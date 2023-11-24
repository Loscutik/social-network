ALTER TABLE posts
ADD groupID TEXT REFERENCES groupNames(groupID);