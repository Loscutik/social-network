package queries

import (
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
)

func (dbm *DBModel) CreateEvent(event models.Event) (string, error) {
	id, err := helpers.GenerateNewUUID()
	if err != nil {
		return "", fmt.Errorf("CreateEvent: generate new UUID failed failed: %w", err)
	}

	createByID, err := dbm.getGroupMembersID(event.GroupID, event.CreatorID)
	if err == models.ErrNoRecords {
		return "", err
	}
	if err != nil {
		return "", fmt.Errorf("CreateEvent: getting a groupMembersID failed: %w", err)
	}

	q := `INSERT INTO 'group_event' (id, title, description, dateCreate, dateEvent, createByID) VALUES (?,?,?,?,?,?);`

	err = dbm.runTransations(q, id, event.Title, event.Description, event.DateCreate, event.DateEvent, createByID)
	if err != nil {
		return "", fmt.Errorf("CreateEvent: run transaction failed: %w", err)
	}

	return id, nil
}
