package queries

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
)

func (dbm *DBModel) CreateGroup(title, description, creatorID string, dateCreate time.Time) (string, error) {
	groupID, err := helpers.GenerateNewUUID()
	if err != nil {
		return "", fmt.Errorf("CreateGroup generate new UUID failed failed: %w", err)
	}

	q := `INSERT INTO groups (id, title, description, creatorID, dateCreate) VALUES (?,?,?,?,?);
	INSERT INTO group_members (groupID, userID) VALUES (?,?);
	`
	err = dbm.runTransations(q, groupID, title, description, creatorID, dateCreate, groupID, creatorID)
	if err != nil {
		return "", fmt.Errorf("CreateGroup run transaction failed: %w", err)
	}

	return groupID, nil
}

func (dbm *DBModel) AddUserToGroup(groupID, userID string) error {
	q := `INSERT INTO group_members (groupID, userID) VALUES (?,?);`
	_, err := dbm.DB.Exec(q, groupID, userID)
	if err != nil {
		return fmt.Errorf("AddUserToGroup failed: %w", err)
	}
	return nil
}

func (dbm *DBModel) DeletUserFromGroup(groupID, userID string) error {
	q := `DELETE FROM group_members WHERE groupID=? AND userID=?`
	_, err := dbm.DB.Exec(q, groupID, userID)
	if err != nil {
		return err
	}
	return nil
}

/*
adds a new group message into DB, returns an ID for the message
*/
func (dbm *DBModel) AddGroupMessage(groupID string, authorID string, content string, images []string, dateCreate time.Time) (string, error) {
	id, err := helpers.GenerateNewUUID()
	if err != nil {
		return "", fmt.Errorf("AddGroupMessage generate new UUID failed: %w", err)
	}

	groupMembersID, err := dbm.getGroupMembersID(groupID, authorID)
	if err != nil {
		return "", fmt.Errorf("AddGroupMessage getting a groupMembersID failed: %w", err)
	}

	strOfImages := helpers.JoinToNullString(images)

	q := `INSERT INTO group_chat (id, content, images, group_membersID, dateCreate) VALUES (?,?,?,?,?)`
	_, err = dbm.DB.Exec(q, id, content, strOfImages, groupMembersID, dateCreate)
	if err != nil {
		return "", fmt.Errorf("AddGroupMessage exec query failed: %w", err)
	}

	return id, nil
}

func (dbm *DBModel) DeleteGroupMessage(id string) error {
	q := `DELETE FROM group_chat WHERE id=?`
	_, err := dbm.DB.Exec(q, id)
	if err != nil {
		return err
	}
	return nil
}

func (dbm *DBModel) GetListOfMembers(groupID string) ([]models.UserBase, error) {
	var members []models.UserBase
	q := `SELECT userID, users.userName FROM group_members
	LEFT JOIN users ON group_members.userID=users.id 
		 WHERE groupID=? `

	rows, err := dbm.DB.Query(q, groupID)
	if err != nil {
		return members, fmt.Errorf("GetListOfMembers query failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user models.UserBase
		err := rows.Scan(&user.ID, &user.UserName)
		if err != nil {
			return members, fmt.Errorf("GetListOfMembers row scan failed: %w", err)
		}

		members = append(members, user)
	}

	if err := rows.Err(); err != nil {
		return members, fmt.Errorf("GetListOfMembers row scan failed: %w", err)
	}

	return members, nil
}

func (dbm *DBModel) GetListOfUserGroups(userID string) ([]models.Group, error) {
	groups := []models.Group{}
	q := `SELECT groupID, groups.title
			FROM group_members
			LEFT JOIN  groups ON group_members.groupID = groups.id
			WHERE userID = ?
	`
	rows, err := dbm.DB.Query(q, userID)
	if err != nil {
		return groups, err
	}
	defer rows.Close()
	for rows.Next() {
		var group models.Group
		err := rows.Scan(&group.ID, &group.Name)
		if err != nil {
			return groups, fmt.Errorf("GetListOfUserGroups row scan failed: %w", err)
		}

		groups = append(groups, group)
	}

	return groups, nil
}


func (dbm *DBModel) GetPrivateGroup(usrID1, usrID2 string) (string, string, error) {
	groupID := ""
	var groupName string

	q := `SELECT ch.id, ch.name 
			FROM groups ch
			LEFT JOIN  group_members mb ON ch.id=mb.groupID 
			
			WHERE ch.id IN (SELECT groupID FROM group_members cmb WHERE cmb.userID=?) 
			  AND ch.id IN (SELECT groupID FROM group_members cmb WHERE cmb.userID=?) 
			  AND ch.type=0 ` // for privat groups type=0

	rows, err := dbm.DB.Query(q, usrID1, usrID2)
	if err != nil {
		return "", "", err
	}
	defer rows.Close()

	counter := 0
	for rows.Next() {
		if counter == 2 {
			return "", "", errors.New("too many group members, expected 2")
		}
		// SELECT  ch.id
		err := rows.Scan(&groupID, &groupName)
		if err != nil {
			return "", "", err
		}

		counter++
	}

	if err := rows.Err(); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", models.ErrNoRecords
		}
		return "", "", err
	}

	if groupID == "" {
		return "", "", models.ErrNoRecords
	}
	return groupID, groupName, nil
}

