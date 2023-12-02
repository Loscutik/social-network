package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

func (f *DBModel) CreatePrivatGroup(userID1, userID2 string) (*models.Group, error) {
	groupID, err := helpers.GenerateNewUUID()
	if err != nil {
		return nil, err
	}

	q := `INSERT INTO groups (id, name, type) VALUES (?,?,?);`
	name := ""
	if userID1 < userID2 {
		name = fmt.Sprintf("%s-%s", userID1, userID2)
	} else {
		name = fmt.Sprintf("%s-%s", userID2, userID1)
	}
	_, err = f.DB.Exec(q, groupID, name, 0)
	if err != nil {
		return nil, err
	}

	err = f.AddUserToGroup(groupID, userID1)
	if err != nil {
		return nil, err
	}
	err = f.AddUserToGroup(groupID, userID2)
	if err != nil {
		return nil, err
	}

	return &models.Group{ID: groupID, Name: name, Type: 0, Messages: []*models.ChatMessage{}}, nil
}

func (f *DBModel) AddUserToGroup(groupID, userID string) error {
	id, err := helpers.GenerateNewUUID()
	if err != nil {
		return err
	}
	q := `INSERT INTO group_members (id, groupID, userID) VALUES (?,?,?);`
	_, err = f.DB.Exec(q, id, groupID, userID)
	if err != nil {
		q = `DELETE FROM groups WHERE id=?`
		_, errDel := f.DB.Exec(q, groupID)
		if errDel != nil {
			return errDel
		}
		return err
	}
	return nil
}

/*
inserts a new group message into DB, returns an ID for the message
*/
func (f *DBModel) AddGroupMessage(groupID string, authorID string, content string, images []string, dateCreate time.Time) error {
	var strOfImages sql.NullString

	id, err := helpers.GenerateNewUUID()
	if err != nil {
		return err
	}

	groupMembersID, err := f.getGroupMembersID(groupID, authorID)
	if err != nil {
		return fmt.Errorf("failed in getting a groupMembersID: %w", err)
	}
	if len(images) != 0 {
		strOfImages.String = strings.Join(images, ",")
		strOfImages.Valid = true
	}
	q := `INSERT INTO group_messages (id, content, images, group_membersID, dateCreate) VALUES (?,?,?,?)`
	_, err = f.DB.Exec(q, id, content, strOfImages, groupMembersID, dateCreate)
	if err != nil {
		return err
	}

	return nil
}

func (f *DBModel) DeleteGroupMessage(id string) error {
	q := `DELETE FROM group_messages WHERE id=?`
	_, err := f.DB.Exec(q, id)
	if err != nil {
		return err
	}
	return nil
}

func (f *DBModel) GetLastMessageDateInGroupe(userId string, recipientID string) (string, error) {
	q := `SELECT max(ms.dateCreate) FROM group_messages ms 
	WHERE ms.group_membersID IN (SELECT  mb.id as mbID FROM group_members mb
		WHERE mb.userID=? AND mb.groupID IN (SELECT groupID FROM group_members WHERE userID=?)) 
	GROUP BY ms.group_membersID `

	var messageDateCreate sql.NullString
	row := f.DB.QueryRow(q, recipientID, userId)
	err := row.Scan(&messageDateCreate)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return messageDateCreate.String, models.ErrNoRecords
		}
		return messageDateCreate.String, err
	}

	return messageDateCreate.String, nil
}

func (f *DBModel) GetPrivateGroup(usrID1, usrID2 string) (string, string, error) {
	groupID := ""
	var groupName string

	q := `SELECT ch.id, ch.name 
			FROM groups ch
			LEFT JOIN  group_members mb ON ch.id=mb.groupID 
			
			WHERE ch.id IN (SELECT groupID FROM group_members cmb WHERE cmb.userID=?) 
			  AND ch.id IN (SELECT groupID FROM group_members cmb WHERE cmb.userID=?) 
			  AND ch.type=0 ` // for privat groups type=0

	rows, err := f.DB.Query(q, usrID1, usrID2)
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
returns 'messageNumbers' messages with ids less than 'beforeId' for the group with the given 'id'.
The messages are sorted by date of creation.
If beforeId and/or messageNumbers is less or equal to 0 it will ignore the conditions.
*/
func (f *DBModel) GetPrivateGroupMessagesByGroupId(id string, limit, offset int) (*models.Group, error) {
	condition, arguments := createConditionSelectMessagesByGroupId(id, limit, offset)
	query := createQuerySelectMessages(
		" group_messages.id, group_messages.content, group_messages.images, group_messages.dateCreate, group_members.userID, users.userName ",
		condition,
	)
	group, err := f.execQuerySelectMessagesGROUPE(query, arguments, scanRowToChatMessage)
	if err != nil {
		return nil, err
	}
	group.ID = id
	return group, nil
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
	    FROM group_messages
	    LEFT JOIN group_members ON group_messages.group_membersID=group_members.id  
		LEFT JOIN groups ON group_members.groupID=groups.id 
		LEFT JOIN users ON group_members.userID=users.id 
		` + condition + ` 
		ORDER BY group_messages.dateCreate DESC
		LIMIT ? OFFSET ?;
		`
	return
}

/*
executes a query to select group messages.
Used in the GetGroupMessage function.
*/
func (f *DBModel) execQuerySelectMessagesGROUPE(query string, arguments []any, scanRowToGroup func(*sql.Rows, *[]*models.ChatMessage) error) (*models.Group, error) {
	rows, err := f.DB.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	group := &models.Group{}

	for rows.Next() {
		err := scanRowToGroup(rows, &group.Messages)
		if err != nil {
			return nil, err
		}
	}

	if err = rows.Err(); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNoRecords
		}
		return nil, err
	}

	return group, nil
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
// 	// SELECT  group_messages.id, group_messages.content, group_messages.images, group_messages.dateCreate, group_members.userID, users.userName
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
func (f *DBModel) getGroupMembersID(groupID string, authorID string) (string, error) {
	var id string
	q := `SELECT id FROM group_members WHERE groupID=? AND userID=? `
	row := f.DB.QueryRow(q, groupID, authorID)

	err := row.Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", models.ErrNoRecords
		}
		return "", err
	}

	return id, nil
}
