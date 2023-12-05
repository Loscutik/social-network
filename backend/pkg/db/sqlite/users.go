package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

const ConstFields = ` u.id, u.userName, u.email, u.dateCreate, u.dateBirth, u.gender, u.firstName, u.lastName `

/*
returns list of all users in DB
*/
func (f *DBModel) GetAllUsers() ([]*models.User, error) {
	return f.getUsersByCondition("")
}

/*
returns list of users who filtered by userIDs.CheckID(). userIDs has to implement CheckID method.
*/
func (f *DBModel) GetFilteredUsers(userIDs models.IdChecker) ([]*models.User, error) {
	q := `SELECT ` + ConstFields + ` FROM users u `
	rows, err := f.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		err := rows.Scan(&user.ID, &user.UserName, &user.Email, &user.DateCreate, &user.DateBirth, &user.Gender, &user.FirstName, &user.LastName)
		if err != nil {
			return nil, err
		}
		if userIDs.CheckID(user.ID) {
			users = append(users, user)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

/*
returns list of users who filtered by userIDs.CheckID().
The list is ordered in descending order by date of chat messages sent from the user in the list to the user 'forUserID',
if there is no message from a user, shuch users will sort by their names.
*/
func (f *DBModel) GetFilteredUsersOrderedByMessagesToGivenUser(userIDs models.IdChecker, forUserID string) ([]*models.User, error) {
	q := `SELECT u.id, u.userName , max(ms.dateCreate) FROM users u
	LEFT JOIN (SELECT  mb.id as mbID,  mb.userID as UserID FROM chat_members mb
		WHERE mb.userID!=? AND mb.chatID IN (SELECT chatID FROM chat_members WHERE userID=?)) 
		userMb ON u.id=userMb.UserID 
	LEFT JOIN chat_messages ms ON userMb.mbID=ms.chat_membersID
	WHERE u.id!=?
	GROUP BY u.id  ORDER BY ms.dateCreate desc, lower(userName)`

	rows, err := f.DB.Query(q, forUserID, forUserID, forUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		var dateCreate sql.NullString
		err := rows.Scan(&user.ID, &user.UserName, &dateCreate)
		if err != nil {
			return nil, err
		}
		if userIDs.CheckID(user.ID) {
			user.LastMessageDate = dateCreate.String
			users = append(users, user)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (f *DBModel) getUsersByCondition(condition string) ([]*models.User, error) {
	q := `SELECT ` + ConstFields + ` FROM users u ` + condition

	rows, err := f.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		err := rows.Scan(&user.ID, &user.UserName, &user.Email, &user.DateCreate, &user.DateBirth, &user.Gender, &user.FirstName, &user.LastName)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

/*
returns a user from DB by ID
*/
func (f *DBModel) GetUserByID(id string) (*models.User, error) {
	q := `SELECT ` + ConstFields + `, u.password_hash, s.id, s.expirySession 
	      FROM users u LEFT JOIN sessions s ON u.id=s.userID WHERE u.id=?`

	user := &models.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, id)
	err := row.Scan(&user.ID, &user.UserName, &user.Email, &user.DateCreate, &user.DateBirth, &user.Gender, &user.FirstName, &user.LastName, &user.Password, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecords
		}
		return nil, err
	}

	user.SessionUuid = uuidInDB.String
	user.ExpirySession = expirySessionInDB.Time
	return user, nil
}

/*
returns a user from DB by the name
*/
func (f *DBModel) GetUserByName(userName string) (*models.User, error) {
	q := `SELECT ` + ConstFields + `, u.password_hash, s.id, s.expirySession  
	      FROM users u LEFT JOIN sessions s ON u.id=s.userID
		  WHERE u.userName=?`

	user := &models.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, userName)
	err := row.Scan(&user.ID, &user.UserName, &user.Email, &user.DateCreate, &user.DateBirth, &user.Gender, &user.FirstName, &user.LastName, &user.Password, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecords
		}

		return nil, err
	}

	user.SessionUuid = uuidInDB.String
	user.ExpirySession = expirySessionInDB.Time

	return user, nil
}

/*
returns a user from DB by the email
*/
func (f *DBModel) GetUserByEmail(email string) (*models.User, error) {
	q := `SELECT ` + ConstFields + `, u.password_hash, s.id, s.expirySession 
	      FROM users u LEFT JOIN sessions s ON u.id=s.userID 
		  WHERE u.email=?`

	user := &models.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, email)
	err := row.Scan(&user.ID, &user.UserName, &user.Email, &user.DateCreate, &user.DateBirth, &user.Gender, &user.FirstName, &user.LastName, &user.Password, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecords
		}
		return nil, err
	}

	user.SessionUuid = uuidInDB.String
	user.ExpirySession = expirySessionInDB.Time

	return user, nil
}

