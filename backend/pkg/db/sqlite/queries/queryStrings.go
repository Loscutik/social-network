package queries

var insertUserQuery = `INSERT INTO users
	(userID, email, userName, password_hash)
	VALUES
	(? ,?, ?, ?)
`

var checkUserCredsQuery = `SELECT
	userID,password_hash
	FROM 
		users 
	WHERE 
		userName = ? OR email = ?
`

var getUserIDFromSession = `SELECT
	userID
	FROM 
		sessions 
	WHERE 
		sessionID = ?
`

var deleteSessionQuery = `DELETE FROM 
sessions
WHERE userID LIKE (
	SELECT userID from sessions WHERE sessionID = ?
)`

var addPostQuery = `INSERT INTO posts 
(postID, userID, title, body, category, timeStamp) 
VALUES 
(?, ?, ?, ?, ?, ?)
`

var addCommentQuery = `INSERT INTO comments 
(commentID, postID, userID, body, timeStamp) 
VALUES 
(?, ?, ?, ?, ?)
`
