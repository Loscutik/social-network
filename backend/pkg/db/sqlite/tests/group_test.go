package tests

/*
func TestGetGroupMessagesByUsersIds(t *testing.T) {
	db, err := sqlite.OpenDatabase(T_DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var group *models.Group

	f := queries.DBModel{DB: db}

	fmt.Println("------------get group 3 members--------------------")
	groupChat, name, err := f.GetPrivateGroup("2", "3")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("------------get group 3 chat (no messages) --------------------")

	fmt.Println("groupChat=", groupChat)
	group, err = f.GetPrivateGroupMessagesByGroupId(groupChat, 3, 0)
	if err != nil {
		t.Fatal(err)
	}

	group.ID = groupChat
	group.Name = name
	fmt.Printf("%s\n", group.String())

	fmt.Println("------------get group 1 members--------------------")
	groupChat, name, err = f.GetPrivateGroup("4", "5")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("groupChat=", groupChat)
	fmt.Println("-----get last 3 messages")
	if groupChat != "" {
		group, err = f.GetPrivateGroupMessagesByGroupId(groupChat, 3, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	group.ID = groupChat
	group.Name = name
	fmt.Printf("%s\n", group.String())

	offset := 2
	fmt.Println("-----get 3 messages offset ", offset)
	if groupChat != "" {
		group, err = f.GetPrivateGroupMessagesByGroupId(groupChat, 3, offset)
		if err != nil {
			t.Fatal(err)
		}
	}
	group.ID = groupChat
	group.Name = name
	fmt.Printf("%s\n", group.String())

	offset = 3
	fmt.Println("-----get 3 messages offset ", offset)
	if groupChat != "" {
		group, err = f.GetPrivateGroupMessagesByGroupId(groupChat, 3, offset)
		if err != nil {
			t.Fatal(err)
		}
	}
	group.ID = groupChat
	group.Name = name
	fmt.Printf("%s\n", group.String())
}

func TestGetLastMessageDateFromUserToRecipientt(t *testing.T) {
	db, err := sqlite.OpenDatabase(T_DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := queries.DBModel{DB: db}

	date, err := f.GetLastMessageDateFromUserToRecipient("4", "8")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	fmt.Println("---------------")

	fmt.Printf("from user %d to user %d mes date: %v\n", 4, 10, date)
}
*/
