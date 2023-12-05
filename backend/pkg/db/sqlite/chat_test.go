package sqlite

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

func TestGetChatMessagesByUsersIds(t *testing.T) {
	db, err := openDatabase(T_DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var chat models.Chat

	f := DBModel{db}
	fmt.Println("--------------chat between 2 & 3 (no chat)------------------")
	id, err := f.GetPrivateChatID("2", "3")
	if err != models.ErrNoRecords {
		t.Fatalf("expected %v, got %v", models.ErrNoRecords, err)
	}

	fmt.Println("id=", id)

	fmt.Println("---------chat between 1 & 2------------------")
	id, err = f.GetPrivateChatID("1", "2")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	expRes := "1"
	if id != expRes {
		t.Fatalf("expected %v, got %v", expRes, id)
	}

	chat, err = f.GetPrivateChatMessagesByChatId(id, 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	expmess := []*models.ChatMessage{
		{
			ID:         "7",
			Content:    "mes3 from 2 to 1",
			UserID:     "2",
			UserName:   "test1",
			DateCreate: time.Date(2023, time.November, 22, 10, 59, 33, 656479916, time.UTC),
		},
		{
			ID:         "6",
			Content:    "mes4 from 1 to 2",
			UserID:     "1",
			UserName:   "no",
			DateCreate: time.Date(2023, time.November, 22, 10, 58, 33, 656479916, time.UTC),
		},
		{
			ID:         "5",
			Content:    "mes2 from 2 to 1",
			UserID:     "2",
			UserName:   "test1",
			DateCreate: time.Date(2023, time.November, 22, 10, 58, 23, 656479916, time.UTC),
		},
	}

	expChat := models.Chat{
		ID:       id,
		Type:     0,
		Messages: expmess,
	}
	if !reflect.DeepEqual(expChat, chat) {
		t.Fatalf("Expected %v, got %v", &expChat, &chat)
	}

	fmt.Printf("%v\n", chat)

	offset := 4
	fmt.Println("-----get 1 message offset -", offset)
	chat, err = f.GetPrivateChatMessagesByChatId(id, 1, offset)
	if err != nil {
		t.Fatal(err)
	}

	expmess = []*models.ChatMessage{
		{
			ID:         "3",
			Content:    "mes2 from 1 to 2",
			UserID:     "1",
			UserName:   "no",
			DateCreate: time.Date(2023, time.November, 22, 10, 56, 23, 656479916, time.UTC),
		},
	}

	expChat = models.Chat{
		ID:       id,
		Type:     0,
		Messages: expmess,
	}
	if !reflect.DeepEqual(expChat, chat) {
		t.Fatalf("Expected %v, got %v", expChat, chat)
	}
	fmt.Printf("%v\n", chat)

	offset = 7
	fmt.Println("-----get 2 messages offset (0 messages) - ", offset)
	chat, err = f.GetPrivateChatMessagesByChatId(id, 2, offset)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%v\n", chat)

	fmt.Println("-----------------chat between 1 & 3 (no messages )----------------")
	id, err = f.GetPrivateChatID("1", "3")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	expRes = "2"
	if id != expRes {
		t.Fatalf("expected %v, got %v", expRes, id)
	}

	fmt.Println("-----get last 3 messages")
	chat, err = f.GetPrivateChatMessagesByChatId(id, 3, 0)
	if err != nil {
		t.Fatal(err)
	}

	expChat = models.Chat{
		ID:       id,
		Type:     0,
	}
	if !reflect.DeepEqual(expChat, chat) {
		t.Fatalf("Expected %v, got %v", expChat, chat)
	}
	fmt.Printf("%v\n", chat)
}

func TestGetLastMessageDateFromUserToRecipient(t *testing.T) {
	db, err := openDatabase(T_DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := DBModel{db}

	fmt.Println("-------get last date of message from user 1 to user 2 -----------")
	date, err := f.GetLastMessageDateFromUserToRecipient("1", "2")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	fmt.Println("---------------")

	expRes := "2023-11-22 10:59:33.656479916+00:00"
	if date != expRes {
		t.Fatalf("expected date=%v, got %v", expRes, date)
	}
	fmt.Printf("from user %d to user %d mes date: %v\n", 2, 3, date)

	fmt.Println("-------get last date of message from user  to user 1 -----------")
	date, err = f.GetLastMessageDateFromUserToRecipient("2", "1")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	fmt.Println("---------------")

	expRes = "2023-11-22 10:58:33.656479916+00:00"
	if date != expRes {
		t.Fatalf("expected date=%v, got %v", expRes, date)
	}
	fmt.Printf("from user %d to user %d mes date: %v\n", 2, 3, date)
}
