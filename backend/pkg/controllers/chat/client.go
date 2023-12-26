package chat

import (
	"fmt"

	"github.com/gorilla/websocket"
)

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	UserID   string
	UserName string
	Room     *Room

	// The websocket connection.
	Conn *websocket.Conn
	// Buffered channel of received messages.
	ReceivedMessages chan []byte
	//TODO chan for hub errors

	Registered chan struct{}

	// OpenedChatWith struct { // TODO get rid off this
	// 	ChatID     string
	// 	ChatName   string
	// 	UserClient *Client
	// }
}

// TODO use this in the correct place
func NewClient(hub *Hub, userID, userName string, conn *websocket.Conn, receivedMessages chan []byte, clientRegistered chan struct{}) *Client {
	client := &Client{
		UserID:   userID,
		UserName: userName,
		Conn:     conn,
		// OnlineUsers:      make(chan  MapID),
	}

	if receivedMessages == nil {
		client.ReceivedMessages = make(chan []byte, 256)
	} else {
		client.ReceivedMessages = receivedMessages
	}

	if clientRegistered == nil {
		client.Registered = make(chan struct{})
	} else {
		client.Registered = clientRegistered
	}

	hub.RegisterClientToHub(client)
	// Wait for client registration to complete
	<-client.Registered
	return client
}

func (c *Client) WriteMessage(message []byte) {
	c.ReceivedMessages <- message
}

func (c *Client) String() string {
	return fmt.Sprintf("addr: %p || User: '%s' (ID:'%s') || connection: %p || channels: clientRegistered %p  |  ReceivedMessages %p", c, c.UserID, c.UserName, c.Conn, c.Registered, c.ReceivedMessages)
}
