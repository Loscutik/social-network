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
func CreateAPIwsrouters() {
	wsconnection.Repliers = map[string]wsconnection.Replier{
		webmodel.PostsPortion:        sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyPosts)),
		webmodel.PostsPortionInGroup: sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyPostsInGroup)),
		webmodel.UserPostsPortion:    sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyUserPostsPortion)), // WIP
		webmodel.FullPostAndComments: sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyFullPostAndComments)),
		webmodel.NewPost:             sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyNewPost)),
		webmodel.DeletePost:          sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyDeletePost)),
		webmodel.NewComment:          sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyNewComment)),

		//webmodel.OpenChat:               sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyOpenPrivateChat)),
		webmodel.SendMessageToOpendChat: sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplySendMessageToChat)),
		//webmodel.CloseChat:              sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyCloseChat)),
		webmodel.ChatPortion: sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyChatPortion)),

		webmodel.CreateGroup:    sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyCreateGroup)),
		webmodel.AddUserToGroup: sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyAddUserToGroup)),
		webmodel.GroupMembers:   sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyGroupMembers)),
		webmodel.UserGroups:     sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyUserGroups)),

		webmodel.UserProfile:    sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyUserProfile)),
		webmodel.GetUserProfile: sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyGetUserProfile)),

		webmodel.UserFollowers:   sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyUserFollowers)),
		webmodel.UserFollowing:   sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyUserFollowing)),
		webmodel.FollowUser:      sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyFollowUser)), // TODO: get working with follow status etc
		webmodel.GetFollowStatus: sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplyGetFollowStatus)),

		webmodel.SearchGroupsUsers: sendReplyForLoggedUser(wsconnection.FuncReplyCreator(controllers.ReplySearchGroupsUsers)),
	}
}

var ErrNoPost = errors.New("could not find post")

func sendReplyForLoggedUser(next wsconnection.Replier) wsconnection.Replier {
	return wsconnection.FuncReplier(func(app *application.Application, currConnection *wsconnection.UsersConnection, wsMessage webmodel.WSMessage) error {
		err := currConnection.CheckLoggedStatus(app, wsMessage)
		if err != nil {
			return err
		}

		return next.SendReply(app, currConnection, wsMessage)
	})
}
