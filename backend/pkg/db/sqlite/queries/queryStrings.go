package queries

var insertUserQuery = `INSERT INTO users (
	userID,
	email,
	userName,
	password_hash)
	VALUES
	(
		?,?,?,?
	)
`

var checkUserCredsQuery = `SELECT
	userID,
	password_hash
	FROM 
		users 
	WHERE 
		userName = ?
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
