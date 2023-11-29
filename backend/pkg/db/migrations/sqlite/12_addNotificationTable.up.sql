CREATE TABLE notifications (
    target TEXT REFERENCES users(userID),
    source TEXT REFERENCES users(userID),
    type TEXT,
    body TEXT,
    read INT
);