package sqlite

import (
	"fmt"
	"testing"
	"time"

	"github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"

)

const DBPath = "../../forumDB.db"

func TestCreateDB(t *testing.T) {
	admin := models.User{
		ID:        "1",
		Username:      "admin",
		Email:     "admin@forum.com",
		Password:  []byte("admin"),
		DateBirth: time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC),
		Gender:    "They",
		FirstName: "AD",
		LastName:  "MIN",
	}
	db, err := openDatabase(DBFileName)
	f := DBModel{db}
	err = f.FillInTestDB("test.db", &admin)//TODO change this
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()


	uss, err := f.GetAllUsers()
	if err != nil {
		t.Fatal(err)
	}

	for _, us := range uss {
		fmt.Println(us)
	}
	fmt.Println("------------")

	user := models.User{
		Username:       "test11",
		Email:      "test1@email",
		DateCreate: time.Date(2023, time.March, 3, 12, 12, 21, 0, time.UTC),
		DateBirth:  time.Date(2003, time.March, 3, 12, 12, 21, 0, time.UTC),
		Gender:     "He",
		FirstName:  "John",
		LastName:   "Test",
	}
	user.Password, _ = bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.DefaultCost) // hash the password

	err = f.AddUser(&user)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("------------")
	uss, err = f.GetAllUsers()
	if err != nil {
		t.Fatal(err)
	}

	for _, us := range uss {
		fmt.Println(us)
	}
	fmt.Println("----end-----")
}

func TestAuthenDB(t *testing.T) {
	db, err := openDatabase(DBFileName)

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
