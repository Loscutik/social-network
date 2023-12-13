package controllers

import (
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/session"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"github.com/gorilla/websocket"
)

// All functions of this package send an error message to the websocket connection given in 'currConnection' parameter,
// so it is not necessary to send an error message using these functions in a function of this package.

/*
gets a post from DB by its ID
*/
func getPost(app *application.Application, currConnection *wsconnection.UsersConnection, postId string, message webmodel.WSMessage) (*models.Post, error) {
	post, err := app.DBModel.GetPostByID(postId, currConnection.Session.User.ID)
	if errors.Is(err, models.ErrNoRecords) {
		return nil, currConnection.BadRequestHelper(app, message, fmt.Sprintf("cannot find a post with id '%s'", postId))
	}
	if err != nil {
		return nil, currConnection.ErrHelper(app, "get post from DB failed", err)
	}
	if post == nil {
		return nil, currConnection.BadRequestHelper(app, message, fmt.Sprintf("cannot find a post with id '%s'", postId))
	}

	return post, nil
}

/*
gets 'limit' posts from DB, skips last 'offset' posts
*/
func getPosts(app *application.Application, currConnection *wsconnection.UsersConnection, limit, offset int) ([]*models.Post, error) {
	posts, err := app.DBModel.GetPosts(models.Filter{}, currConnection.Session.User.ID, limit, offset)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}

func DeleteClientAndSendUserOffline(app *application.Application, uc *wsconnection.UsersConnection, client *chat.Client) error {
	app.Hub.UnRegisterFromHub(client)
	if client.UserID != "" {
		return SendOfflineUserToUsers(app, uc, client.UserID, client.UserName)
	}
	return nil
}

func renewClientForUser(app *application.Application, uc *wsconnection.UsersConnection, session *session.Session) error {
	oldClient := uc.Client
	err := createNewClientAndSendUserOnline(app, uc, uc.Client.Conn, uc.Client.ReceivedMessages, uc.Client.ClientRegistered)
	if err != nil {
		return err
	}
	app.InfoLog.Printf("registered new client: %s", uc.Client)

	err = DeleteClientAndSendUserOffline(app, uc, oldClient)
	if err != nil {
		return err
	}
	app.InfoLog.Printf("send client %s to unregister", oldClient)
	return nil
}

func createNewClientAndSendUserOnline(app *application.Application, uc *wsconnection.UsersConnection, conn *websocket.Conn, receivedMessages chan []byte, clientRegistered chan struct{}) error {
	uc.Client = chat.NewClient(app.Hub, uc.Session.User, conn, receivedMessages, clientRegistered)
	if uc.Session.IsLoggedin() {
		return SendOnlineUsers(app, uc)
	}
	return nil
}
