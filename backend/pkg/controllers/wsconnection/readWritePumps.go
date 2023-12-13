package wsconnection

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"github.com/gorilla/websocket"
)

type Replier interface {
	SendReply(app *application.Application, currConnection *UsersConnection, wsMessage webmodel.WSMessage) error
}

type (
	FuncReplyCreator func(*application.Application, *UsersConnection, webmodel.WSMessage) (any, error)
	FuncReplier      func(*application.Application, *UsersConnection, webmodel.WSMessage) error
)

var Repliers map[string]Replier

func (fRC FuncReplyCreator) SendReply(app *application.Application, currConnection *UsersConnection, wsMessage webmodel.WSMessage) error {
	replyData, err := fRC(app, currConnection, wsMessage)
	if err != nil {
		return err
	}

	return currConnection.SendReply(app, wsMessage, replyData)
}

func (fR FuncReplier) SendReply(app *application.Application, currConnection *UsersConnection, wsMessage webmodel.WSMessage) error {
	return fR(app, currConnection, wsMessage)
}

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 4096
)

var NewLine = []byte("\n")

// readPump pumps messages from the websocket connection to the hub.
//
// The application runs readPump in a per-connection goroutine. The application
// ensures that there is at most one reader on a connection by executing all
// reads from this goroutine.
func (uc *UsersConnection) ReadPump(app *application.Application, w http.ResponseWriter) {
	defer func() {
		// (online changes)app.Hub.UnRegisterFromHub(uc.Client)
		err := DeleteClientAndSendUserOffline(app, uc, uc.Client)
		if err != nil {
			app.ErrLog.Printf("ReadPump: error client delete: %v", err)
		}

		close(uc.Client.ReceivedMessages)
		err = uc.Client.Conn.Close()
		if err != nil {
			app.ErrLog.Printf("ReadPump: error closing connection %p: %v", uc.Client.Conn, err)
		}
		app.InfoLog.Printf("ReadPump closed connection %p", uc.Client.Conn)
	}()

	uc.Client.Conn.SetReadLimit(maxMessageSize)
	uc.Client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	uc.Client.Conn.SetPongHandler(func(string) error { uc.Client.Conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		var message webmodel.WSMessage
		err := uc.Client.Conn.ReadJSON(&message)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				app.ErrLog.Printf("websocket connection %p to '%s' was unexpected closed: %#v", uc.Client.Conn, uc.Client.Conn.LocalAddr(), err)
			}
			app.InfoLog.Printf("ReadPump is closing connection %p  of client  '%s' : %#v", uc.Client.Conn, uc.Client, err)
			break
		}
		if message.IsAuthentification() {
			// (online changes) oldUser := uc.Client.User
			// err = replierAuthenticators[message.Type](app, w, uc, message)
			// if err != nil {
			// 	if errors.Is(err, webmodel.ErrWarning) {
			// 		continue
			// 	} else {
			// 		break
			// 	}
			// }
		} else {
			replier, ok := Repliers[message.Type]
			if !ok {
				app.ErrLog.Printf("unknown type message received: %s", message.Type)
				continue
			}

			err := replier.SendReply(app, uc, message)
			if err != nil && !errors.Is(err, webmodel.ErrWarning) {
				break
			}

		}
	}
}

// writePump pumps messages from the hub to the websocket connection.
//
// A goroutine running writePump is started for each connection. The
// application ensures that there is at most one writer to a connection by
// executing all writes from this goroutine.
func (uc *UsersConnection) WritePump(app *application.Application) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		err := uc.Client.Conn.Close()
		if err != nil {
			app.ErrLog.Printf("WritePump: error closing connection: %v", err)
		} else {
			app.InfoLog.Printf("WritePump closed connection %p", uc.Client.Conn)
		}
	}()
	for {
		chann := uc.Client.ReceivedMessages
		select {
		case message, ok := <-chann:
			if !ok {
				// The hub closed the channel.
				uc.Client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				app.InfoLog.Printf("WritePump is closing connection because the hub closed the channel %p ", chann)
				app.InfoLog.Printf("WritePump is closing connection %p of client '%s' because the hub closed the channel %p ", uc.Client.Conn, uc.Client, uc.Client.ReceivedMessages)
				return
			}

			uc.Client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			w, err := uc.Client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				app.ErrLog.Printf("cannot create the NextWriter on the connenction %p : %v", uc.Client.Conn, err)
				return
			}
			writeMessage(app, w, message, uc.Client)

			// Add queued chat messages to the current websocket message.
			n := len(chann)
			for i := 0; i < n; i++ {
				message = <-chann
				writeMessage(app, w, message, uc.Client)
			}

			if err := w.Close(); err != nil {
				app.ErrLog.Printf("cannot close the writer on the connenction %p : %v", uc.Client.Conn, err)
				return
			}
		case <-ticker.C:
			uc.Client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := uc.Client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				app.ErrLog.Printf("ping the connenction %s failed: %v", uc.Client.Conn.LocalAddr(), err)
				return
			}
		}
	}
}

func writeMessage(app *application.Application, w io.WriteCloser, message []byte, currentClient *chat.Client) error {
	_, err := w.Write(message)
	if err != nil {
		return err
	}
	app.InfoLog.Printf("Websocket: send message: '%s' to client %s", helpers.ShortMessage(message), currentClient)
	_, err = w.Write(NewLine)
	if err != nil {
		return err
	}
	return nil
}

func DeleteClientAndSendUserOffline(app *application.Application, uc *UsersConnection, client *chat.Client) error {
	app.Hub.UnRegisterFromHub(client)
	if client.UserID != "" {
		return SendOfflineUserToUsers(app, uc, client.UserID, client.UserName)
	}
	return nil
}

/*
sends online status of the user (userOff) to the all online users.
*/
func SendOfflineUserToUsers(app *application.Application, currConnection *UsersConnection, userOffID, userOffUserName string) error {
	onlineUsers := app.Hub.GetOnlineUsers()

	var errs error
	userOff := webmodel.UserRes{
		ID:       userOffID,
		UserName: userOffUserName,
	}

	for _, client := range onlineUsers {
		err := currConnection.SendMessageToOtherClient(app, client, webmodel.OfflineUser, userOff)
		if err != nil {
			errs = errors.Join(errs, currConnection.ErrMarshalJSON(app, err))
		}
	}
	if errs != nil {
		return errors.Join(webmodel.ErrWarning, errs)
	}

	return nil
}

func (uc *UsersConnection) SendMessageToOtherClient(app *application.Application, recipient *chat.Client, messageType string, data any) error {
	message, err := webmodel.CreateMessage(messageType, "success", data)
	if err != nil {
		return uc.ErrCreateMessage(app, err)
	}

	wsMessage, err := json.Marshal(message)
	if err != nil {
		return uc.ErrMarshalJSON(app, err)
	}

	recipient.WriteMessage(wsMessage)
	return nil
}
