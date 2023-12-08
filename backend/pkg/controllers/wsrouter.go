package controllers

import (
	"errors"
	"net/http"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/session"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

// form fields
const (
	F_NAME         = "name"
	F_PASSWORD     = "password"
	F_EMAIL        = "email"
	F_CONTENT      = "text"
	F_IMAGES       = "images"
	F_AUTHORID     = "authorID"
	F_THEME        = "title"
	F_CATEGORIESID = "categoriesID"
	F_LIKEBY       = "likedby"
	F_DISLIKEBY    = "dislikedby"
)

const POST_PREVIEW_LENGTH = 450

const (
	POSTS_ON_POSTSVIEW    = 10
	CHAT_MESSAGES_PORTION = 10
)

const USER_IMAGES_DIR = "./images"

const (
	MaxFileUploadSize = 20 << 20               // 20MB
	MaxUploadSize     = 10 * MaxFileUploadSize // 10 files by 20MB
)

type usersConnection struct {
	session *session.Session
	Client  *chat.Client
}

func (uc *usersConnection) renewClientForUser(app *application.Application, session *session.Session) error {
	oldClient := uc.Client
	// (online changes)uc.Client = chat.NewClient(app.Hub, session.User, uc.Client.Conn, uc.Client.ReceivedMessages, uc.Client.ClientRegistered)
	err := uc.createNewClientAndSendUserOnline(app, uc.Client.Conn, uc.Client.ReceivedMessages, uc.Client.ClientRegistered)
	if err != nil {
		return err
	}
	app.InfoLog.Printf("registered new client: %s", uc.Client)

	// (online changes)app.Hub.UnRegisterFromHub(oldClient)
	err = uc.deleteClientAndSendUserOffline(app, oldClient)
	if err != nil {
		return err
	}
	app.InfoLog.Printf("send client %s to unregister", oldClient)
	return nil
}

type (
	replierAuthenticator func(*application.Application, http.ResponseWriter, *usersConnection, webmodel.WSMessage) error
	replier              func(*application.Application, *usersConnection, webmodel.WSMessage) error
)

//	replierAuthenticators = map[string]replierAuthenticator{
//		webmodel.RegisterRequest: replyRegister,
//		webmodel.LoginRequest:    replyLogin,
//		webmodel.LogoutRequest:   replyLogout,
//	}
var repliers = map[string]replier{
	webmodel.PostsPortionRequest:           sendReplyForLoggedUser(replyPosts),
	webmodel.FullPostAndCommentsRequest:    sendReplyForLoggedUser(replyFullPostAndComments),
	webmodel.NewPostRequest:                sendReplyForLoggedUser(replyNewPost),
	webmodel.NewCommentRequest:             sendReplyForLoggedUser(replyNewComment),
	webmodel.OpenChatRequest:               sendReplyForLoggedUser(replyOpenPrivateChat),
	webmodel.SendMessageToOpendChatRequest: sendReplyForLoggedUser(replySendMessageToOpenedChat),
	webmodel.CloseChatRequest:              sendReplyForLoggedUser(replyCloseChat),
	webmodel.ChatPortionRequest:            sendReplyForLoggedUser(replyChatPortion),
}

var ErrNoPost = errors.New("could not find post")

type replyDataCreator func(*application.Application, *usersConnection, webmodel.WSMessage) (any, error)

func sendReplyForLoggedUser(createReplyData replyDataCreator) replier {
	return func(app *application.Application, currConnection *usersConnection, message webmodel.WSMessage) error {
		err := checkLoggedStatus(app, currConnection, message)
		if err != nil {
			return err
		}

		replyData, err := createReplyData(app, currConnection, message)
		if err != nil {
			return err
		}

		return sendReply(app, currConnection, message, replyData)
	}
}
