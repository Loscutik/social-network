package sqlite

import (
	"fmt"
	"testing"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

func TestGetGroupMessagesByUsersIds(t *testing.T) {
	db, err := openDatabase(T_DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var group *models.Group

	f := DBModel{db}
	fmt.Println("--------------------------------")
	id, name, err := f.GetPrivateGroup("2", "3")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	if id != "" {
		group, err = f.GetPrivateGroupMessagesByGroupId(id, 3, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	group.ID = id
	group.Name = name
	fmt.Printf("%s\n", group.String())

	fmt.Println("--------------------------------")
	id, name, err = f.GetPrivateGroup("4", "5")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	fmt.Println("-----get last 3 messages")
	if id != "" {
		group, err = f.GetPrivateGroupMessagesByGroupId(id, 3, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	group.ID = id
	group.Name = name
	fmt.Printf("%s\n", group.String())

	offset := 5
	fmt.Println("-----get 3 messages offset ", offset)
	if id != "" {
		group, err = f.GetPrivateGroupMessagesByGroupId(id, 3, offset)
		if err != nil {
			t.Fatal(err)
		}
	}
	group.ID = id
	group.Name = name
	fmt.Printf("%s\n", group.String())

	offset = 4
	fmt.Println("-----get 3 messages offset ", offset)
	if id != "" {
		group, err = f.GetPrivateGroupMessagesByGroupId(id, 3, offset)
		if err != nil {
			t.Fatal(err)
		}
	}
	group.ID = id
	group.Name = name
	fmt.Printf("%s\n", group.String())

	fmt.Println("--------------------------------")
	id, name, err = f.GetPrivateGroup("2", "5")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	if id != "" {
		group, err = f.GetPrivateGroupMessagesByGroupId(id, 3, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	group.ID = id
	group.Name = name
	fmt.Printf("%s\n", group.String())
}

func TestGetLastMessageDateFromUserToRecipientt(t *testing.T) {
	db, err := openDatabase(T_DBPath)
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
