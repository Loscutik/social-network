package sqlite

import (
	"fmt"
	"testing"
)

func TestInsertComment(t *testing.T) {
	db, err := openDatabase(T_DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := DBModel{db}

	comment, err := f.AddComment("2", "comment 2 to post 2", []string{}, "1")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("--comment--: %v", comment)
}