/*
returns a user from DB by the userName or email
*/
func (f *DBModel) GetUserByNameOrEmail(str string) (*models.User, error) {
	q := `SELECT ` + ConstFields + `, u.password_hash, s.id, s.expirySession 
	      FROM users u LEFT JOIN sessions s ON u.id=s.userID 
		  WHERE u.userName = ? OR u.email = ?`

	user := &models.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, str, str)
	err := row.Scan(&user.ID, &user.UserName, &user.Email, &user.DateCreate, &user.DateBirth, &user.Gender, &user.FirstName, &user.LastName, &user.Password, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecords
		}
		return nil, err
	}

	user.SessionUuid = uuidInDB.String
	user.ExpirySession = expirySessionInDB.Time

	return user, nil
}

/*
returns a user from DB by the email
*/
func (f *DBModel) GetUserBySession(uuid string) (*models.User, error) {
	q := `SELECT ` + ConstFields + `, s.id, s.expirySession 
	FROM  users u INNER JOIN sessions s ON u.id=s.userID WHERE s.id=?`

	user := &models.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, uuid)
	err := row.Scan(&user.ID, &user.UserName, &user.Email, &user.DateCreate, &user.DateBirth, &user.Gender, &user.FirstName, &user.LastName, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecords
		}
		return nil, err
	}

	user.SessionUuid = uuidInDB.String
	user.ExpirySession = expirySessionInDB.Time

	return user, nil
}

/*
adds the user to DB
*/
func (f *DBModel) AddUser(user *models.User) error {
	fmt.Println("user: ", user.Password)
	/* hashedPass, err := helpers.HashPassword(user.Password)
	if err != nil {
		log.Println(err)
	}
	user.Password = hashedPass */
	err := f.InsertUser(user)
	if err != nil {
		errUnique := f.CheckUserByName(user.UserName)
		if errUnique == nil {
			return models.ErrUniqueUserName
		}
		errUnique = f.CheckUserByEmail(user.Email)
		if errUnique == nil {
			return models.ErrUniqueUserEmail
		}
	}
	fmt.Println("success register")
	return nil
}

/*
adds a session uuid to the user with the given ID
*/
func (f *DBModel) AddUserSession(userID string) (models.Session, error) {
	var session models.Session
	var err error
	session.ID, err = helpers.GenerateNewUUID()
	if err != nil {
		return session, err
	}

	session.Expired = helpers.GetCurrentTime().Add(3600 * time.Second)

	q := `INSERT INTO sessions (id, userID, expirySession,agent) VALUES (?,?,?,?)`
	_, err = f.DB.Exec(q, session.ID, userID, session.Expired, "")
	if err != nil {
		return session, err
	}

	return session, nil
}

/*
deletes the user's session id
*/
func (f *DBModel) DeleteUsersSession(id string) error {
	q := `DELETE FROM sessions WHERE id=?`
	res, err := f.DB.Exec(q, id)
	if err != nil {
		return err
	}

	return f.checkUnique(res)
}

/*
check if a user with the given name exists,  returns nil only if there is exactly one user
*/
func (f *DBModel) CheckUserByName(userName string) error {
	err := f.checkExisting("users", "userName", userName)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ErrNoRecords
	}
	return err
}

/*
check if a user with the given email exists, returns nil only if there is exactly one user
*/
func (f *DBModel) CheckUserByEmail(email string) error {
	err := f.checkExisting("users", "email", email)
	if errors.Is(err, sql.ErrNoRows) {
		return models.ErrNoRecords
	}
	return err
}

/*
inserts the new user into DB. It doesn't do any check of unique data. But if DB have some restricts, it will return an error
*/
func (f *DBModel) InsertUser(user *models.User) error {
	userID, err := helpers.GenerateNewUUID()
	if err != nil {
		return err
	}
	q := `INSERT INTO users  (id, userName, email, password_hash, dateCreate, dateBirth, gender, firstName, lastName) VALUES (?, ?,?,?,?,?,?,?,?)`
	_, err = f.DB.Exec(q, userID, user.UserName, user.Email, user.Password, user.DateCreate, user.DateBirth, user.Gender, user.FirstName, user.LastName)
	if err != nil {
		return err
	}

	return nil
}

/*
changes an email of the user with the given id
*/
func (f *DBModel) ChangeUsersEmail(id string, email string) error {
	err := f.changeUsersField(id, "email", email)
	if err != nil {
		errUnique := f.CheckUserByEmail(email)
		if errUnique == nil {
			return models.ErrUniqueUserEmail
		}
	}
	return err
}

/*
changes a password of the user with the given id
*/
func (f *DBModel) ChangeUsersPassword(id string, password_hash string) error {
	return f.changeUsersField(id, "password_hash", password_hash)
}

/*
changes a field in the users table for the user with the given id
*/
func (f *DBModel) changeUsersField(id string, field, value string) error {
	q := `UPDATE users SET ` + field + `=? WHERE id=?`
	res, err := f.DB.Exec(q, value, id)
	if err != nil {
		return err
	}

	return f.checkUnique(res)
}
