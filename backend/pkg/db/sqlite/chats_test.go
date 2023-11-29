package sqlite

import (
	"fmt"
	"testing"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

func TestGetChatMessagesByUsersIds(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var chat *models.Chat

	f := DBModel{db}
	fmt.Println("--------------------------------")
	id, name, err := f.GetPrivateChat("2", "3")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	if id != "" {
		chat, err = f.GetPrivateChatMessagesByChatId(id, 3, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	chat.ID = id
	chat.Name = name
	fmt.Printf("%s\n", chat.String())

	fmt.Println("--------------------------------")
	id, name, err = f.GetPrivateChat("4", "5")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	fmt.Println("-----get last 3 messages")
	if id != "" {
		chat, err = f.GetPrivateChatMessagesByChatId(id, 3, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	chat.ID = id
	chat.Name = name
	fmt.Printf("%s\n", chat.String())

	offset := 5
	fmt.Println("-----get 3 messages offset ", offset)
	if id != "" {
		chat, err = f.GetPrivateChatMessagesByChatId(id, 3,offset)
		if err != nil {
			t.Fatal(err)
		}
	}
	chat.ID = id
	chat.Name = name
	fmt.Printf("%s\n", chat.String())

	offset = 4
	fmt.Println("-----get 3 messages offset ", offset)
	if id != "" {
		chat, err = f.GetPrivateChatMessagesByChatId(id, 3,offset)
		if err != nil {
			t.Fatal(err)
		}
	}
	chat.ID = id
	chat.Name = name
	fmt.Printf("%s\n", chat.String())

	fmt.Println("--------------------------------")
	id, name, err = f.GetPrivateChat("2", "5")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	if id != "" {
		chat, err = f.GetPrivateChatMessagesByChatId(id,3, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	chat.ID = id
	chat.Name = name
	fmt.Printf("%s\n", chat.String())
}

func TestGetLastMessageDateFromUserToRecipientt(t *testing.T) {
	db, err := openDatabase(DBFileName)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	date, err := f.GetLastMessageDateFromUserToRecipient("4", "8")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	fmt.Println("---------------")

	fmt.Printf("from user %d to user %d mes date: %v\n", 4, 10, date)
}
