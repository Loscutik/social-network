package controllers

import (
	"errors"
	"fmt"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

/*
sends list of the current user's followers and followings
*/
func ReplyGetChatList(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	follows, err := app.DBModel.GetFollows(currConnection.Client.UserID)
	if err != nil {
		return nil, currConnection.WSError(app, "ReplyGetChatList: Failed to get search data from database", err)
	}
	groups, _ := app.DBModel.GetListOfUserGroups(currConnection.Client.UserID)
	chats := []models.Chat{}
	for _, user := range follows { // list of followers/following
		chat := models.Chat{ID: user.ID, Name: user.UserName, Type: models.PRIVATE_CHAT}
		chats = append(chats, chat)
	}
	for _, group := range groups { // list of user's groups
		chat := models.Chat{ID: group.ID, Name: group.Name, Type: models.GROUP_CHAT}
		chats = append(chats, chat)
	}
	return chats, nil
}

/*
opens a new chat between user and recepient.
used in OpenChat handler (to request /openChat/private?id=<recepientID>, userID will be the current user's ID)
*/
func OpenPrivateChat(app *application.Application, userID, recepientID string) (models.Chat, error) {
	chat, err := app.DBModel.GetPrivateChat(userID, recepientID)
	if errors.Is(err, models.ErrNoRecords) {
		return newPrivateChat(app, userID, recepientID)
	}
	if err != nil {
		return models.Chat{}, fmt.Errorf("OpenPrivateChat: get the chat id from DB failed: %v", err)
	}

	chat.Messages, err = app.DBModel.GetPrivateChatMessagesByChatId(chat.ID, webmodel.CHAT_MESSAGES_PORTION, 0)
	if err != nil {
		return chat, fmt.Errorf("OpenPrivateChat: get the chat messages from DB failed: %v", err)
	}

	return chat, nil
}
 
/*
	gets group chat from DB along with its CHAT_MESSAGES_PORTION(10) last messages.

If there is no group for the given groupID, it returns not nil error
*/
func OpenGroupChat(app *application.Application, groupID string) (models.Chat, error) {
	groupChat := models.Chat{ID: groupID, Type: models.GROUP_CHAT}
	var err error
	groupChat.Name, err = app.DBModel.GetGroupNameByID(groupID)
	if errors.Is(err, models.ErrNoRecords) {
		return models.Chat{}, fmt.Errorf("OpenGroupChat: no group with id %s", groupID)
	}
	if err != nil {
		return models.Chat{}, fmt.Errorf("OpenGroupChat: get the group id from DB failed: %v", err)
	}

	groupChat.Messages, err = app.DBModel.GetGroupChatMessagesByGroupId(groupID, webmodel.CHAT_MESSAGES_PORTION, 0)
	if err != nil {
		return groupChat, fmt.Errorf("OpenGroupChat: get the group chat messages from DB failed: %v", err)
	}
	return groupChat, nil
}

/*
broadcasts messages to clients connected to the chat
TODO add notification to the clients who don't join the chat at the moment
*/
func ReplySendMessageToPrivateChat(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	chatMessage, err := parse.PayloadToChatMessage(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for a chat message: '%s'", message.Payload), err)
	}

	errmessage := chatMessage.Validate()
	if errmessage != "" {
		return nil, currConnection.WSBadRequest(app, message, errmessage)
	}

	chatMembers, err := app.DBModel.GetPrivateChatMembers(currConnection.Client.Room.ID)
	if err != nil {
		return nil, currConnection.WSError(app, "get chat members from DB failed", err)
	}

	id, err := app.DBModel.AddPrivateChatMessage(currConnection.Client.Room.ID, currConnection.Client.UserID, chatMessage.Content, nil, chatMessage.DateCreate)
	if err != nil {
		return nil, handleErrAddToDB(app, currConnection, message,
			fmt.Sprintf("chat message ('%s') from userID '%s'", chatMessage.Content, currConnection.Client.UserID), err)
	}

	chatMessage = fillInChatMessage(app, currConnection, chatMessage, id) // create a new ws message with type webmodel.InputChatMessage

	jsonMessage, usersSentTo, err := currConnection.SendMessageToClientRoom(app, webmodel.InputChatMessage, chatMessage)
	if err != nil {
		return nil, currConnection.WSError(app, "sending message to client room failed", err)
	}

	var memebersNotSentTo []string
	for _, memberID := range chatMembers {
		if memberID == currConnection.Client.UserID {
			continue
		}
		if _, ok := usersSentTo[memberID]; !ok {
			memebersNotSentTo = append(memebersNotSentTo, memberID)
		}

	}
	if len(memebersNotSentTo) > 0 {
		// the same message is sent to the "universal" WS connection for users	who don't open chat,
		// so type webmodel.InputChatMessage must be handled in both type of wsconnection (chat and "universal")
		usersSentTo = currConnection.SendBytesToUsers(app, memebersNotSentTo, jsonMessage)

		var usersNotSentTo []string
		for _, memberID := range memebersNotSentTo {
			if _, ok := usersSentTo[memberID]; !ok {
				usersNotSentTo = append(usersNotSentTo, memberID)
			}
		}
		// TODO commented out notification atm for debugging purposes because UNIQUE constraint is preventing it from responing
		/* for _, userID := range usersNotSentTo {
			_, err := createNotificationFromUser(app, userID, currConnection.Client.UserID,
				webmodel.NOTE_NEW_PRIVATE_MESSAGE, fmt.Sprintf("you have a new message in the chat with %s", currConnection.Client.UserName))
			if err != nil {
				return nil, handleErrAddToDB(app, currConnection, message, fmt.Sprintf("notification for user (id'%s')", userID), err)
			}
		} */
	}

	return "sent", nil // reply to current user
}

func ReplyChatPortion(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	offset, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	chat := models.Chat{
		ID:   currConnection.Client.Room.ID,
		Name: "Private Chat",
		Type: models.PRIVATE_CHAT,
	}

	chat.Messages, err = app.DBModel.GetPrivateChatMessagesByChatId(currConnection.Client.Room.ID, webmodel.CHAT_MESSAGES_PORTION, offset)
	if err != nil {
		return nil, currConnection.WSError(app, "get the next portion of chat messages from DB failed", err)
	}

	app.InfoLog.Printf("Send the next portion of messages to private chat id: '%s'.", currConnection.Client.Room.ID)

	return chat, nil
}

/*
creates and saves in DB a new chat.
Used in OpenPrivateChat function
*/
func newPrivateChat(app *application.Application, userID, recepientID string) (models.Chat, error) {
	chat, err := app.DBModel.CreatePrivateChat(userID, recepientID)
	if err != nil {
		return chat, fmt.Errorf("creating a chat between users id '%s' and '%s' failed: %v", userID, recepientID, err)
	}

	app.InfoLog.Printf("chat between users id '%s' and '%s' created with id %s", userID, recepientID, chat.ID)
	return chat, nil
}

/*
sends a chat message to the users in chat
used in ReplySendMessageToChat
*/
func fillInChatMessage(app *application.Application, currConnection *wsconnection.UsersConnection, chatMessage webmodel.ChatMessage, messageID string) webmodel.ChatMessage {
	chatMessage.MessageID = messageID
	chatMessage.UserID = currConnection.Client.UserID
	chatMessage.UserName = currConnection.Client.UserName
	chatMessage.DateCreate = time.Now()
	return chatMessage
}
