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

func (f *DBModel) CreatePrivatChat(userID1, userID2 string) (string, error) {
	chatID, err := helpers.GenerateNewUUID()
	if err != nil {
		return "", err
	}

	q := `INSERT INTO chat_members (chatID, userID) VALUES (?,?);
		  INSERT INTO chat_members (chatID, userID) VALUES (?,?);
	`
	// use a  transaction
	tx, err := f.DB.Begin()
	if err != nil {
		return "", fmt.Errorf("AddUserSToChat failed: cant start transaction: %w", err)
	}

	// try exec transaction
	_, err = tx.Exec(q, chatID, userID1, chatID, userID2)
	if err != nil {
		errRoll := tx.Rollback()
		if errRoll != nil {
			return "", fmt.Errorf("AddUserSToChat failed: %w, unable to rollback: %w", err, errRoll)
		}
		return "", fmt.Errorf("AddUserSToChat failed transaction: %w", err)
	}

	// if the transaction was a success
	err = tx.Commit()
	if err != nil {
		return "", fmt.Errorf("AddUserSToChat failed transaction commit: %w", err)
	}

	return chatID, nil
}

/*
inserts a new chat message into DB, returns an ID for the message
*/
func (f *DBModel) AddChatMessage(chatID string, authorID string, content string, images []string, dateCreate time.Time) error {
	var strOfImages sql.NullString

	id, err := helpers.GenerateNewUUID()
	if err != nil {
		return err
	}

	chatMembersID, err := f.getChatMembersID(chatID, authorID)
	if err != nil {
		return fmt.Errorf("failed in getting a chatMembersID: %w", err)
	}
	if len(images) != 0 {
		strOfImages.String = strings.Join(images, ",")
		strOfImages.Valid = true
	}

	q := `INSERT INTO chat_messages (id, content, images, chat_membersID, dateCreate) VALUES (?,?,?,?)`
	_, err = f.DB.Exec(q, id, content, strOfImages, chatMembersID, dateCreate)
	if err != nil {
		return err
	}

	return nil
}

func (f *DBModel) DeleteChatMessage(id string) error {
	q := `DELETE FROM chat_messages WHERE id=?`
	_, err := f.DB.Exec(q, id)
	if err != nil {
		return err
	}
	return nil
}

func (f *DBModel) GetLastMessageDateFromUserToRecipient(userId string, recipientID string) (string, error) {
	q := `SELECT max(ms.dateCreate) FROM chat_messages ms 
	WHERE ms.chat_membersID IN (SELECT  mb.id as mbID FROM chat_members mb
		WHERE mb.userID=? AND mb.chatID IN (SELECT chatID FROM chat_members WHERE userID=?)) 
	GROUP BY ms.chat_membersID `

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

func (f *DBModel) GetPrivateChatID(usrID1, usrID2 string) (string, error) {
	chatID := ""

	q := `SELECT chatID 
			FROM chat_members mb
			WHERE mb.userID=?
			  AND chatID IN (SELECT chatID FROM chat_members cmb WHERE cmb.userID=?) 
	`

	rows, err := f.DB.Query(q, usrID1, usrID2)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	counter := 0
	for rows.Next() {
		if counter == 2 {
			return "", errors.New("too many chat members, expected 2")
		}
		// SELECT  ch.id
		err := rows.Scan(&chatID)
		if err != nil {
			return "", err
		}

		counter++
	}

	if err := rows.Err(); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", models.ErrNoRecords
		}
		return "", err
	}

	if chatID == "" {
		return "", models.ErrNoRecords
	}
	return chatID, nil
}

/*
returns 'messageNumbers' messages with ids less than 'beforeId' for the chat with the given 'id'.
The messages are sorted by date of creation.
If beforeId and/or messageNumbers is less or equal to 0 it will ignore the conditions.
*/
func (f *DBModel) GetPrivateChatMessagesByChatId(chatID string, limit, offset int) (models.Chat, error) {
	condition, arguments := createConditionSelectMessagesByChatId(chatID, limit, offset)
	query := createQuerySelectChatMessages(
		" chat_messages.id, chat_messages.content, chat_messages.images, chat_messages.dateCreate, chat_members.userID, users.userName ",
		condition,
	)
	chat, err := f.execQuerySelectMessages(query, arguments, scanRowToChatMessage)
	if err != nil {
		return chat, err
	}
	chat.ID = chatID
	chat.Type = 0
	return chat, nil
}

/*
returns id of the row in chat_members table for a given chat and user
used in InsertChatMessage
*/
func (f *DBModel) getChatMembersID(chatID string, authorID string) (string, error) {
	var id string
	q := `SELECT id FROM chat_members WHERE chatID=? AND userID=? `
	row := f.DB.QueryRow(q, chatID, authorID)

	err := row.Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", models.ErrNoRecords
		}
		return "", err
	}

	return id, nil
}

/*
creates a condition for the query to select chat messages.
Used in the GetChatMessagesByChatId function.
*/
func createConditionSelectMessagesByChatId(chatID string, limit, offset int) (string, []any) {
	condition := ` WHERE chat_members.chatID = ? `
	arguments := []any{chatID}

	arguments = append(arguments, limit, offset)

	return condition, arguments
}

/*
creates the query to select chat messages.
Used in the GetChatMessagesByChatId and GetChatMessagesByUsersId function.
*/
func createQuerySelectChatMessages(fields, condition string) (query string) {
	query = `
		SELECT  ` + fields + ` 
	    FROM chat_messages
	    LEFT JOIN chat_members ON chat_messages.chat_membersID=chat_members.id  
		LEFT JOIN users ON chat_members.userID=users.id 
		` + condition + ` 
		ORDER BY chat_messages.dateCreate DESC
		LIMIT ? OFFSET ?;
		`
	return
}

/*
executes a query to select chat messages.
Used in the GetChatMessage function.
*/
func (f *DBModel) execQuerySelectMessages(query string, arguments []any, scanRowToChat func(*sql.Rows, *[]*models.ChatMessage) error) (models.Chat, error) {
	var chat models.Chat

	rows, err := f.DB.Query(query, arguments...)
	if err != nil {
		return chat, err
	}
	defer rows.Close()

	for rows.Next() {
		fmt.Println("in next")
		err := scanRowToChat(rows, &chat.Messages)
		if err != nil {
			return chat, err
		}
	}

	if err = rows.Err(); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return chat, models.ErrNoRecords
		}
		return chat, err
	}

	return chat, nil
}

/*
scans a row from a query to the the item of models.Chat.
Used in the execQuerySelectMessages function.
*/
func scanRowToChatMessage(rows *sql.Rows, messages *[]*models.ChatMessage) error {
	message := &models.ChatMessage{}
	var images sql.NullString

	// parse the row with fields:
	// SELECT  chat_messages.id, chat_messages.content, chat_messages.images, chat_messages.dateCreate, chat_members.userID, users.userName
	err := rows.Scan(&message.ID, &message.Content, &images, &message.DateCreate, &message.UserID, &message.UserName)
	message.Images = getImagesArray(images)
	*messages = append(*messages, message)
	return err
}
