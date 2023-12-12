package application

import (
	"log"
	"net/http"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/logger"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/queries"

	"github.com/gorilla/websocket"
)

type Application struct {
	ErrLog  *log.Logger
	InfoLog *log.Logger
	// View      *view.View
	Hub      *chat.Hub
	DBModel  *queries.DBModel
	Upgrader websocket.Upgrader
	Server   *http.Server
}

func New() (*Application, error) {
	var application Application
	var err error
	application.ErrLog, application.InfoLog = logger.CreateLoggers()

	// application.View, err = view.New("index.html")
	if err != nil {
		return &application, err
	}

	application.Hub = chat.NewHub()
	go application.Hub.Run()

	application.InfoLog.Println("The chat Hub is created")

	application.Upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}

	return &application, nil
}
