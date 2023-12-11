package wsrouter

import (
	"errors"
	"net/http"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

type (
	replierAuthenticator func(*application.Application, http.ResponseWriter, *wsconnection.UsersConnection, webmodel.WSMessage) error
	replier              func(*application.Application, *wsconnection.UsersConnection, webmodel.WSMessage) error
)

//	replierAuthenticators = map[string]replierAuthenticator{
//		webmodel.Register: replyRegister,
//		webmodel.Login:    replyLogin,
//		webmodel.Logout:   replyLogout,
//	}
var repliers = map[string]replier{
	webmodel.PostsPortion:           sendReplyForLoggedUser(controllers.ReplyPosts),
	webmodel.FullPostAndComments:    sendReplyForLoggedUser(controllers.ReplyFullPostAndComments),
	webmodel.NewPost:                sendReplyForLoggedUser(controllers.ReplyNewPost),
	webmodel.NewComment:             sendReplyForLoggedUser(controllers.ReplyNewComment),
	webmodel.OpenChat:               sendReplyForLoggedUser(controllers.ReplyOpenPrivateChat),
	webmodel.SendMessageToOpendChat: sendReplyForLoggedUser(controllers.ReplySendMessageToOpenedChat),
	webmodel.CloseChat:              sendReplyForLoggedUser(controllers.ReplyCloseChat),
	webmodel.ChatPortion:            sendReplyForLoggedUser(controllers.ReplyChatPortion),
}

var ErrNoPost = errors.New("could not find post")

type replyDataCreator func(*application.Application, *wsconnection.UsersConnection, webmodel.WSMessage) (any, error)

func sendReplyForLoggedUser(createReplyData replyDataCreator) replier {
	return func(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) error {
		err := currConnection.CheckLoggedStatus(app, message)
		if err != nil {
			return err
		}

		replyData, err := createReplyData(app, currConnection, message)
		if err != nil {
			return err
		}

		return currConnection.SendReply(app, message, replyData)
	}
}
