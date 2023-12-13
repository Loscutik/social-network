package wsrouter

import (
	"errors"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

//	replierAuthenticators = map[string]replierAuthenticator{
//		webmodel.Register: replyRegister,
//		webmodel.Login:    replyLogin,
//		webmodel.Logout:   replyLogout,
//	}
func CreateAPIwsrouters()  {
	wsconnection.Repliers=map[string]wsconnection.Replier{
		webmodel.PostsPortion:           sendReplyForLoggedUser(controllers.ReplyPosts),
		webmodel.FullPostAndComments:    sendReplyForLoggedUser(controllers.ReplyFullPostAndComments),
		webmodel.NewPost:                sendReplyForLoggedUser(controllers.ReplyNewPost),
		webmodel.NewComment:             sendReplyForLoggedUser(controllers.ReplyNewComment),
		webmodel.OpenChat:               sendReplyForLoggedUser(controllers.ReplyOpenPrivateChat),
		webmodel.SendMessageToOpendChat: sendReplyForLoggedUser(controllers.ReplySendMessageToOpenedChat),
		webmodel.CloseChat:              sendReplyForLoggedUser(controllers.ReplyCloseChat),
		webmodel.ChatPortion:            sendReplyForLoggedUser(controllers.ReplyChatPortion),
	}
}

var ErrNoPost = errors.New("could not find post")

func sendReplyForLoggedUser(createReplyData wsconnection.replyDataCreator) wsconnection.Replier {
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
