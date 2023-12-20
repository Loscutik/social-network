package controllers

import (
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func ReplyOpenPrivateChat(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	recepientID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Can't open a chat: can't parse userID '%s'", message.Payload), err)
	}

	if webmodel.IsEmpty(recepientID) {
		return nil, currConnection.BadRequestHelper(app, message, "recepientID is empty")
	}

	// check if the user is still online
	recepientClient, ok := app.Hub.GetUsersClient(recepientID)
	if !ok {
		return nil, currConnection.BadRequestHelper(app, message, fmt.Sprintf("user with id %s is offline", recepientID))
	}

	chat, err := getPrivateChat(app, currConnection, recepientClient.UserID, message)
	if err != nil {
		return nil, err
	}

	setClientOpenedChatWith(currConnection, chat.ID, recepientClient.UserName, recepientClient)

	app.InfoLog.Printf("Chat with '%s' is opened.", currConnection.Client.OpenedChatWith.UserClient.UserName)

	return createPrivateChatForReply(chat, currConnection.Client.OpenedChatWith.UserClient.UserID, currConnection.Client.OpenedChatWith.UserClient.UserName), nil
}

func ReplyCloseChat(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	app.InfoLog.Printf("Chat with '%s' is closed.", currConnection.Client.OpenedChatWith.UserClient.UserName)
	setClientOpenedChatWith(currConnection, "", "", nil)

	return nil, nil
}

func setClientOpenedChatWith(currConnection *wsconnection.UsersConnection, chatID, chatName string, recepientClient *chat.Client) {
	currConnection.Client.OpenedChatWith.ChatID = chatID
	currConnection.Client.OpenedChatWith.ChatName = chatName
	currConnection.Client.OpenedChatWith.UserClient = recepientClient
}

func ReplySendMessageToOpenedChat(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	chatMessage, err := parse.PayloadToChatMessage(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for a chat message: '%s'", message.Payload), err)
	}

	errmessage := chatMessage.Validate()
	if errmessage != "" {
		return nil, currConnection.BadRequestHelper(app, message, errmessage)
	}

	// check if the user is still online, if the user is still online but reconnected, get his new client connection
	if !app.Hub.IsThereClient(currConnection.Client.OpenedChatWith.UserClient) {
		var ok bool
		currConnection.Client.OpenedChatWith.UserClient, ok = app.Hub.GetUsersClient(currConnection.Client.OpenedChatWith.UserClient.UserID)
		if !ok {
			return nil, currConnection.BadRequestHelper(app, message, fmt.Sprintf("user with id %s is offline", currConnection.Client.OpenedChatWith.UserClient.UserID))
		}
	}

	id, err := app.DBModel.AddPrivateChatMessage(currConnection.Client.OpenedChatWith.ChatID, currConnection.Session.User.ID, chatMessage.Content, nil, chatMessage.DateCreate)
	if err != nil {
		return nil, handleErrAddToDB(app, currConnection, message,
			fmt.Sprintf("chat message ('%s') from userID '%s'", chatMessage.Content, currConnection.Session.User.ID), err)
	}

	chatMessage.ID = id
	err = sendMessageToRecipient(app, currConnection, chatMessage)
	if err != nil {
		errDel := app.DBModel.DeletePrivateChatMessage(id)
		if errDel != nil {
			app.ErrLog.Printf("DeletePrivateChatMessage failed: %v\n", errDel)
		}
		return nil, err
	}

	return "delivered", nil
}

func ReplyChatPortion(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	offset, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	chat := models.Chat{
		ID:   currConnection.Client.OpenedChatWith.ChatID,
		Name: currConnection.Client.OpenedChatWith.ChatName,
		Type: 0, // TODO so far only for private chat
	}

	chat.Messages, err = app.DBModel.GetPrivateChatMessagesByChatId(currConnection.Client.OpenedChatWith.ChatID, CHAT_MESSAGES_PORTION, offset)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "get the next portion of chat messages from DB failed", err)
	}

	app.InfoLog.Printf("Send the next portion of messages to chat '%s-%s'.", currConnection.Client.OpenedChatWith.UserClient.UserName, currConnection.Client.UserName)

	return createPrivateChatForReply(chat, currConnection.Client.OpenedChatWith.UserClient.UserID, currConnection.Client.OpenedChatWith.UserClient.UserName), nil
}

/*
search for chat between 2 users in DB. If the chat is not found, creates and saves to DB a new chat.
Returns the chat with maximum CHAT_MESSAGES_PORTION (10) last messages from DB.
Used in replyOpenChat function
*/
func getPrivateChat(app *application.Application, currConnection *wsconnection.UsersConnection, userIDChatWith string, message webmodel.WSMessage) (models.Chat, error) {
	chat, err := app.DBModel.GetPrivateChat(currConnection.Client.UserID, userIDChatWith)
	if errors.Is(err, models.ErrNoRecords) {
		return createChat(app, currConnection, userIDChatWith)
	}
	if err != nil {
		return models.Chat{}, currConnection.ErrHelper(app, "get the chat id from DB failed", err)
	}

	chat.Messages, err = app.DBModel.GetPrivateChatMessagesByChatId(chat.ID, CHAT_MESSAGES_PORTION, 0)
	if err != nil {
		return chat, currConnection.ErrHelper(app, "get the chat messages from DB failed", err)
	}

	return chat, nil
}

/*
creates and saves in DB a new chat.
Used in getPrivateChat function
*/
func createChat(app *application.Application, currConnection *wsconnection.UsersConnection, userIDChatWith string) (models.Chat, error) {
	chat, err := app.DBModel.CreatePrivateChat(currConnection.Client.UserID, userIDChatWith)
	if err != nil {
		return chat, currConnection.ErrHelper(app, "creating a chat failed", err)
	}

	app.InfoLog.Printf("chat created with id %s", chat.ID)
	return chat, nil
}

/*
sends a chat message to the user stored in OpenedChatWith
used in replySendMessageToOpendChat
*/
func sendMessageToRecipient(app *application.Application, currConnection *wsconnection.UsersConnection, chatMessage webmodel.ChatMessage) error {
	recipientConnection := &wsconnection.UsersConnection{Client: currConnection.Client.OpenedChatWith.UserClient}
	chatMessage.UserID = currConnection.Client.UserID
	chatMessage.UserName = currConnection.Client.UserName
	return recipientConnection.SendSuccessMessage(app, webmodel.InputChatMessage, chatMessage)
}

func createPrivateChatForReply(chat models.Chat, recipientID, recipientUserName string) webmodel.PrivatChat {
	privateChat := webmodel.PrivatChat{
		ID:                chat.ID,
		Name:              chat.Name,
		RecipientUserID:   recipientID,
		RecipientUserName: recipientUserName,
		Messages:          chat.Messages,
	}
	return privateChat
}
