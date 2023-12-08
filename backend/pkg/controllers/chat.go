package controllers

import (
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func replyOpenChat(app *application.Application, currConnection *usersConnection, message webmodel.WSMessage) (any, error) {
	recepientID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, errHelper(app, currConnection, fmt.Sprintf("Can't open a chat: can't parse userID '%s'", message.Payload), err)
	}

	// check if the user is still online
	recepientClient, ok := app.Hub.GetUsersClient(recepientID)
	if !ok {
		return nil, badRequestHelper(app, currConnection, message, fmt.Sprintf("user with id %d is offline", recepientID))
	}

	chat, err := getPrivateChat(app, currConnection, recepientClient.User.ID, message)
	if err != nil {
		return nil, err
	}

	setClientOpenedChatWith(currConnection, chat.ID, recepientClient.User.UserName, recepientClient)

	app.InfoLog.Printf("Chat with '%s' is opened.", currConnection.Client.OpenedChatWith.UserClient.User.UserName)

	return createPrivateChatForReply(chat, currConnection.Client.User, currConnection.Client.OpenedChatWith.UserClient.User), nil
}

func replyCloseChat(app *application.Application, currConnection *usersConnection, message webmodel.WSMessage) (any, error) {
	err := checkLoggedStatus(app, currConnection, message)
	if err != nil {
		return nil, err
	}

	app.InfoLog.Printf("Chat with '%s' is closed.", currConnection.Client.OpenedChatWith.UserClient.User.UserName)
	setClientOpenedChatWith(currConnection, "", "", nil)

	return nil, nil
}

func setClientOpenedChatWith(currConnection *usersConnection, chatID, chatName string, recepientClient *chat.Client) {
	currConnection.Client.OpenedChatWith.ChatID = chatID
	currConnection.Client.OpenedChatWith.ChatName = chatName
	currConnection.Client.OpenedChatWith.UserClient = recepientClient
}

func replySendMessageToOpenedChat(app *application.Application, currConnection *usersConnection, message webmodel.WSMessage) (any, error) {
	chatMessage, err := parse.PayloadToChatMessage(message.Payload)
	if err != nil {
		return nil, errHelper(app, currConnection, fmt.Sprintf("Invalid payload for a chat message: '%s'", message.Payload), err)
	}

	errmessage := chatMessage.Validate()
	if errmessage != "" {
		return nil, badRequestHelper(app, currConnection, message, errmessage)
	}

	// check if the user is still online, if the user is still online but reconnected, get his new client connection
	if !app.Hub.IsThereClient(currConnection.Client.OpenedChatWith.UserClient) {
		var ok bool
		currConnection.Client.OpenedChatWith.UserClient, ok = app.Hub.GetUsersClient(currConnection.Client.OpenedChatWith.UserClient.User.ID)
		if !ok {
			return nil, badRequestHelper(app, currConnection, message, fmt.Sprintf("user with id %d is offline", currConnection.Client.OpenedChatWith.UserClient.User.ID))
		}
	}

	id, err := app.DBModel.AddPrivateChatMessage(currConnection.Client.OpenedChatWith.ChatID, currConnection.session.User.ID, chatMessage.Content, nil, chatMessage.DateCreate)
	if err != nil {
		return nil, errHelper(app, currConnection, fmt.Sprintf("save chat message in DB failed: '%s'", chatMessage.Content), err)
	}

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

func replyChatPortion(app *application.Application, currConnection *usersConnection, message webmodel.WSMessage) (any, error) {
	offset, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return nil, errHelper(app, currConnection, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	chat := models.Chat{
		ID:   currConnection.Client.OpenedChatWith.ChatID,
		Name: currConnection.Client.OpenedChatWith.ChatName,
		Type: 0, // TODO so far only for private chat
	}

	chat.Messages, err = app.DBModel.GetPrivateChatMessagesByChatId(currConnection.Client.OpenedChatWith.ChatID, CHAT_MESSAGES_PORTION, offset)
	if err != nil {
		return nil, errHelper(app, currConnection, "get the next portion of chat messages from DB failed", err)
	}

	app.InfoLog.Printf("Send the next portion of messages to chat '%s-%s'.", currConnection.Client.OpenedChatWith.UserClient.User.UserName, currConnection.Client.User.UserName)

	return createPrivateChatForReply(chat, currConnection.Client.User, currConnection.Client.OpenedChatWith.UserClient.User), nil
}

/*
search for chat between 2 users in DB. If the chat is not found, creates and saves to DB a new chat.
Returns the chat with maximum CHAT_MESSAGES_PORTION (10) last messages from DB.
Used in replyOpenChat function
*/
func getPrivateChat(app *application.Application, currConnection *usersConnection, userIDChatWith string, message webmodel.WSMessage) (models.Chat, error) {
	chat, err := app.DBModel.GetPrivateChat(currConnection.Client.User.ID, userIDChatWith)
	if errors.Is(err, models.ErrNoRecords) {
		return createChat(app, currConnection, userIDChatWith)
	}
	if err != nil {
		return models.Chat{}, errHelper(app, currConnection, "get the chat id from DB failed", err)
	}

	chat.Messages, err = app.DBModel.GetPrivateChatMessagesByChatId(chat.ID, CHAT_MESSAGES_PORTION, 0)
	if err != nil {
		return chat, errHelper(app, currConnection, "get the chat messages from DB failed", err)
	}

	return chat, nil
}

/*
creates and saves in DB a new chat.
Used in getPrivateChat function
*/
func createChat(app *application.Application, currConnection *usersConnection, userIDChatWith string) (models.Chat, error) {
	chat, err := app.DBModel.CreatePrivateChat(currConnection.Client.User.ID, userIDChatWith)
	if err != nil {
		return chat, errHelper(app, currConnection, "creating a chat failed", err)
	}

	app.InfoLog.Printf("chat created with id %s", chat.ID)
	return chat, nil
}

/*
sends a chat message to the user stored in OpenedChatWith
used in replySendMessageToOpendChat
*/
func sendMessageToRecipient(app *application.Application, currConnection *usersConnection, chatMessage webmodel.ChatMessage) error {
	recipientConnection := &usersConnection{Client: currConnection.Client.OpenedChatWith.UserClient}
	chatMessage.UserID = currConnection.Client.User.ID
	chatMessage.UserName = currConnection.Client.User.UserName
	return sendSuccessMessage(app, recipientConnection, webmodel.InputChatMessage, chatMessage)
}

func createPrivateChatForReply(chat models.Chat, currentUser, recipientUser *models.User) webmodel.PrivatChat {
	privateChat := webmodel.PrivatChat{
		ID:                chat.ID,
		Name:              chat.Name,
		CurrentUserID:     currentUser.ID,
		CurrentUserName:   currentUser.UserName,
		RecipientUserID:   recipientUser.ID,
		RecipientUserName: recipientUser.UserName,
		Messages:          chat.Messages,
	}
	return privateChat
}
