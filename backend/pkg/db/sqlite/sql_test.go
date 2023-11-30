package sqlite

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

const (
	DBPath          = "../testDB.db"
	MigratePathTest = "../migrations/sqlite"
	MigrateTestDB   = "../migrations/testDB"
)

func TestCreateDB(t *testing.T) {
	err := os.Remove(DBPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}

	db, err := CreateDB(DBPath, MigratePathTest, MigrateTestDB, 1000)
	if err != nil {
		t.Fatal(err)
	}

	defer db.DB.Close()

	fmt.Println("-----GetAllUsers-------")
	uss, err := db.GetAllUsers()
	if err != nil {
		t.Fatal(err)
	}

	for _, us := range uss {
		fmt.Println(us)
	}
	fmt.Println("------------")
	
	fmt.Println("------AddUser------")

	user := models.User{
		ID:         "4",
		Username:   "test11",
		Email:      "test1@email",
		DateCreate: time.Date(2023, time.March, 3, 12, 12, 21, 0, time.UTC),
		DateBirth:  time.Date(2003, time.March, 3, 12, 12, 21, 0, time.UTC),
		Gender:     "He",
		FirstName:  "John",
		LastName:   "Test",
	}
	user.Password, _ = bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.DefaultCost) // hash the password

	err = db.AddUser(&user)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("------------")
	
	fmt.Println("------GetAllUsers------")
	uss, err = db.GetAllUsers()
	if err != nil {
		t.Fatal(err)
	}

	for _, us := range uss {
		fmt.Println(us)
	}
	fmt.Println("----end-----")
}

func TestAuthenDB(t *testing.T) {
	db, err := openDatabase(DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var sqlconn *sqlite3.SQLiteConn
	err = sqlconn.AuthUserAdd("webuser1", "webuser", false)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("----end-----")
}