/*
returns 'limit' messages of the group chat with the given 'id', skips 'offset' last messages
*/
func (dbm *DBModel) GetPrivateGroupMessagesByGroupId(id string, limit, offset int) ([]*models.ChatMessage, error) {
	condition, arguments := createConditionSelectMessagesByGroupId(id, limit, offset)
	query := createQuerySelectMessages(
		" group_chat.id, group_chat.content, group_chat.images, group_chat.dateCreate, group_members.userID, users.userName ",
		condition,
	)
	groupChatMessages, err := dbm.execQuerySelectMessagesGroup(query, arguments, scanRowToChatMessage)
	if err != nil {
		return nil, err
	}
	return groupChatMessages, nil
}

/*
creates a condition for the query to select group messages.
Used in the GetGroupMessagesByGroupId function.
*/
func createConditionSelectMessagesByGroupId(groupID string, limit, offset int) (string, []any) {
	condition := ` WHERE groups.id = ? `
	arguments := []any{groupID}

	arguments = append(arguments, limit, offset)

	return condition, arguments
}

/*
creates the query to select group messages.
Used in the GetGroupMessagesByGroupId and GetGroupMessagesByUsersId function.
*/
func createQuerySelectMessages(fields, condition string) (query string) {
	query = `
		SELECT  ` + fields + ` 
	    FROM group_chat
	    LEFT JOIN group_members ON group_chat.group_membersID=group_members.id  
		LEFT JOIN groups ON group_members.groupID=groups.id 
		LEFT JOIN users ON group_members.userID=users.id 
		` + condition + ` 
		ORDER BY group_chat.dateCreate DESC
		LIMIT ? OFFSET ?;
		`
	return
}

/*
executes a query to select group messages.
Used in the GetGroupMessage function.
*/
func (dbm *DBModel) execQuerySelectMessagesGroup(query string, arguments []any, scanRowToGroup func(*sql.Rows) (*models.ChatMessage, error)) ([]*models.ChatMessage, error) {
	var groupChatMessages []*models.ChatMessage

	rows, err := dbm.DB.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		message, err := scanRowToGroup(rows)
		if err != nil {
			return nil, err
		}
		groupChatMessages = append(groupChatMessages, message)
	}

	if err = rows.Err(); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecords
		}
		return nil, err
	}

	return groupChatMessages, nil
}

/*
scans a row from a query to the the item of models.Group.
Used in the execQuerySelectMessages function.
*/
// func scanRowToGroupMessageAndUser(rows *sql.Rows, messages []*models.ChatMessage) error {
// 	author := models.User{}
// 	message := models.ChatMessage{}
// 	var images sql.NullString

// 	// parse the row with fields:
// 	// SELECT  group_chat.id, group_chat.content, group_chat.images, group_chat.dateCreate, group_members.userID, users.userName
// 	err := rows.Scan(&message.ID, &message.Content, &images, &message.DateCreate, &author.ID, &author.UserName)
// 	message.Images = getImagesArray(images)
// 	message.Author = &author
// 	messages.Messages = append(messages.Messages, message)
// 	return err
// }

/*
returns id of the row in group_members table for a given group and user
used in InsertGroupMessage
*/
func (dbm *DBModel) getGroupMembersID(groupID string, authorID string) (string, error) {
	var id string
	q := `SELECT id FROM group_members WHERE groupID=? AND userID=? `
	row := dbm.DB.QueryRow(q, groupID, authorID)

	err := row.Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", models.ErrNoRecords
		}
		return "", err
	}

	return id, nil
}
