package chat

import (
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"github.com/gorilla/websocket"
)

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	UserID string
	UserName string

	// The websocket connection.
	Conn *websocket.Conn
	// Buffered channel of received messages.
	ReceivedMessages chan []byte

	ClientRegistered chan struct{}
	// OnlineUsers      chan  MapID

	OpenedChatWith struct {
		ChatID     string
		ChatName   string
		UserClient *Client
	}
}

func NewClient(hub *Hub, user *models.User, conn *websocket.Conn, receivedMessages chan []byte, clientRegistered chan struct{}) *Client {
	var userID, userName string
	if user != nil {	
		userID= user.ID;
		userName = user.UserName
	}

	client := &Client{
		UserID: userID, 
		UserName: userName,
		Conn: conn,
		// OnlineUsers:      make(chan  MapID),
	}

	if receivedMessages == nil {
		client.ReceivedMessages = make(chan []byte, 256)
	} else {
		client.ReceivedMessages = receivedMessages
	}

	if clientRegistered == nil {
		client.ClientRegistered = make(chan struct{})
	} else {
		client.ClientRegistered = clientRegistered
	}

	hub.RegisterToHub(client)
	// Wait for client registration to complete
	<-client.ClientRegistered
	return client
}

func (c *Client) WriteMessage(message []byte) {
	c.ReceivedMessages <- message
}

func (c *Client) String() string {
	return fmt.Sprintf("addr: %p || User: '%s' (ID:'%s') || connection: %p || channels: clientRegistered %p  |  ReceivedMessages %p", c, c.UserID, c.UserName, c.Conn, c.ClientRegistered, c.ReceivedMessages)
}
