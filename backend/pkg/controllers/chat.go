package controllers

import (
	"encoding/json"
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func OpenPrivateChat(app *application.Application, userID, recepientID string) (models.Chat, error) {

	chat, err := app.DBModel.GetPrivateChat(userID, recepientID)
	if errors.Is(err, models.ErrNoRecords) {
		return createChat(app, userID, recepientID)
	}
	if err != nil {
		return models.Chat{}, fmt.Errorf("get the chat id from DB failed: %v", err)
	}

	chat.Messages, err = app.DBModel.GetPrivateChatMessagesByChatId(chat.ID, CHAT_MESSAGES_PORTION, 0)
	if err != nil {
		return chat, fmt.Errorf("get the chat messages from DB failed: %v", err)
	}

	return chat, nil
}

func ReplySendMessageToChat(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	chatMessage, err := parse.PayloadToChatMessage(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for a chat message: '%s'", message.Payload), err)
	}

	errmessage := chatMessage.Validate()
	if errmessage != "" {
		return nil, currConnection.BadRequestHelper(app, message, errmessage)
	}

	id, err := app.DBModel.AddPrivateChatMessage(currConnection.Client.Room.ID, currConnection.Session.User.ID, chatMessage.Content, nil, chatMessage.DateCreate)
	if err != nil {
		return nil, handleErrAddToDB(app, currConnection, message,
			fmt.Sprintf("chat message ('%s') from userID '%s'", chatMessage.Content, currConnection.Session.User.ID), err)
	}

	wsMessage, err := createWsMessage(app, currConnection, chatMessage, id)
	if err != nil {
		return nil, currConnection.ErrCreateMessage(app, err)
	}

	app.Hub.BroadcastMessageInRoom(wsMessage, currConnection.Client.Room)

	return "sent", nil // reply to current user
}

func ReplyChatPortion(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	offset, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	chat := models.Chat{
		ID:   currConnection.Client.Room.ID,
		Name: "Private Chat",
		Type: models.PRIVATE_CHAT,
	}

	chat.Messages, err = app.DBModel.GetPrivateChatMessagesByChatId(currConnection.Client.Room.ID, CHAT_MESSAGES_PORTION, offset)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "get the next portion of chat messages from DB failed", err)
	}

	app.InfoLog.Printf("Send the next portion of messages to private chat id: '%s'.", currConnection.Client.Room.ID)

	return chat, nil
}

/*
creates and saves in DB a new chat.
Used in OpenPrivateChat function
*/
func createChat(app *application.Application, userID, recepientID string) (models.Chat, error) {
	chat, err := app.DBModel.CreatePrivateChat(userID, recepientID)
	if err != nil {
		return chat, fmt.Errorf("creating a chat between users id '%s' and '%s' failed: %v", userID, recepientID, err)
	}

	app.InfoLog.Printf("chat between users id '%s' and '%s' created with id %s", userID, recepientID, chat.ID)
	return chat, nil
}

/*
sends a chat message to the user stored in OpenedChatWith
used in ReplySendMessageToChat
*/
func createWsMessage(app *application.Application, currConnection *wsconnection.UsersConnection, chatMessage webmodel.ChatMessage, messageID string) (json.RawMessage, error) {
	chatMessage.ID = messageID
	chatMessage.UserID = currConnection.Session.User.ID
	chatMessage.UserName = currConnection.Client.UserName
	return webmodel.CreateJSONMessage(webmodel.InputChatMessage, "success", chatMessage)
}
